// Package api is the small local HTTP service the phone widgets and apps use. It reads and writes the notes
// folder directly (SilverBullet picks up the changes). Every call except /api/ping needs the device's token.
// It logs nothing about notes.
package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/abdal-750/life-graph/internal/notes"
)

// Server serves the widget API for one notes folder.
type Server struct {
	Dir   string
	Token string
	Now   func() time.Time
}

const maxBody = 64 << 10

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) authed(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if s.Token == "" || subtle.ConstantTimeCompare([]byte(got), []byte(s.Token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing or wrong token"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		h(w, r)
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "too long"})
		} else {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
		}
		return false
	}
	return true
}

func rnd(n int) int {
	if n <= 0 {
		return 0
	}
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0
	}
	return int(v.Int64())
}

// Handler returns the HTTP routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/widgets", s.authed(func(w http.ResponseWriter, r *http.Request) {
		data, err := notes.Widgets(s.Dir, s.now(), rnd)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not read the notes"})
			return
		}
		writeJSON(w, 200, data)
	}))
	mux.HandleFunc("POST /api/capture", s.authed(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Text string }
		if !decode(w, r, &in) {
			return
		}
		page, err := notes.Capture(s.Dir, in.Text, s.now())
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"page": page})
	}))
	mux.HandleFunc("POST /api/journal", s.authed(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Text string }
		if !decode(w, r, &in) {
			return
		}
		if err := notes.AppendJournal(s.Dir, in.Text, s.now()); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"page": "Journal/" + s.now().Format("2006-01-02")})
	}))
	mux.HandleFunc("POST /api/tasks/toggle", s.authed(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Page string
			Line int
			Text string
			Done *bool // default true: widgets only ever tick
		}
		if !decode(w, r, &in) {
			return
		}
		done := in.Done == nil || *in.Done
		if err := notes.SetTask(s.Dir, in.Page, in.Line, in.Text, done); err != nil {
			writeJSON(w, 409, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ok"})
	}))
	return mux
}

// LoadOrCreateToken reads the device's API token, creating a random one (file mode 0600) the first time.
func LoadOrCreateToken(path string) (string, error) {
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
		return strings.TrimSpace(string(b)), nil
	}
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(buf)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	return tok, os.WriteFile(path, []byte(tok+"\n"), 0o600)
}
