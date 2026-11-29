// Package launcher runs Life Graph on a computer from one program: it downloads the pinned SilverBullet and
// Syncthing, prepares the notes folder, starts both (restarting them if they stop), serves the widget API and
// opens the browser. Logs never contain note titles or text.
package launcher

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	lifegraph "github.com/abdal-750/life-graph"
	"github.com/abdal-750/life-graph/internal/api"
	"github.com/abdal-750/life-graph/internal/space"
)

// Pinned versions; must match scripts/versions.env (checked by a test).
const (
	SBVersion = "3.0.1"
	STVersion = "2.1.7"
)

// Assets are the download URLs and executable names for one platform.
type Assets struct {
	SBURL, STURL string
	SBSum, STSum string // sha256 of the downloads
	SBExe, STExe string
}

// sums are the sha256 of every pinned download (Syncthing's match its signed sha256sum.txt.asc).
// Update together with SBVersion/STVersion.
var sums = map[string]string{
	"silverbullet-server-windows-x86_64.zip": "d34ffbfcc9e11e53ca559491b3fa44de8604420911c5342f0804a0aa051ff458",
	"silverbullet-server-darwin-aarch64.zip": "d89f24792bf7232e46d883a3a781561624d3fb3b67eb5c4c228b6d37db5cee65",
	"silverbullet-server-darwin-x86_64.zip":  "b83e1e46c6a8370c4be58da9560b10e912c77ad699f38b91ff4f8d2834be1141",
	"silverbullet-server-linux-x86_64.zip":   "daf4455383dbb90176c0abc7d70095b15dc88e71cf411cd29f0bcc56a7f08f14",
	"silverbullet-server-linux-aarch64.zip":  "c5bc246e8e6fb1b1c6f68cd335d68b4752cafda10368d011eb61d83627f57380",
	"syncthing-windows-amd64-v2.1.7.zip":     "3ce7da770f546a8d02b65b2e7ee31f2a3b8b7c3f990ede045590cca4172ecfe1",
	"syncthing-windows-arm64-v2.1.7.zip":     "d535ffd611b3af223de64bc5dfc60c378881eb13d5c8ecb1431b7407094c15ff",
	"syncthing-macos-arm64-v2.1.7.zip":       "2df075b463231a307c91da657157beaed06383a941ba7ea04d33d536e3c4af38",
	"syncthing-macos-amd64-v2.1.7.zip":       "b8be90176d0f24daebae7b5aaddac52ebfae395df6d99f5e0e54656db00868cb",
	"syncthing-linux-amd64-v2.1.7.tar.gz":    "2edc416e7ed136b7c858ed5f3f02a3b8316589605e54c380228ceea7acbf0142",
	"syncthing-linux-arm64-v2.1.7.tar.gz":    "48e456690cd2b97e7d26b02b5ac35f62a3b36172267b144cfeaf02c993ab955c",
}

func assetsFor(goos, goarch string) (Assets, error) {
	var sbOS, sbArch, stOS, stArch, ext, exe string
	switch goos {
	case "windows":
		sbOS, stOS, ext, exe = "windows", "windows", "zip", ".exe"
	case "darwin":
		sbOS, stOS, ext = "darwin", "macos", "zip"
	case "linux", "android":
		sbOS, stOS, ext = "linux", "linux", "tar.gz"
	default:
		return Assets{}, fmt.Errorf("%s is not supported", goos)
	}
	switch goarch {
	case "amd64":
		sbArch, stArch = "x86_64", "amd64"
	case "arm64":
		sbArch, stArch = "aarch64", "arm64"
		if goos == "windows" {
			sbArch = "x86_64" // no Windows ARM build of SilverBullet; Windows runs the x86 one
		}
	default:
		return Assets{}, fmt.Errorf("%s/%s is not supported", goos, goarch)
	}
	sbFile := fmt.Sprintf("silverbullet-server-%s-%s.zip", sbOS, sbArch)
	stFile := fmt.Sprintf("syncthing-%s-%s-v%s.%s", stOS, stArch, STVersion, ext)
	return Assets{
		SBURL: fmt.Sprintf("https://github.com/silverbulletmd/silverbullet/releases/download/%s/%s", SBVersion, sbFile),
		STURL: fmt.Sprintf("https://github.com/syncthing/syncthing/releases/download/v%s/%s", STVersion, stFile),
		SBSum: sums[sbFile],
		STSum: sums[stFile],
		SBExe: "silverbullet" + exe,
		STExe: "syncthing" + exe,
	}, nil
}

