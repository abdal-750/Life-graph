package launcher

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionsMatchVersionsEnv(t *testing.T) {
	b, err := os.ReadFile("../../scripts/versions.env")
	if err != nil {
		t.Fatal(err)
	}
	env := string(b)
	if !strings.Contains(env, "SB_VERSION="+SBVersion+"\n") || !strings.Contains(env, "SYNCTHING_VERSION="+STVersion+"\n") {
		t.Fatalf("versions.env and launcher disagree:\n%s", env)
	}
}

func TestAssetsPerPlatform(t *testing.T) {
	cases := []struct{ goos, goarch, sb, st string }{
		{"windows", "amd64", "silverbullet-server-windows-x86_64.zip", "syncthing-windows-amd64-v" + STVersion + ".zip"},
		{"windows", "arm64", "silverbullet-server-windows-x86_64.zip", "syncthing-windows-arm64-v" + STVersion + ".zip"},
		{"darwin", "arm64", "silverbullet-server-darwin-aarch64.zip", "syncthing-macos-arm64-v" + STVersion + ".zip"},
		{"darwin", "amd64", "silverbullet-server-darwin-x86_64.zip", "syncthing-macos-amd64-v" + STVersion + ".zip"},
		{"linux", "amd64", "silverbullet-server-linux-x86_64.zip", "syncthing-linux-amd64-v" + STVersion + ".tar.gz"},
		{"linux", "arm64", "silverbullet-server-linux-aarch64.zip", "syncthing-linux-arm64-v" + STVersion + ".tar.gz"},
	}
	for _, c := range cases {
		a, err := assetsFor(c.goos, c.goarch)
		if err != nil {
			t.Fatalf("%s/%s: %v", c.goos, c.goarch, err)
		}
		if !strings.HasSuffix(a.SBURL, "/"+SBVersion+"/"+c.sb) || !strings.HasSuffix(a.STURL, "/v"+STVersion+"/"+c.st) {
			t.Errorf("%s/%s: %s %s", c.goos, c.goarch, a.SBURL, a.STURL)
		}
		wantExe := map[bool]string{true: ".exe", false: ""}[c.goos == "windows"]
		if a.SBExe != "silverbullet"+wantExe || a.STExe != "syncthing"+wantExe {
			t.Errorf("%s/%s exe names %s %s", c.goos, c.goarch, a.SBExe, a.STExe)
		}
	}
	if _, err := assetsFor("plan9", "amd64"); err == nil {
		t.Fatal("plan9 accepted")
	}
}

func TestDownloadExtractsTheBinaryFromAZip(t *testing.T) {
	var buf strings.Builder
	zw := zip.NewWriter(&nopWriter{&buf})
	f, _ := zw.Create("syncthing-windows-amd64-v9/syncthing.exe")
	_, _ = f.Write([]byte("binary!"))
	_ = zw.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(buf.String())) }))
	defer ts.Close()
	dst := filepath.Join(t.TempDir(), "syncthing.exe")
	if err := downloadBinary(ts.URL+"/x.zip", "syncthing.exe", dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "binary!" {
		t.Fatalf("got %q", b)
	}
}

type nopWriter struct{ b *strings.Builder }

func (n *nopWriter) Write(p []byte) (int, error) { return n.b.Write(p) }

func TestLocalConfigEscapesPathsAndAllowsLocalWrite(t *testing.T) {
	d := t.TempDir()
	spaceDir := filepath.Join(d, `my "notes" \ space`)
	if err := writeLocalConfig(filepath.Join(d, "sbdata"), spaceDir); err != nil {
		t.Fatal(err)
	}
	var spaces map[string]map[string]any
	b, _ := os.ReadFile(filepath.Join(d, "sbdata", "spaces.json"))
	if err := json.Unmarshal(b, &spaces); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, b)
	}
	s := spaces["lifegraph"]
	if s["folder"] != spaceDir || s["access"] != "write" || s["revisions"] != "disabled" {
		t.Fatalf("spaces.json: %v", s)
	}
	if u, _ := os.ReadFile(filepath.Join(d, "sbdata", "users.json")); strings.TrimSpace(string(u)) != "{}" {
		t.Fatalf("users.json: %s", u)
	}
	// a second call never replaces an existing (e.g. account) config
	_ = os.WriteFile(filepath.Join(d, "sbdata", "users.json"), []byte(`{"me":{}}`), 0o600)
	_ = writeLocalConfig(filepath.Join(d, "sbdata"), spaceDir)
	if u, _ := os.ReadFile(filepath.Join(d, "sbdata", "users.json")); string(u) != `{"me":{}}` {
		t.Fatal("account config replaced")
	}
}

