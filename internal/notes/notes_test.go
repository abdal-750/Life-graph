package notes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var now = time.Date(2026, 11, 29, 10, 15, 0, 0, time.UTC)

func space(t *testing.T) string {
	d := t.TempDir()
	write(t, d, "index.md", "# Home\n")
	write(t, d, "Unsorted.md", "# Unsorted\n")
	write(t, d, "Life Areas.md", "---\nlifegraph:\n  areas:\n    - {name: Work, color: \"#1\"}\n    - {name: Health, color: \"#2\"}\n---\n")
	write(t, d, "Loose.md", "no area [[Plan]]\n- [ ] buy seeds\n- [x] done thing\n")
	write(t, d, "Plan.md", "---\narea: Work\n---\n[[Loose]]\n")
	write(t, d, "Gym.md", "---\narea: Health\n---\n[[Plan]]\n")
	write(t, d, "Odd.md", "---\narea: 2024\nsuggested_area: [a, b]\n---\nx\n")
	write(t, d, "Broken.md", "---\narea: [\n---\nbody\n")
	write(t, d, "Old.md", "---\narea: Gardening\n---\nx\n")
	write(t, d, "Journal/2026-11-28.md", "---\ntype: journal\n---\nday\n")
	write(t, d, "Loose.sync-conflict-20261128-101500-ABCDEFG.md", "copy\n")
	write(t, d, "Library/LifeGraph/Templates/Journal.md", "---\ntype: journal\n---\n## Today\n\n## Notes\n")
	write(t, d, "Library/Std/X.md", "- [ ] library task\n")
	write(t, d, "مذكرة.md", "- [ ] مهمة عربية\n")
	return d
}

func TestWidgetsCountsLikeTheLuaPages(t *testing.T) {
	d := space(t)
	w, err := Widgets(d, now, nil)
	if err != nil {
		t.Fatal(err)
	}
	// unsorted: Loose, Odd (area not a string), Broken (unreadable), مذكرة — not Plan/Gym/Old/system/journal/conflict
	if w.Unsorted != 4 {
		t.Fatalf("unsorted = %d (%v)", w.Unsorted, w.UnsortedTitles)
	}
	if w.Conflicts != 1 {
		t.Fatalf("conflicts = %d", w.Conflicts)
	}
	if w.UnknownAreas != 1 {
		t.Fatalf("unknown areas = %d", w.UnknownAreas)
	}
	var open []string
	for _, tk := range w.Tasks {
		open = append(open, tk.Page+":"+tk.Text)
	}
	if strings.Join(open, "|") != "Loose:buy seeds|مذكرة:مهمة عربية" {
		t.Fatalf("tasks = %v", open)
	}
	if w.Journal.Page != "Journal/2026-11-29" || w.Journal.Exists {
		t.Fatalf("journal = %+v", w.Journal)
	}
}

func TestRouletteUsesWhatYouWriteAboutMost(t *testing.T) {
	d := space(t)
	w, _ := Widgets(d, now, func(n int) int { return 0 })
	if len(w.Roulette) == 0 || w.Pick == nil {
		t.Fatalf("no roulette: %+v", w)
	}
	names := map[string]bool{}
	for _, r := range w.Roulette {
		names[r.Kind+":"+r.Name] = true
	}
	for _, want := range []string{"area:Work", "area:Health", "note:Plan"} {
		if !names[want] {
			t.Fatalf("roulette missing %s: %+v", want, w.Roulette)
		}
	}
	if names["note:index"] || names["note:Unsorted"] {
		t.Fatalf("system pages in roulette: %+v", w.Roulette)
	}
	if *w.Pick != w.Roulette[0] {
		t.Fatalf("pick with rnd=0 should be first: %+v", *w.Pick)
	}
}

func TestCaptureMakesAnUnsortedNote(t *testing.T) {
	d := space(t)
	p, err := Capture(d, "Call the plumber about the [[kitchen]] / sink tomorrow", now)
	if err != nil {
		t.Fatal(err)
	}
	if p != "Capture 2026-11-29 1015 Call the plumber about the kitchen" {
		t.Fatalf("page = %q", p)
	}
	if got := read(t, d, p+".md"); got != "---\ntype: note\n---\nCall the plumber about the [[kitchen]] / sink tomorrow\n" {
		t.Fatalf("text = %q", got)
	}
	p2, _ := Capture(d, "Call the plumber about the kitchen again", now)
	if p2 == p {
		t.Fatal("second capture overwrote the first")
	}
	if _, err := Capture(d, "   ", now); err == nil {
		t.Fatal("empty capture accepted")
	}
}