var httpClient = &http.Client{Timeout: 15 * time.Minute}

// downloadVerified downloads like downloadBinary but refuses the file unless its sha256 matches.
func downloadVerified(url, sum, exe, dst string) error {
	if len(sum) != 64 {
		return fmt.Errorf("no checksum known for %s", path.Base(url))
	}
	return download(url, sum, exe, dst)
}

// downloadBinary fetches a zip or tar.gz and writes the file named exe (found anywhere inside) to dst.
func downloadBinary(url, exe, dst string) error { return download(url, "", exe, dst) }

func download(url, sum, exe, dst string) error {
	res, err := httpClient.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("download failed: %s", res.Status)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if sum != "" {
		got := sha256.Sum256(data)
		if hex.EncodeToString(got[:]) != sum {
			return fmt.Errorf("%s failed its checksum check; not installing it", path.Base(url))
		}
	}
	var bin []byte
	if strings.HasSuffix(url, ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return err
		}
		best := -1
		for _, f := range zr.File {
			if path.Base(f.Name) == exe && !f.FileInfo().IsDir() && (best == -1 || depth(f.Name) < best) {
				rc, err := f.Open()
				if err != nil {
					return err
				}
				b, err := io.ReadAll(rc)
				rc.Close()
				if err != nil {
					return err
				}
				bin, best = b, depth(f.Name)
			}
		}
	} else {
		gz, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return err
		}
		tr := tar.NewReader(gz)
		best := -1
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if path.Base(h.Name) == exe && h.Typeflag == tar.TypeReg && (best == -1 || depth(h.Name) < best) {
				b, err := io.ReadAll(tr)
				if err != nil {
					return err
				}
				bin, best = b, depth(h.Name)
			}
		}
	}
	if bin == nil {
		return fmt.Errorf("%s not found in the download", exe)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".part"
	if err := os.WriteFile(tmp, bin, 0o755); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

// depth counts path segments: the real program sits at the top of the archive, scripts with the same name deeper.
func depth(name string) int { return strings.Count(strings.Trim(name, "/"), "/") }

// writeLocalConfig writes a SilverBullet data folder with no accounts serving spaceDir to local visitors.
// It never replaces an existing configuration.
func writeLocalConfig(sbdata, spaceDir string) error {
	if _, err := os.Stat(filepath.Join(sbdata, "users.json")); err == nil {
		return nil
	}
	if err := os.MkdirAll(sbdata, 0o700); err != nil {
		return err
	}
	spaces := map[string]any{"lifegraph": map[string]any{
		"name": "Life Graph", "folder": spaceDir, "binding": map[string]any{"prefix": ""}, "access": "write",
		"readOnly": false, "shell": map[string]any{"enabled": false, "whitelist": []string{}}, "indexPage": "index",
		"description": "", "themeColor": "#fcfcfd", "headHtml": "", "spaceIgnore": "", "logPush": false,
		"revisions": "disabled",
	}}
	b, _ := json.MarshalIndent(spaces, "", "  ")
	if err := os.WriteFile(filepath.Join(sbdata, "spaces.json"), b, 0o600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(sbdata, "users.json"), []byte("{}\n"), 0o600)
}

func hasAccount(sbdata string) bool {
	b, err := os.ReadFile(filepath.Join(sbdata, "users.json"))
	return err == nil && strings.TrimSpace(string(b)) != "{}" && len(bytes.TrimSpace(b)) > 0
}

// enableMCP switches on SilverBullet's MCP server (the Dashboard's Settings → APIs) in server.json.
func enableMCP(serverJSON string) error {
	b, err := os.ReadFile(serverJSON)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	m["mcp"] = true
	out, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(serverJSON, out, 0o600)
}

// Config controls one run.
type Config struct {
	Home         string      // default ~/lifegraph
	Port         int         // SilverBullet, default 3000
	APIPort      int         // widget API, default 3001
	SyncthingGUI string      // default 127.0.0.1:8384
	Listen       string      // address SilverBullet and the API listen on, default 127.0.0.1
	Join         bool        // another device already has the notes: no starter pages
	Browser      bool        // open the browser when ready
	Admin        string      // "user:password": create a login + turn on Claude (MCP); empty: no change
	AskJoin      func() bool // asked on first run when --join wasn't given: do other devices have the notes?
	Out          io.Writer
}

func (c *Config) defaults() {
	if c.Home == "" {
		h, _ := os.UserHomeDir()
		c.Home = filepath.Join(h, "lifegraph")
	}
	if c.Port == 0 {
		c.Port = 3000
	}
	if c.APIPort == 0 {
		c.APIPort = 3001
	}
	if c.SyncthingGUI == "" {
		c.SyncthingGUI = "127.0.0.1:8384"
	}
	if c.Listen == "" {
		c.Listen = "127.0.0.1"
	}
	if c.Out == nil {
		c.Out = os.Stdout
	}
}

func (c *Config) say(format string, a ...any) { fmt.Fprintf(c.Out, format+"\n", a...) }

func versionOK(bin string, args []string, want string) bool {
	out, err := exec.Command(bin, args...).Output()
	return err == nil && strings.Contains(string(out), want)
}

// Setup downloads what is missing and prepares the notes folder and configuration. Safe to run again.
func Setup(c *Config) (sbBin, stBin string, err error) {
	c.defaults()
	a, err := assetsFor(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return "", "", err
	}
	binDir := filepath.Join(c.Home, "bin")
	sbBin, stBin = filepath.Join(binDir, a.SBExe), filepath.Join(binDir, a.STExe)
	if !versionOK(sbBin, []string{"version"}, SBVersion) {
		c.say("Downloading SilverBullet %s…", SBVersion)
		if err := downloadVerified(a.SBURL, a.SBSum, a.SBExe, sbBin); err != nil {
			return "", "", fmt.Errorf("SilverBullet download: %w", err)
		}
	}
	if !versionOK(stBin, []string{"--version"}, "v"+STVersion+" ") {
		c.say("Downloading Syncthing %s…", STVersion)
		if err := downloadVerified(a.STURL, a.STSum, a.STExe, stBin); err != nil {
			return "", "", fmt.Errorf("Syncthing download: %w", err)
		}
	}
	spaceDir := filepath.Join(c.Home, "space")
	c.Join = decideJoin(spaceDir, c)
	if err := os.MkdirAll(spaceDir, 0o755); err != nil {
		return "", "", err
	}
	if err := space.Prepare(lifegraph.Library, spaceDir, c.Join); err != nil {
		return "", "", err
	}
	sbdata := filepath.Join(c.Home, "sbdata")
	if c.Admin != "" && !hasAccount(sbdata) {
		c.say("Creating your login…")
		_ = os.Remove(filepath.Join(sbdata, "users.json"))
		_ = os.Remove(filepath.Join(sbdata, "spaces.json"))
		cmd := exec.Command(sbBin, "setup", "--admin", c.Admin, "--space", "Life Graph", "--space-folder", spaceDir, sbdata)
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", "", fmt.Errorf("creating the login failed: %s", firstLine(out))
		}
	} else if err := writeLocalConfig(sbdata, spaceDir); err != nil {
		return "", "", err
	}
	if hasAccount(sbdata) {
		if err := enableMCP(filepath.Join(sbdata, "server.json")); err != nil {
			return "", "", err
		}
	}
	stHome := filepath.Join(c.Home, "syncthing")
	if _, err := os.Stat(filepath.Join(stHome, "config.xml")); errors.Is(err, fs.ErrNotExist) {
		if out, err := exec.Command(stBin, "generate", "--home", stHome, "--no-port-probing").CombinedOutput(); err != nil {
			return "", "", fmt.Errorf("Syncthing setup failed: %s", firstLine(out))
		}
	}
	return sbBin, stBin, nil
}

