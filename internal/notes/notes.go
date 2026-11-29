// Package notes reads and edits a Life Graph space (a folder of Markdown notes) directly on disk, with the same
// rules as the SilverBullet library pages (Library/LifeGraph/Queries.md): what is a note, what is unsorted,
// open tasks, the journal. It never logs note titles or text.
package notes

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Page is one note in the space.
type Page struct {
	Name  string // page name, e.g. "Journal/2026-11-29"
	Front map[string]any
	Body  string
	OK    bool // frontmatter readable
}

// Task is an open "- [ ]" item.
type Task struct {
	Page string `json:"page"`
	Line int    `json:"line"` // 1-based line in the file
	Text string `json:"text"`
}

// Topic is a roulette candidate: a life area or a much-linked note.
type Topic struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"` // "area" or "note"
	Count int    `json:"count"`
}

// Journal is today's journal page.
type Journal struct {
	Page   string `json:"page"`
	Exists bool   `json:"exists"`
	Text   string `json:"text"`
}

// WidgetData is everything the phone widgets show.
type WidgetData struct {
	Unsorted       int      `json:"unsorted"`
	UnsortedTitles []string `json:"unsortedTitles"`
	Conflicts      int      `json:"conflicts"`
	UnknownAreas   int      `json:"unknownAreas"`
	Journal        Journal  `json:"journal"`
	Tasks          []Task   `json:"tasks"`
	Roulette       []Topic  `json:"roulette"`
	Pick           *Topic   `json:"pick"`
}

var (
	systemPages  = map[string]bool{"index": true, "Unsorted": true, "Life Areas": true}
	defaultAreas = []string{"Health", "Work", "Money", "Relationships", "Learning", "Home", "Fun"}
	conflictRe   = regexp.MustCompile(`\.sync-conflict-\d{8}-\d{6}-[A-Z0-9]{7}$`)
	fmRe         = regexp.MustCompile(`^---\r?\n(?:([\s\S]*?)\r?\n)?---(?:\r?\n|$)`)
	taskRe       = regexp.MustCompile(`^\s*[-*] \[( |x|X)\] (.*)$`)
	linkRe       = regexp.MustCompile(`\[\[([^\]|#]+)`)
)

// IsConflictCopy reports whether a page name is a Syncthing conflict copy.
func IsConflictCopy(name string) bool { return conflictRe.MatchString(name) }

// SplitFrontmatter returns the frontmatter map, the body and whether the frontmatter could be read.
func SplitFrontmatter(text string) (map[string]any, string, bool) {
	m := fmRe.FindStringSubmatchIndex(text)
	if m == nil {
		return map[string]any{}, text, true
	}
	body := text[m[1]:]
	raw := ""
	if m[2] >= 0 {
		raw = text[m[2]:m[3]]
	}
	data := map[string]any{}
	if err := yaml.Unmarshal([]byte(raw), &data); err != nil {
		return map[string]any{}, body, false
	}
	if data == nil {
		data = map[string]any{}
	}
	return data, body, true
}

func str(v any) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

// Load reads every content page (outside Library/ and hidden folders) and the conflict copies.
func Load(dir string) (pages []Page, conflicts int, err error) {
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel != "." && (strings.HasPrefix(d.Name(), ".") || rel == "Library") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".md") {
			return nil
		}
		name := strings.TrimSuffix(rel, ".md")
		if IsConflictCopy(name) {
			conflicts++
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		front, body, ok := SplitFrontmatter(string(b))
		pages = append(pages, Page{Name: name, Front: front, Body: body, OK: ok})
		return nil
	})
	sort.Slice(pages, func(i, j int) bool { return pages[i].Name < pages[j].Name })
	return pages, conflicts, err
}

// AreaNames reads the area list from the "Life Areas" page, falling back to the defaults.
func AreaNames(dir string) []string {
	b, err := os.ReadFile(filepath.Join(dir, "Life Areas.md"))
	if err != nil {
		return defaultAreas
	}
	front, _, _ := SplitFrontmatter(string(b))
	lg, _ := front["lifegraph"].(map[string]any)
	list, _ := lg["areas"].([]any)
	var names []string
	for _, a := range list {
		if m, ok := a.(map[string]any); ok && str(m["name"]) != "" {
			names = append(names, str(m["name"]))
		}
	}
	if len(names) == 0 {
		return defaultAreas
	}
	return names
}

func isNote(name string) bool { return !systemPages[name] }