func TestEnableMCP(t *testing.T) {
	p := filepath.Join(t.TempDir(), "server.json")
	_ = os.WriteFile(p, []byte(`{"serverName":"SilverBullet","mcp":false,"runtimeApi":true}`), 0o600)
	if err := enableMCP(p); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	b, _ := os.ReadFile(p)
	_ = json.Unmarshal(b, &m)
	if m["mcp"] != true || m["serverName"] != "SilverBullet" || m["runtimeApi"] != true {
		t.Fatalf("server.json: %s", b)
	}
}

func TestDownloadPicksTheTopLevelBinaryNotAScriptWithTheSameName(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range []struct{ name, body string }{
		{"syncthing-linux-amd64-v9/etc/freebsd-rc/syncthing", "#!/bin/sh rc script"},
		{"syncthing-linux-amd64-v9/syncthing", "real binary"},
	} {
		_ = tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o755, Size: int64(len(f.body)), Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(f.body))
	}
	_ = tw.Close()
	_ = gz.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(buf.Bytes()) }))
	defer ts.Close()
	dst := filepath.Join(t.TempDir(), "syncthing")
	if err := downloadBinary(ts.URL+"/x.tar.gz", "syncthing", dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "real binary" {
		t.Fatalf("got %q", b)
	}
}

func TestEveryAssetHasAChecksum(t *testing.T) {
	for _, p := range [][2]string{{"windows", "amd64"}, {"windows", "arm64"}, {"darwin", "arm64"}, {"darwin", "amd64"}, {"linux", "amd64"}, {"linux", "arm64"}} {
		a, _ := assetsFor(p[0], p[1])
		if len(a.SBSum) != 64 || len(a.STSum) != 64 {
			t.Errorf("%v: missing checksum %q %q", p, a.SBSum, a.STSum)
		}
	}
}

func TestDownloadRejectsAWrongChecksum(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, _ := zw.Create("x/syncthing.exe")
	_, _ = f.Write([]byte("tampered"))
	_ = zw.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(buf.Bytes()) }))
	defer ts.Close()
	dst := filepath.Join(t.TempDir(), "syncthing.exe")
	err := downloadVerified(ts.URL+"/x.zip", strings.Repeat("0", 64), "syncthing.exe", dst)
	if err == nil {
		t.Fatal("accepted a download with the wrong checksum")
	}
	if _, statErr := os.Stat(dst); statErr == nil {
		t.Fatal("wrote the unverified binary")
	}
}

func TestFirstRunAsksWhetherNotesExistElsewhere(t *testing.T) {
	d := t.TempDir()
	asked := 0
	c := &Config{AskJoin: func() bool { asked++; return true }}
	if !decideJoin(filepath.Join(d, "space"), c) || asked != 1 {
		t.Fatalf("fresh folder: join=%v asked=%d", c.Join, asked)
	}
	_ = os.MkdirAll(filepath.Join(d, "space"), 0o755)
	c2 := &Config{AskJoin: func() bool { asked++; return true }}
	if decideJoin(filepath.Join(d, "space"), c2) || asked != 1 {
		t.Fatal("asked again on an existing folder")
	}
	c3 := &Config{Join: true, AskJoin: func() bool { asked++; return false }}
	if !decideJoin(filepath.Join(d, "new"), c3) || asked != 1 {
		t.Fatal("asked although --join was given")
	}
}
