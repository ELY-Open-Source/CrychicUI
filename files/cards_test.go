package files

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestFileCard(t *testing.T) {
	item := FileItem{Name: "note.txt", Size: 12, Modified: time.Now()}
	var actions []FileAction
	tt := open(t, func() { FileCard(item, func(a FileAction) { actions = append(actions, a) }, FileCardOptions{}) }, 500, 250)
	before := uitest.Baseline()
	uitest.Click(t, tt, "File actions")
	choose(t, tt, "Rename")
	if len(actions) != 1 || actions[0] != FileActionRename {
		t.Errorf("actions %v", actions)
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestFolderCard(t *testing.T) {
	opened := ui.NewSignal(false)
	tt := open(t, func() { FolderCard("Documents", 8, opened, FolderCardOptions{}) }, 500, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Documents")
	if !opened.Peek() {
		t.Error("folder did not open")
	}
	uitest.Cues(t, before, sound.Open)
	one := open(t, func() { FolderCard("One", 1, ui.NewSignal(false), FolderCardOptions{}) }, 500, 200)
	if !one.HasText("1 item") || one.HasText("1 items") {
		t.Errorf("singular count %q", one.Texts())
	}
}

func TestPathBar(t *testing.T) {
	at := ui.NewSignal(2)
	tt := open(t, func() { PathBar("Path", []string{"home", "work", "docs"}, at) }, 500, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "work")
	if at.Peek() != 1 {
		t.Errorf("at %d", at.Peek())
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestNewFolder(t *testing.T) {
	name := none()
	var made []string
	tt := open(t, func() { NewFolder(name, func(n string) { made = append(made, n) }, NewFolderOptions{}) }, 500, 200)
	uitest.Click(t, tt, "Folder name")
	tt.Type("Assets")
	tt.Frame()
	before := uitest.Baseline()
	uitest.Click(t, tt, "Create")
	if name.Peek() != "Assets" || len(made) != 1 || made[0] != "Assets" {
		t.Errorf("name %q made %q", name.Peek(), made)
	}
	uitest.Cues(t, before, sound.Pop)
}

func TestNewFolderEnter(t *testing.T) {
	name, submitted := none(), 0
	tt := open(t, func() { NewFolder(name, func(string) { submitted++ }, NewFolderOptions{}) }, 500, 200)
	uitest.Click(t, tt, "Folder name")
	tt.Type("Assets")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 1 {
		t.Errorf("Enter submissions %d", submitted)
	}
}

func TestRenameRow(t *testing.T) {
	name, changed := ui.NewSignal("old.txt"), 0
	tt := open(t, func() { RenameRow(name).OnChange(func() { changed++ }) }, 500, 200)
	before := uitest.Baseline()
	rename(tt, uitest.Find(t, tt, "old.txt"))
	tt.Type("new")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if name.Peek() != "new.txt" || changed != 1 {
		t.Errorf("name %q changed %d", name.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Success)
}

// empty clears the name being edited and leaves the field.
func empty(tt *ui.Tester) {
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
}

func TestRenameRowRejectsEmpty(t *testing.T) {
	name, changed := ui.NewSignal("old.txt"), 0
	tt := open(t, func() { RenameRow(name).OnChange(func() { changed++ }) }, 500, 200)
	rename(tt, uitest.Find(t, tt, "old.txt"))
	empty(tt)
	if name.Peek() != "old.txt" || changed != 0 {
		t.Errorf("empty rename kept %q, changed %d", name.Peek(), changed)
	}
}

func TestRenameRowExternalUpdate(t *testing.T) {
	name := ui.NewSignal("old.txt")
	tt := open(t, func() { RenameRow(name) }, 500, 200)
	change(tt, name, "new.txt")
	rename(tt, uitest.Find(t, tt, "new.txt"))
	empty(tt)
	if name.Peek() != "new.txt" {
		t.Errorf("rollback restored %q", name.Peek())
	}
}

func TestMoveDialog(t *testing.T) {
	target := none()
	var moved []string
	tt := open(t, func() {
		MoveDialog("Move file", []string{"home", "work/docs"}, target, func(f string) { moved = append(moved, f) }, MoveDialogOptions{})
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "work/docs")
	tt.Frame()
	uitest.Click(t, tt, "Move")
	if target.Peek() != "work/docs" || len(moved) != 1 || moved[0] != "work/docs" {
		t.Errorf("target %q moved %q", target.Peek(), moved)
	}
	uitest.Cues(t, before, sound.Select, sound.Drop)
}