// Widgets computes the widget data. rnd(n) returns a number in [0,n) for the roulette pick (nil: no pick).
func Widgets(dir string, now time.Time, rnd func(n int) int) (*WidgetData, error) {
	pages, conflicts, err := Load(dir)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, a := range AreaNames(dir) {
		known[a] = true
	}
	w := &WidgetData{Conflicts: conflicts, UnsortedTitles: []string{}, Tasks: []Task{}, Roulette: []Topic{}}
	areaCount := map[string]int{}
	inLinks := map[string]int{}
	exists := map[string]bool{}
	for _, p := range pages {
		exists[p.Name] = true
	}
	for _, p := range pages {
		if !isNote(p.Name) {
			continue
		}
		area := str(p.Front["area"])
		switch {
		case area == "" && !strings.HasPrefix(p.Name, "Journal/"):
			w.Unsorted++
			if len(w.UnsortedTitles) < 5 {
				w.UnsortedTitles = append(w.UnsortedTitles, p.Name)
			}
		case area != "" && !known[area]:
			w.UnknownAreas++
		case area != "":
			areaCount[area]++
		}
		seen := map[string]bool{}
		for _, m := range linkRe.FindAllStringSubmatch(p.Body, -1) {
			target := strings.TrimSpace(m[1])
			if target != p.Name && exists[target] && isNote(target) && !seen[target] {
				seen[target] = true
				inLinks[target]++
			}
		}
	}
	// Open tasks, line numbers counted in the whole file.
	for _, p := range pages {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p.Name)+".md"))
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(b), "\n") {
			if m := taskRe.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil && m[1] == " " && strings.TrimSpace(m[2]) != "" {
				w.Tasks = append(w.Tasks, Task{Page: p.Name, Line: i + 1, Text: strings.TrimSpace(m[2])})
			}
		}
	}
	// Today's journal.
	w.Journal.Page = "Journal/" + now.Format("2006-01-02")
	if b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(w.Journal.Page)+".md")); err == nil {
		_, body, _ := SplitFrontmatter(string(b))
		w.Journal.Exists = true
		w.Journal.Text = truncate(strings.TrimSpace(body), 2000)
	}
	// Roulette: areas by note count, then the most-linked notes.
	for a, n := range areaCount {
		w.Roulette = append(w.Roulette, Topic{Name: a, Kind: "area", Count: n})
	}
	var notesTop []Topic
	for n, c := range inLinks {
		notesTop = append(notesTop, Topic{Name: n, Kind: "note", Count: c})
	}
	byCount := func(t []Topic) {
		sort.Slice(t, func(i, j int) bool {
			if t[i].Count != t[j].Count {
				return t[i].Count > t[j].Count
			}
			return t[i].Name < t[j].Name
		})
	}
	byCount(w.Roulette)
	byCount(notesTop)
	if len(notesTop) > 5 {
		notesTop = notesTop[:5]
	}
	w.Roulette = append(w.Roulette, notesTop...)
	if len(w.Roulette) > 8 {
		w.Roulette = w.Roulette[:8]
	}
	if rnd != nil && len(w.Roulette) > 0 {
		total := 0
		for _, t := range w.Roulette {
			total += t.Count
		}
		r := rnd(total)
		for i := range w.Roulette {
			r -= w.Roulette[i].Count
			if r < 0 {
				pick := w.Roulette[i]
				w.Pick = &pick
				break
			}
		}
	}
	return w, nil
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// pagePath turns a page name into a file path inside dir, refusing anything outside the notes
// (parent folders, absolute paths, hidden folders, Library/).
func pagePath(dir, page string) (string, error) {
	clean := filepath.ToSlash(filepath.Clean("/" + page))[1:]
	if clean == "" || clean != page || strings.HasPrefix(clean, "Library/") || strings.Contains("/"+clean, "/.") {
		return "", fmt.Errorf("not a note page")
	}
	return filepath.Join(dir, filepath.FromSlash(clean)+".md"), nil
}

var unsafeTitle = regexp.MustCompile(`[\[\]|#^\\/:*?"<>{}\x00-\x1f]+`)

// Capture saves text as a new note with no area (so it shows on Unsorted) and returns its page name.
func Capture(dir, text string, now time.Time) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", errors.New("nothing to capture")
	}
	words := strings.Fields(unsafeTitle.ReplaceAllString(text, " "))
	if len(words) > 6 {
		words = words[:6]
	}
	title := []rune(strings.Join(words, " "))
	if len(title) > 50 { // long text without spaces (a URL, CJK) must still make a valid file name
		title = []rune(strings.TrimSpace(string(title[:50])))
	}
	base := strings.TrimSpace("Capture " + now.Format("2006-01-02 1504") + " " + string(title))
	name := base
	for n := 2; ; n++ {
		p, err := pagePath(dir, name)
		if err != nil {
			return "", err
		}
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			name = fmt.Sprintf("%s %d", base, n)
			continue
		}
		if err != nil {
			return "", errors.New("couldn't save the note")
		}
		_, werr := f.WriteString("---\ntype: note\n---\n" + text + "\n")
		cerr := f.Close()
		return name, errors.Join(werr, cerr)
	}
}