// decideJoin: on the very first run (no notes folder yet) ask whether another device already has the notes,
// so a second computer started by double-click doesn't add starter pages that would clash with yours.
func decideJoin(spaceDir string, c *Config) bool {
	if c.Join {
		return true
	}
	if _, err := os.Stat(spaceDir); err == nil || c.AskJoin == nil {
		return false
	}
	c.Join = c.AskJoin()
	return c.Join
}

func firstLine(b []byte) string {
	s := strings.TrimSpace(string(b))
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

// supervise runs a command until ctx ends, restarting it with back-off (reset after a healthy minute).
func supervise(ctx context.Context, wg *sync.WaitGroup, name string, logFile string, mk func() *exec.Cmd) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		delay := 2 * time.Second
		for ctx.Err() == nil {
			cmd := mk()
			f, ferr := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
			if ferr == nil {
				cmd.Stdout, cmd.Stderr = f, f
			}
			started := time.Now()
			stopped := false
			if err := cmd.Start(); err != nil {
				log.Printf("%s could not start: %v", name, err)
			} else {
				done := make(chan struct{})
				go func() { _ = cmd.Wait(); close(done) }()
				select {
				case <-ctx.Done():
					stopProcess(cmd)
					<-done
					stopped = true
				case <-done:
				}
			}
			if ferr == nil {
				f.Close()
			}
			if stopped {
				return
			}
			if time.Since(started) > time.Minute {
				delay = 2 * time.Second
			}
			log.Printf("%s stopped; restarting in %s", name, delay)
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
			if delay < time.Minute {
				delay *= 2
			}
		}
	}()
}

