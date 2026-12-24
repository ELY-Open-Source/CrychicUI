package files

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestShareDialog(t *testing.T) {
	people := []SharePerson{{ID: "ana", Name: "Ana Reyes", Email: "ana@acme.dev", Role: "Owner"}, {ID: "kai", Name: "Kai Mori", Role: "Viewer"}}
	copied := 0
	tt := open(t, func() {
		ShareDialog("Share", people, "https://example.test/f/1", ShareDialogOptions{OnCopy: func() { copied++ }})
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy link")
	if tt.Clipboard() != "https://example.test/f/1" || copied != 1 {
		t.Errorf("clipboard %q, copied %d", tt.Clipboard(), copied)
	}
	uitest.Cues(t, before, sound.Pop)
	if !tt.HasText("ana@acme.dev") || !tt.HasText("Anyone with the link can view") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestPermissions(t *testing.T) {
	role := ui.NewSignal(Viewer)
	tt := open(t, func() { Permissions("Access", role, PermissionsOptions{}) }, 500, 250)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Editor")
	if role.Peek() != Editor || !tt.HasText("Can edit and share") {
		t.Errorf("role %v texts %q", role.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestTrash(t *testing.T) {
	var restored []string
	items := []FileItem{{ID: "old", Name: "old.txt", Size: 3, Modified: time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC), Path: "Documents"}}
	tt := open(t, func() { Trash("Trash", items, func(id string) { restored = append(restored, id) }, TrashOptions{}) }, 500, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Restore old.txt")
	if len(restored) != 1 || restored[0] != "old" || !tt.HasText("Deleted Oct 20, 2026 · Documents") {
		t.Errorf("restored %q texts %q", restored, tt.Texts())
	}
	uitest.Cues(t, before, sound.Success)
	empty := open(t, func() { Trash("Trash", []FileItem(nil), func(string) {}, TrashOptions{}) }, 500, 200)
	if !empty.HasText("Trash is empty") {
		t.Errorf("empty texts %q", empty.Texts())
	}
}

func TestTrashFollowsItsItems(t *testing.T) {
	items := listed(sampleFiles()...)
	tt := open(t, func() { Trash("Trash", items, func(string) {}, TrashOptions{}) }, 500, 300)
	change(tt, items, items.Peek()[:1])
	uitest.Settles(t, tt, "a row leaving")
	if tt.HasText("a.go") || !tt.HasText("z.txt") {
		t.Errorf("texts %q", tt.Texts())
	}
	change(tt, items, nil)
	uitest.Rests(t, tt, "empty")
	if !tt.HasText("Trash is empty") {
		t.Errorf("empty texts %q", tt.Texts())
	}
}

func TestProperties(t *testing.T) {
	now := time.Date(2026, 10, 23, 0, 0, 0, 0, time.UTC)
	item := FileItem{Name: "note.txt", Size: 42, Modified: now}
	tt := open(t, func() { Properties(item, "/home/note.txt", "Text", now.Add(-time.Hour), PropertiesOptions{}) }, 500, 300)
	for _, text := range []string{"42 B", "42 bytes", "Text", "/home/note.txt", "Oct 23, 2026 at 00:00"} {
		if !tt.HasText(text) {
			t.Errorf("missing %q in %q", text, tt.Texts())
		}
	}
}

func TestVersions(t *testing.T) {
	var restored []string
	versions := []VersionItem{
		{ID: "v2", Author: "Ana Reyes", Size: 20, Modified: time.Now(), Current: true},
		{ID: "v1", Author: "Kai Mori", Size: 10, Modified: time.Now().Add(-time.Hour)},
	}
	tt := open(t, func() {
		Versions("Versions", versions, func(id string) { restored = append(restored, id) }, VersionsOptions{})
	}, 500, 250)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Restore v1")
	if len(restored) != 1 || restored[0] != "v1" || !tt.HasText("Current") || !tt.HasText("Kai Mori") {
		t.Errorf("restored %q texts %q", restored, tt.Texts())
	}
	uitest.Cues(t, before, sound.Success)
}

func TestRecentFiles(t *testing.T) {
	opened := none()
	var runs []string
	tt := open(t, func() {
		RecentFiles("Recent", sampleFiles(), opened, RecentFilesOptions{OnOpen: func(id string) { runs = append(runs, id) }})
	}, 500, 250)
	before := uitest.Baseline()
	uitest.Click(t, tt, "a.go")
	if opened.Peek() != "a" {
		t.Errorf("opened %q", opened.Peek())
	}
	uitest.Cues(t, before, sound.Tap)
	uitest.Click(t, tt, "a.go")
	if len(runs) != 2 {
		t.Errorf("a second click on the open file was lost: %q", runs)
	}
}
