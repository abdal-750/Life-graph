// Command lifegraph runs Life Graph from one file.
//
//	lifegraph                 set up and start everything, open the browser (double-click does this)
//	lifegraph run [flags]     same, with options (see -h)
//	lifegraph api [flags]     only the widget API for an existing notes folder (used on the phone)
//	lifegraph token           print this device's widget token (paste it into the phone app)
//	lifegraph version
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/abdal-750/life-graph/internal/api"
	"github.com/abdal-750/life-graph/internal/launcher"
	"golang.org/x/term"
)

var version = "dev"

func main() {
	args := os.Args[1:]
	cmd := "run"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "run":
		err = run(args)
	case "api":
		err = apiOnly(args)
	case "token":
		err = token(args)
	case "version":
		fmt.Printf("lifegraph %s (SilverBullet %s, Syncthing %s)\n", version, launcher.SBVersion, launcher.STVersion)
	default:
		err = fmt.Errorf("unknown command %q (run, api, token, version)", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		if len(os.Args) == 1 { // double-clicked: keep the window open so the message can be read
			fmt.Fprintln(os.Stderr, "Press Enter to close.")
			_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		}
		os.Exit(1)
	}
}

func defaultHome() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "lifegraph")
}

func run(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	c := &launcher.Config{}
	fs.StringVar(&c.Home, "home", defaultHome(), "folder for notes, settings and programs")
	fs.IntVar(&c.Port, "port", 3000, "SilverBullet port")
	fs.IntVar(&c.APIPort, "api-port", 3001, "widget API port")
	fs.StringVar(&c.SyncthingGUI, "syncthing-gui", "127.0.0.1:8384", "Syncthing GUI address")
	fs.StringVar(&c.Listen, "listen", "127.0.0.1", "address to listen on (a home base uses 127.0.0.1 + tailscale serve)")
	fs.BoolVar(&c.Join, "join", false, "another device already has your notes: don't add starter pages")
	claude := fs.Bool("claude", false, "create a login and turn on the Claude (MCP) connection")
	noBrowser := fs.Bool("no-browser", false, "don't open the browser")
	_ = fs.Parse(args)
	c.Browser = !*noBrowser
	if term.IsTerminal(int(os.Stdin.Fd())) {
		c.AskJoin = func() bool {
			fmt.Print("First time on this computer. Do your notes already exist on another device (phone, laptop)? [y/N]: ")
			a, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			a = strings.ToLower(strings.TrimSpace(a))
			return a == "y" || a == "yes"
		}
	}
	if *claude {
		admin := os.Getenv("LG_ADMIN")
		if admin == "" {
			var err error
			if admin, err = askLogin(); err != nil {
				return err
			}
		}
		c.Admin = admin
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	return launcher.Run(ctx, c)
}

func askLogin() (string, error) {
	in := bufio.NewReader(os.Stdin)
	fmt.Print("Choose a username: ")
	user, _ := in.ReadString('\n')
	user = strings.TrimSpace(user)
	fmt.Print("Choose a password (8+ characters): ")
	pw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", err
	}
	if user == "" || strings.Contains(user, ":") || len(pw) < 8 {
		return "", errors.New("username must not be empty or contain ':', password needs 8+ characters")
	}
	return user + ":" + string(pw), nil
}

func apiOnly(args []string) error {
	fs := flag.NewFlagSet("api", flag.ExitOnError)
	home := fs.String("home", defaultHome(), "Life Graph folder (notes in <home>/space)")
	listen := fs.String("listen", "127.0.0.1", "address to listen on")
	port := fs.Int("port", 3001, "port")
	_ = fs.Parse(args)
	tok, err := api.LoadOrCreateToken(filepath.Join(*home, "api-token"))
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: net.JoinHostPort(*listen, fmt.Sprint(*port)), Handler: (&api.Server{Dir: filepath.Join(*home, "space"), Token: tok}).Handler()}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); _ = srv.Close() }()
	fmt.Printf("Widget API on http://%s\n", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func token(args []string) error {
	fs := flag.NewFlagSet("token", flag.ExitOnError)
	home := fs.String("home", defaultHome(), "Life Graph folder")
	_ = fs.Parse(args)
	tok, err := api.LoadOrCreateToken(filepath.Join(*home, "api-token"))
	if err != nil {
		return err
	}
	fmt.Println(tok)
	return nil
}