func TestAppendJournalCreatesFromTemplateAndAppendsUnderNotes(t *testing.T) {
	d := space(t)
	if err := AppendJournal(d, "first thought", now); err != nil {
		t.Fatal(err)
	}
	if err := AppendJournal(d, "second", now); err != nil {
		t.Fatal(err)
	}
	got := read(t, d, "Journal/2026-11-29.md")
	want := "---\ntype: journal\n---\n## Today\n\n## Notes\n- first thought\n- second\n"
	if got != want {
		t.Fatalf("journal = %q", got)
	}
	write(t, d, "Journal/2026-11-30.md", "## Notes\n- a\n\n## Later\nx\n")
	_ = AppendJournal(d, "b", now.Add(24*time.Hour))
	if got := read(t, d, "Journal/2026-11-30.md"); got != "## Notes\n- a\n- b\n\n## Later\nx\n" {
		t.Fatalf("insert before next heading: %q", got)
	}
}

func TestSetTaskChecksTheExactLine(t *testing.T) {
	d := space(t)
	if err := SetTask(d, "Loose", 2, "buy seeds", true); err != nil {
		t.Fatal(err)
	}
	if got := read(t, d, "Loose.md"); !strings.Contains(got, "- [x] buy seeds") {
		t.Fatalf("not ticked: %q", got)
	}
	if err := SetTask(d, "Loose", 2, "something else", true); err == nil {
		t.Fatal("toggled a line whose text changed")
	}
	if err := SetTask(d, "../outside", 1, "x", true); err == nil {
		t.Fatal("path escaped the space")
	}
	if err := SetTask(d, "Library/Std/X", 1, "library task", true); err == nil {
		t.Fatal("edited a library page")
	}
}

func TestWritesAreAtomicReplacements(t *testing.T) {
	d := space(t)
	_ = AppendJournal(d, "first", now)
	p := filepath.Join(d, "Journal", "2026-11-29.md")
	before, _ := os.Stat(p)
	_ = AppendJournal(d, "second", now)
	after, _ := os.Stat(p)
	if os.SameFile(before, after) {
		t.Fatal("journal rewritten in place (a crash could leave it truncated); expected temp file + rename")
	}
	entries, _ := os.ReadDir(filepath.Join(d, "Journal"))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			t.Fatalf("leftover temp file %s", e.Name())
		}
	}
}

func TestConcurrentAppendsKeepEveryLine(t *testing.T) {
	d := space(t)
	done := make(chan struct{})
	for i := 0; i < 20; i++ {
		go func(i int) { _ = AppendJournal(d, "line "+strings.Repeat("x", i), now); done <- struct{}{} }(i)
	}
	for i := 0; i < 20; i++ {
		<-done
	}
	if n := strings.Count(read(t, d, "Journal/2026-11-29.md"), "\n- line"); n != 20 {
		t.Fatalf("lost appends: %d of 20 kept", n)
	}
}

func TestCaptureTitleIsShortForLongWordlessText(t *testing.T) {
	d := space(t)
	p, err := Capture(d, strings.Repeat("字", 400), now)
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(p)); n > 80 {
		t.Fatalf("title %d runes", n)
	}
	p2, err := Capture(d, "https://example.com/"+strings.Repeat("a", 300), now)
	if err != nil || len(p2) > 120 {
		t.Fatalf("url capture: %q %v", p2, err)
	}
}

func TestErrorsDoNotLeakPaths(t *testing.T) {
	d := space(t)
	if err := SetTask(d, "Missing", 1, "x", true); err == nil || strings.Contains(err.Error(), d) {
		t.Fatalf("error leaks path or is nil: %v", err)
	}
}

func TestSetTaskOnlyMovesToTheRequestedState(t *testing.T) {
	d := space(t)
	if err := SetTask(d, "Loose", 2, "buy seeds", true); err != nil {
		t.Fatal(err)
	}
	if err := SetTask(d, "Loose", 2, "buy seeds", true); err != nil { // double tap
		t.Fatal(err)
	}
	if got := read(t, d, "Loose.md"); !strings.Contains(got, "- [x] buy seeds") {
		t.Fatalf("double tap un-ticked: %q", got)
	}
	_ = SetTask(d, "Loose", 2, "buy seeds", false)
	if got := read(t, d, "Loose.md"); !strings.Contains(got, "- [ ] buy seeds") {
		t.Fatalf("untick failed: %q", got)
	}
}
