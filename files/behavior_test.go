package files

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestFileListPutsFoldersFirstAndSlidesOnSort(t *testing.T) {
	now := time.Now()
	list := []FileItem{
		{ID: "b", Name: "budget.xlsx", Size: 9000, Modified: now},
		{ID: "d", Name: "Archive", Dir: true, Modified: now},
		{ID: "a", Name: "agenda.md", Size: 120, Modified: now.Add(-time.Hour)},
	}
	selected, sort := none(), ui.NewSignal(SortDate)
	tt := open(t, func() { FileList("Files", list, selected, sort, FileListOptions{}) }, 600, 300)
	change(tt, sort, SortName)
	uitest.Rests(t, tt, "sort by name")
	texts := tt.Texts()
	if a, b := slices.Index(texts, "Archive"), slices.Index(texts, "agenda.md"); a < 0 || b < 0 || a > b {
		t.Fatalf("folders do not lead: %q", texts)
	}
	uitest.Click(t, tt, "Size")
	tt.Frame()
	uitest.Settles(t, tt, "rows moving to their new order")
	if a, b := uitest.Find(t, tt, "agenda.md"), uitest.Find(t, tt, "budget.xlsx"); a.Y > b.Y {
		t.Errorf("size order: agenda at %v, budget at %v", a.Y, b.Y)
	}
	panics(t, `files: FileList "x" has two files named "a" in ""`, func() {
		FileList("x", []FileItem{{ID: "1", Name: "a"}, {ID: "2", Name: "a"}}, selected, sort, FileListOptions{})
	})
}

func TestFileListRowsSlide(t *testing.T) {
	sort := ui.NewSignal(SortName)
	tt := open(t, func() { FileList("Files", sampleFiles(), none(), sort, FileListOptions{}) }, 600, 300)
	was := uitest.Find(t, tt, "z.txt")
	at := middleOf(was)
	tt.MoveTo(ui.Point{X: 1, Y: 299})
	uitest.Rests(t, tt, "pointer away")
	change(tt, sort, SortSize)
	if !moves(tt, 60*time.Millisecond) {
		t.Errorf("the row at %v jumps to its new place", at)
	}
	uitest.Rests(t, tt, "slide")
	if now := uitest.Find(t, tt, "z.txt"); now.Y >= was.Y {
		t.Errorf("z.txt stayed at %v", now.Y)
	}
}

func TestNewFolderRefusesSlashes(t *testing.T) {
	name, submitted := none(), 0
	tt := open(t, func() { NewFolder(name, func(string) { submitted++ }, NewFolderOptions{}) }, 500, 200)
	uitest.Click(t, tt, "Folder name")
	tt.Type("Q3/plans")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 0 || !tt.HasText(`Names cannot contain / or \`) {
		t.Errorf("submitted %d texts %q", submitted, tt.Texts())
	}
}

func TestRenameRowGlowsOnSave(t *testing.T) {
	name := ui.NewSignal("draft.md")
	tt := open(t, func() { RenameRow(name) }, 500, 200)
	r := uitest.Find(t, tt, "draft.md")
	px := func() [4]uint8 {
		p := tt.Image().RGBAAt(400, int(r.Y+r.H/2))
		return [4]uint8{p.R, p.G, p.B, p.A}
	}
	rest := px()
	before := uitest.Baseline()
	rename(tt, r)
	tt.Type("final")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if name.Peek() != "final.md" || px() == rest {
		t.Errorf("name %q, no glow after the rename", name.Peek())
	}
	uitest.Cues(t, before, sound.Success)
	uitest.Rests(t, tt, "glow")
	if px() != rest {
		t.Error("the glow stays")
	}
}

// rename double-clicks the name shown in r.
func rename(tt *ui.Tester, r ui.Rect) {
	p := ui.Point{X: r.X + 5, Y: r.Y + 5}
	tt.ClickAt(p)
	tt.PressButton(p, 0, 2)
	tt.ReleaseButton(p, 0)
}

func TestDropzoneCountsFiles(t *testing.T) {
	paths := listed("/Users/ana/q3.pdf")
	tt := open(t, func() { Dropzone("Upload", paths, DropzoneOptions{}) }, 500, 250)
	if !tt.HasText("1 file added") {
		t.Errorf("texts %q", tt.Texts())
	}
	change(tt, paths, append(slices.Clone(paths.Peek()), "/Users/ana/q4.pdf"))
	uitest.Rests(t, tt, "count")
	if !tt.HasText("2 files added") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMoveDialogNamesTarget(t *testing.T) {
	target := none()
	tt := open(t, func() {
		MoveDialog("Move file", []string{"Projects", "Projects/Billing"}, target, func(string) {}, MoveDialogOptions{})
	}, 500, 300)
	uitest.Click(t, tt, "Projects/Billing")
	uitest.Rests(t, tt, "target")
	if !tt.HasText("Move to Projects/Billing") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, `files: MoveDialog "x" needs unique relative folder paths`, func() {
		MoveDialog("x", []string{"a", "a"}, none(), func(string) {}, MoveDialogOptions{})
	})
}

func TestPathBarKeepsIdentityAcrossPaths(t *testing.T) {
	parts, at := listed("Home", "Projects", "Billing"), ui.NewSignal(2)
	tt := open(t, func() { PathBar("Path", parts, at) }, 500, 200)
	p := middleOf(uitest.Find(t, tt, "Projects"))
	tt.PressButton(p, 0, 1)
	change(tt, parts, []string{"Home", "Photos", "2026"})
	tt.ReleaseButton(p, 0)
	tt.Frame()
	if at.Peek() != 2 {
		t.Errorf("a new folder under the pointer fired: at %d", at.Peek())
	}
}