func stopProcess(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	if runtime.GOOS == "windows" {
		_ = cmd.Process.Kill()
		return
	}
	_ = cmd.Process.Signal(os.Interrupt)
	time.AfterFunc(10*time.Second, func() { _ = cmd.Process.Kill() }) // harmless if it already exited
}

func waitHTTP(ctx context.Context, url string, d time.Duration) bool {
	end := time.Now().Add(d)
	for time.Now().Before(end) && ctx.Err() == nil {
		if r, err := (&http.Client{Timeout: 3 * time.Second}).Get(url); err == nil {
			r.Body.Close()
			if r.StatusCode < 500 {
				return true
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	return false
}

// OpenBrowser opens url in the default browser.
func OpenBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}

// Run sets everything up, starts it, and keeps it running until ctx is cancelled.
func Run(ctx context.Context, c *Config) error {
	c.defaults()
	sbBin, stBin, err := Setup(c)
	if err != nil {
		return err
	}
	logs := filepath.Join(c.Home, "logs")
	if err := os.MkdirAll(logs, 0o700); err != nil {
		return err
	}
	for _, port := range []int{c.Port, c.APIPort} {
		if !portFree(c.Listen, port) {
			return fmt.Errorf("port %d is busy: is Life Graph already running?", port)
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	supervise(ctx, &wg, "SilverBullet", filepath.Join(logs, "silverbullet.log"), func() *exec.Cmd {
		return exec.Command(sbBin, "-L", c.Listen, "-p", fmt.Sprint(c.Port), filepath.Join(c.Home, "sbdata"))
	})
	supervise(ctx, &wg, "Syncthing", filepath.Join(logs, "syncthing.log"), func() *exec.Cmd {
		cmd := exec.Command(stBin, "serve", "--home", filepath.Join(c.Home, "syncthing"), "--no-browser", "--gui-address="+c.SyncthingGUI)
		// STNORESTART: one process, no monitor that could outlive us; we do the restarting.
		cmd.Env = append(os.Environ(), "STNODEFAULTFOLDER=1", "STNORESTART=1")
		return cmd
	})
	token, err := api.LoadOrCreateToken(filepath.Join(c.Home, "api-token"))
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: net.JoinHostPort(c.Listen, fmt.Sprint(c.APIPort)), Handler: (&api.Server{Dir: filepath.Join(c.Home, "space"), Token: token}).Handler()}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("widget API: %v", err)
		}
	}()
	url := fmt.Sprintf("http://%s:%d", c.Listen, c.Port)
	if waitHTTP(ctx, url+"/.ping", 60*time.Second) {
		c.say("Life Graph is running: %s   (Syncthing: http://%s)", url, c.SyncthingGUI)
		c.say("Phone/widget token: %s", filepath.Join(c.Home, "api-token"))
		c.say("Close this window or press Ctrl+C to stop.")
		if c.Browser {
			_ = OpenBrowser(url)
		}
	} else if ctx.Err() == nil {
		c.say("SilverBullet did not start; see %s", filepath.Join(logs, "silverbullet.log"))
	}
	<-ctx.Done()
	c.say("Stopping…")
	shut, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	_ = srv.Shutdown(shut)
	wg.Wait()
	return nil
}

func portFree(host string, port int) bool {
	l, err := net.Listen("tcp", net.JoinHostPort(host, fmt.Sprint(port)))
	if err != nil {
		return false
	}
	l.Close()
	return true
}
