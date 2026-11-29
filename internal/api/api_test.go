package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func setup(t *testing.T) (*httptest.Server, string) {
	d := t.TempDir()
	_ = os.WriteFile(filepath.Join(d, "Todo.md"), []byte("- [ ] water plants\n"), 0o644)
	s := &Server{Dir: d, Token: "secret-token", Now: func() time.Time { return time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC) }}
	return httptest.NewServer(s.Handler()), d
}

func do(t *testing.T, ts *httptest.Server, method, path, token, body string) (*http.Response, map[string]any) {
	req, _ := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res, out
}

func TestNeedsToken(t *testing.T) {
	ts, _ := setup(t)
	defer ts.Close()
	if r, _ := do(t, ts, "GET", "/api/widgets", "", ""); r.StatusCode != 401 {
		t.Fatalf("no token: %d", r.StatusCode)
	}
	if r, _ := do(t, ts, "GET", "/api/widgets", "wrong", ""); r.StatusCode != 401 {
		t.Fatalf("wrong token: %d", r.StatusCode)
	}
	if r, _ := do(t, ts, "GET", "/api/ping", "", ""); r.StatusCode != 200 {
		t.Fatalf("ping: %d", r.StatusCode)
	}
}

func TestWidgetsCaptureJournalToggle(t *testing.T) {
	ts, d := setup(t)
	defer ts.Close()
	r, w := do(t, ts, "GET", "/api/widgets", "secret-token", "")
	if r.StatusCode != 200 || w["unsorted"].(float64) != 1 {
		t.Fatalf("widgets: %d %v", r.StatusCode, w)
	}
	r, out := do(t, ts, "POST", "/api/capture", "secret-token", `{"text":"idea from the bus"}`)
	if r.StatusCode != 200 || out["page"] != "Capture 2026-11-29 0900 idea from the bus" {
		t.Fatalf("capture: %d %v", r.StatusCode, out)
	}
	if r, _ := do(t, ts, "POST", "/api/journal", "secret-token", `{"text":"slept well"}`); r.StatusCode != 200 {
		t.Fatalf("journal: %d", r.StatusCode)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "Journal", "2026-11-29.md")); !strings.Contains(string(b), "- slept well") {
		t.Fatalf("journal text: %q", b)
	}
	if r, _ := do(t, ts, "POST", "/api/tasks/toggle", "secret-token", `{"page":"Todo","line":1,"text":"water plants"}`); r.StatusCode != 200 {
		t.Fatalf("toggle: %d", r.StatusCode)
	}
	if r, out := do(t, ts, "POST", "/api/tasks/toggle", "secret-token", `{"page":"../x","line":1,"text":"a"}`); r.StatusCode != 409 || out["error"] == nil {
		t.Fatalf("bad toggle: %d %v", r.StatusCode, out)
	}
	if r, _ := do(t, ts, "POST", "/api/capture", "secret-token", `{"text":"`+strings.Repeat("a", 70000)+`"}`); r.StatusCode != 413 && r.StatusCode != 400 {
		t.Fatalf("huge body accepted: %d", r.StatusCode)
	}
}

func TestLoadOrCreateToken(t *testing.T) {
	p := filepath.Join(t.TempDir(), "api-token")
	a, err := LoadOrCreateToken(p)
	if err != nil || len(a) < 32 {
		t.Fatalf("token %q %v", a, err)
	}
	b, _ := LoadOrCreateToken(p)
	if a != b {
		t.Fatal("token changed")
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
		t.Fatalf("perm %v", st.Mode().Perm())
	}
}
