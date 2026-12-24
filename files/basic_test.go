package files

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestFileList(t *testing.T) {
	selected, sort, changed := none(), ui.NewSignal(SortName), 0
	tt := open(t, func() {
		FileList("Files", sampleFiles(), selected, sort, FileListOptions{}).OnChange(func() { changed++ })
	}, 600, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Size")
	tt.Frame()
	if sort.Peek() != SortSize || !strings.Contains(strings.Join(tt.Texts(), " "), "z.txt") {
		t.Fatalf("sort %v texts %q", sort.Peek(), tt.Texts())
	}
	texts := tt.Texts()
	zi, ai := slices.Index(texts, "z.txt"), slices.Index(texts, "a.go")
	if zi < 0 || ai < 0 || zi > ai {
		t.Errorf("size order %q", texts)
	}
	uitest.Click(t, tt, "a.go")
	if selected.Peek() != "a" || changed != 2 {
		t.Errorf("selected %q changed %d", selected.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
}

func TestFileGrid(t *testing.T) {
	selected := ui.NewSignal("z")
	tt := open(t, func() { FileGrid("Grid", sampleFiles(), selected, FileGridOptions{}) }, 500, 300)
	beforeImage := bytes.Clone(tt.Image().Pix)
	change(tt, selected, "a")
	uitest.Rests(t, tt, "selection")
	if bytes.Equal(beforeImage, tt.Image().Pix) {
		t.Error("selection has no visible change")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "a.go")
	if selected.Peek() != "a" {
		t.Errorf("selected %q", selected.Peek())
	}
	uitest.Cues(t, before)
}

func TestFileIcon(t *testing.T) {
	if glyph("main.go") != "file-code" || glyph("photo.png") != "image" || glyph("unknown") != "file" {
		t.Error("wrong extension icons")
	}
	name := ui.NewSignal("main.go")
	tt := open(t, func() { FileIcon(name, FileIconOptions{}) }, 100, 100)
	if !tt.HasText("GO") {
		t.Errorf("texts %q", tt.Texts())
	}
	change(tt, name, "photo.png")
	if !moves(tt, 100*time.Millisecond) || !tt.HasText("PNG") {
		t.Errorf("icon does not swap: %q", tt.Texts())
	}
	panics(t, `files: FileIcon needs a name, got ""`, func() { FileIcon("", FileIconOptions{}) })
}

func TestDropzone(t *testing.T) {
	paths, changed := listed[string](), 0
	tt := open(t, func() { Dropzone("Upload", paths, DropzoneOptions{}).OnChange(func() { changed++ }) }, 500, 250)
	if !tt.HasText("Drop files here") {
		t.Errorf("texts %q", tt.Texts())
	}
	before, at := uitest.Baseline(), middleOf(uitest.Find(t, tt, "Drop files here"))
	rest := bytes.Clone(tt.Image().Pix)
	if !tt.DragFiles(at) {
		t.Fatal("the area refuses files")
	}
	tt.Advance(200 * time.Millisecond)
	if bytes.Equal(rest, tt.Image().Pix) {
		t.Error("the border does not wake under a drag")
	}
	tt.DragFilesOut()
	uitest.Rests(t, tt, "drag out")
	if !bytes.Equal(rest, tt.Image().Pix) {
		t.Error("the border stays awake after the drag left")
	}
	tt.DropFiles(at, "/tmp/a", "/tmp/b")
	tt.Frame()
	if got := paths.Peek(); len(got) != 2 || got[1] != "/tmp/b" || changed != 1 {
		t.Errorf("paths %q, changed %d", got, changed)
	}
	uitest.Cues(t, before, sound.Drop)
	uitest.Rests(t, tt, "drop")
}

func TestUploadList(t *testing.T) {
	uploads := listed(UploadItem{"a", "a.txt", 1000, 0.4}, UploadItem{"b", "b.go", 2000, 0.8}, UploadItem{"c", "c.md", 10, 1})
	changed := 0
	tt := open(t, func() { UploadList("Uploads", uploads, UploadListOptions{}).OnChange(func() { changed++ }) }, 500, 300)
	if !tt.HasText("40%") || !tt.HasText("400 B") || !tt.HasText("Done c.md") || tt.HasText("Cancel c.md") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Cancel b.go")
	if now := uploads.Peek(); len(now) != 2 || now[0].Name != "a.txt" || now[1].Name != "c.md" {
		t.Errorf("uploads %v", now)
	}
	uitest.Cues(t, before, sound.Close)
	uitest.Rests(t, tt, "cancel")
	before = uitest.Baseline()
	uitest.Click(t, tt, "Cancel a.txt")
	change(tt, uploads, nil)
	uitest.Rests(t, tt, "empty")
	if !tt.HasText("No uploads") || changed != 2 {
		t.Errorf("changed %d texts %q", changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Close)
}
