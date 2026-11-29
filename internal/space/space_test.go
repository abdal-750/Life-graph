package space

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	lifegraph "github.com/abdal-750/life-graph"
)

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func TestPrepareFirstDevice(t *testing.T) {
	d := t.TempDir()
	if err := Prepare(lifegraph.Library, d, false); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.md", "Life Areas.md", "Unsorted.md", ".stignore",
		"Library/LifeGraph/lifegraph.plug.js", "Library/LifeGraph/PLUG.md", "Library/LifeGraph/Queries.md",
		"Library/LifeGraph/Templates/Journal.md", "Library/LifeGraph/Skills/Sort the Inbox.md"} {
		if !exists(filepath.Join(d, f)) {
			t.Errorf("missing %s", f)
		}
	}
	for _, f := range []string{"Library/LifeGraph/Starter", "Library/LifeGraph/.stignore", "Library/LifeGraph/lifegraph.plug.js.map"} {
		if exists(filepath.Join(d, f)) {
			t.Errorf("should not copy %s", f)
		}
	}
}

func TestPrepareJoinSkipsStarterPages(t *testing.T) {
	d := t.TempDir()
	if err := Prepare(lifegraph.Library, d, true); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(d, "Life Areas.md")) || exists(filepath.Join(d, "index.md")) {
		t.Fatal("join copied starter pages")
	}
	if !exists(filepath.Join(d, ".stignore")) || !exists(filepath.Join(d, "Library/LifeGraph/lifegraph.plug.js")) {
		t.Fatal("join missed library or .stignore")
	}
}

func TestRerunKeepsOwnerEditsAndUpdatesManagedFiles(t *testing.T) {
	d := t.TempDir()
	_ = Prepare(lifegraph.Library, d, false)
	tpl := filepath.Join(d, "Library/LifeGraph/Templates/Project.md")
	plug := filepath.Join(d, "Library/LifeGraph/lifegraph.plug.js")
	areas := filepath.Join(d, "Life Areas.md")
	_ = os.WriteFile(tpl, []byte("mine"), 0o644)
	_ = os.WriteFile(plug, []byte("old"), 0o644)
	_ = os.WriteFile(areas, []byte("my areas"), 0o644)
	if err := Prepare(lifegraph.Library, d, false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(tpl); string(b) != "mine" {
		t.Fatal("template overwritten")
	}
	if b, _ := os.ReadFile(areas); string(b) != "my areas" {
		t.Fatal("starter page overwritten")
	}
	if b, _ := os.ReadFile(plug); string(b) == "old" {
		t.Fatal("plug not updated")
	}
}

func TestPrepareLeavesUnchangedFilesAlone(t *testing.T) {
	d := t.TempDir()
	_ = Prepare(lifegraph.Library, d, false)
	plug := filepath.Join(d, "Library/LifeGraph/lifegraph.plug.js")
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	_ = os.Chtimes(plug, old, old)
	_ = Prepare(lifegraph.Library, d, false)
	if st, _ := os.Stat(plug); !st.ModTime().Equal(old) {
		t.Fatal("unchanged plug rewritten on every start (Syncthing churn)")
	}
}