// AppendJournal adds "- text" at the end of the "## Notes" section of the day's journal, creating the page from
// the Journal template when it doesn't exist yet.
func AppendJournal(dir, text string, now time.Time) error {
	text = strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(text))
	if text == "" {
		return errors.New("nothing to add")
	}
	p, _ := pagePath(dir, "Journal/"+now.Format("2006-01-02"))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return errors.New("couldn't create the journal folder")
	}
	return editFile(p, func(content string, exists bool) (string, error) {
		if !exists {
			if t, err := os.ReadFile(filepath.Join(dir, "Library", "LifeGraph", "Templates", "Journal.md")); err == nil {
				content = string(t)
			} else {
				content = "---\ntype: journal\n---\n## Notes\n"
			}
		}
		nl := "\n"
		if strings.Contains(content, "\r\n") {
			nl = "\r\n"
		}
		lines := strings.Split(strings.TrimRight(strings.ReplaceAll(content, "\r\n", "\n"), "\n"), "\n")
		start := -1
		for i, l := range lines {
			if strings.TrimSpace(l) == "## Notes" {
				start = i
				break
			}
		}
		if start == -1 {
			lines = append(lines, "", "## Notes")
			start = len(lines) - 1
		}
		end := len(lines)
		for i := start + 1; i < len(lines); i++ {
			if strings.HasPrefix(lines[i], "## ") {
				end = i
				break
			}
		}
		at := end // after the last non-blank line of the section
		for at > start+1 && strings.TrimSpace(lines[at-1]) == "" {
			at--
		}
		out := append([]string{}, lines[:at]...)
		out = append(out, "- "+text)
		out = append(out, lines[at:]...)
		return strings.Join(out, nl) + nl, nil
	})
}

// SetTask ticks (done=true) or unticks the task on a given line, only if that line still holds the same task
// text. Asking for the state it already has does nothing, so a double tap never undoes a tick.
func SetTask(dir, page string, line int, text string, done bool) error {
	p, err := pagePath(dir, page)
	if err != nil {
		return err
	}
	if _, err := os.Stat(p); err != nil {
		return errors.New("that note doesn't exist")
	}
	return editFile(p, func(content string, exists bool) (string, error) {
		lines := strings.Split(content, "\n")
		if line < 1 || line > len(lines) {
			return "", errors.New("that task is no longer there")
		}
		l := strings.TrimRight(lines[line-1], "\r")
		m := taskRe.FindStringSubmatch(l)
		if m == nil || strings.TrimSpace(m[2]) != strings.TrimSpace(text) {
			return "", errors.New("that task changed; refresh and try again")
		}
		if (m[1] != " ") == done {
			return content, nil
		}
		mark := " "
		if done {
			mark = "x"
		}
		i := strings.Index(l, "[")
		lines[line-1] = l[:i+1] + mark + l[i+2:] + strings.TrimPrefix(lines[line-1], l)
		return strings.Join(lines, "\n"), nil
	})
}

// writeMu serialises every read-modify-write the widget API does.
var writeMu sync.Mutex

// editFile reads a note, lets edit compute the new text, and replaces the file atomically (temp file + rename,
// so a crash never leaves a half-written note for Syncthing to spread). If the file changed on disk while we
// were working (SilverBullet saved it), it starts over with the new content.
func editFile(p string, edit func(content string, exists bool) (string, error)) error {
	writeMu.Lock()
	defer writeMu.Unlock()
	for attempt := 0; attempt < 5; attempt++ {
		before, statErr := os.Stat(p)
		exists := statErr == nil
		content := ""
		if exists {
			b, err := os.ReadFile(p)
			if err != nil {
				return errors.New("couldn't read the note")
			}
			content = string(b)
		}
		out, err := edit(content, exists)
		if err != nil {
			return err
		}
		if exists && out == content {
			return nil
		}
		now, nowErr := os.Stat(p)
		if exists != (nowErr == nil) || (exists && (now.ModTime() != before.ModTime() || now.Size() != before.Size())) {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		return writeAtomic(p, []byte(out))
	}
	return errors.New("the note keeps changing; try again")
}

func writeAtomic(p string, data []byte) error {
	tmp := filepath.Join(filepath.Dir(p), "."+filepath.Base(p)+".lgtmp-"+strconv.FormatInt(time.Now().UnixNano(), 36))
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return errors.New("couldn't save the note")
	}
	_, werr := f.Write(data)
	serr := f.Sync()
	cerr := f.Close()
	if werr != nil || serr != nil || cerr != nil {
		_ = os.Remove(tmp)
		return errors.New("couldn't save the note")
	}
	if err := os.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return errors.New("couldn't save the note")
	}
	return nil
}
