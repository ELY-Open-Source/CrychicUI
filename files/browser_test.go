package files

import (
	"image"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func bytesOf(n int64) func() int64 { return fixed(n) }

func TestStorage(t *testing.T) {
	parts := []StoragePart{{"i", "Images", 40}, {"c", "Code", 10}}
	tt := open(t, func() { Storage("Storage", parts, bytesOf(100), StorageOptions{}) }, 500, 300)
	if !tt.HasText("50 B") || !tt.HasText("of") || !tt.HasText("Images") || !tt.HasText("Free") || !tt.HasText("50%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSyncRow(t *testing.T) {
	item, state := sampleFiles()[0], ui.NewSignal(Syncing)
	tt := uitest.Open(t, uitest.Padded(func() { SyncRow(item, state.Get, SyncRowOptions{}) }), 500, 150)
	tt.Advance(3e9)
	if !animating(tt) || !tt.HasText("Syncing") {
		t.Errorf("animating %v texts %q", animating(tt), tt.Texts())
	}
	change(tt, state, Synced)
	uitest.Rests(t, tt, "synced")
	if !tt.HasText("Synced") {
		t.Errorf("texts %q", tt.Texts())
	}
	change(tt, state, Syncing)
	tt.Advance(3e9)
	if !animating(tt) {
		t.Error("a second sync does not spin")
	}
	open(t, func() { SyncRow(item, fixed(Synced), SyncRowOptions{}) }, 500, 150)
}

func TestDownloadRow(t *testing.T) {
	opened, changed := ui.NewSignal(false), 0
	tt := open(t, func() {
		DownloadRow(sampleFiles()[0], 1.0, bytesOf(20), opened, DownloadRowOptions{}).OnChange(func() { changed++ })
	}, 500, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Open")
	if !opened.Peek() || changed != 1 {
		t.Errorf("opened %v changed %d", opened.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Success)
}

func TestZipList(t *testing.T) {
	opened := none()
	entries := []ZipEntry{{"a", "a.txt", 100, 40}}
	tt := open(t, func() { ZipList("Archive", entries, opened, ZipListOptions{}) }, 500, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "a.txt")
	uitest.Rests(t, tt, "open")
	if opened.Peek() != "a" || !tt.HasText("Compressed") || !tt.HasText("−60%") {
		t.Errorf("opened %q texts %q", opened.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Toggle)
}

func sampleImages() []ImageFile {
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))
	return []ImageFile{{sampleFiles()[0], bitmap}, {sampleFiles()[1], bitmap}}
}

func TestImageFiles(t *testing.T) {
	selected := none()
	tt := open(t, func() { ImageFiles("Images", sampleImages(), selected) }, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "a.go")
	if selected.Peek() != "a" {
		t.Errorf("selected %q", selected.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestCompress(t *testing.T) {
	after := ui.NewSignal(int64(50))
	tt := open(t, func() { Compress("Compress", bytesOf(100), after.Get, CompressOptions{}) }, 500, 180)
	if !tt.HasText("50 B smaller") {
		t.Errorf("texts %q", tt.Texts())
	}
	change(tt, after, 130)
	uitest.Settles(t, tt, "a new size")
	if !tt.HasText("30 B larger") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestCompressGrowth(t *testing.T) {
	open(t, func() { Compress("Grow", bytesOf(1), bytesOf(9), CompressOptions{}) }, 500, 180)
	open(t, func() { Compress("Empty", bytesOf(0), bytesOf(0), CompressOptions{}) }, 500, 180)
}

func TestCompressCopy(t *testing.T) {
	tt := open(t, func() { Compress("Grow", bytesOf(1), bytesOf(9), CompressOptions{Larger: "%s more"}) }, 500, 180)
	if !tt.HasText("8 B more") {
		t.Errorf("custom copy %q", tt.Texts())
	}
}

func TestFileSearch(t *testing.T) {
	query, kind, selected := none(), none(), none()
	tt := open(t, func() { FileSearch("Search", sampleFiles(), query, kind, selected, FileSearchOptions{}) }, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, ".go")
	uitest.Rests(t, tt, "filter")
	if kind.Peek() != ".go" || tt.HasText("z.txt") {
		t.Errorf("kind %q texts %q", kind.Peek(), tt.Texts())
	}
	uitest.Click(t, tt, "a.go")
	if selected.Peek() != "a" {
		t.Errorf("selected %q", selected.Peek())
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	change(tt, query, "nothing like it")
	uitest.Rests(t, tt, "query")
	if !tt.HasText("No files match") || tt.HasText("a.go") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestFileSearchNoopFilter(t *testing.T) {
	changed := 0
	tt := open(t, func() {
		FileSearch("Search", sampleFiles(), none(), none(), none(), FileSearchOptions{}).OnChange(func() { changed++ })
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "All")
	if changed != 0 {
		t.Errorf("active All reported %d changes", changed)
	}
	uitest.Cues(t, before)
}

func TestColumnBrowser(t *testing.T) {
	selected := listed("home", "old")
	columns := [][]string{{"home", "docs"}, {"old"}}
	tt := open(t, func() { ColumnBrowser("Browse", columns, selected) }, 500, 250)
	before := uitest.Baseline()
	uitest.Click(t, tt, "docs")
	if now := selected.Peek(); now[0] != "docs" || now[1] != "" {
		t.Errorf("selected %q", now)
	}
	uitest.Cues(t, before, sound.Select)
}

func TestFileCrumbs(t *testing.T) {
	at := ui.NewSignal(0)
	tt := open(t, func() { FileCrumbs("Path", []string{"home", "docs"}, at, FileCrumbsOptions{}) }, 500, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "docs")
	choose(t, tt, "Open")
	if at.Peek() != 1 {
		t.Errorf("at %d", at.Peek())
	}
	uitest.Cues(t, before, sound.Open)
}

func TestQuotaWarning(t *testing.T) {
	upgraded := ui.NewSignal(false)
	tt := open(t, func() { QuotaWarning(bytesOf(90), bytesOf(100), upgraded, QuotaWarningOptions{}) }, 500, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Upgrade")
	if !upgraded.Peek() {
		t.Error("quota was not upgraded")
	}
	uitest.Rests(t, tt, "upgrade")
	if !tt.HasText("Plan upgraded") || tt.HasText("Upgrade") {
		t.Errorf("texts %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Warning)
}

func TestStarred(t *testing.T) {
	starred := listed[string]()
	tt := open(t, func() { Starred("Starred", sampleFiles(), starred, StarredOptions{}) }, 500, 220)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Star a.go")
	if now := starred.Peek(); len(now) != 1 || now[0] != "a" {
		t.Errorf("starred %q", now)
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestConflict(t *testing.T) {
	choice := ui.NewSignal(ConflictNone)
	mine, theirs := sampleFiles()[0], sampleFiles()[1]
	tt := open(t, func() { Conflict("Conflict", mine, theirs, choice, ConflictOptions{}) }, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Keep both")
	if choice.Peek() != KeepBoth {
		t.Errorf("choice %v", choice.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestSelectBar(t *testing.T) {
	action, count := SelectNone, ui.NewSignal(3)
	tt := open(t, func() {
		SelectBar(func() float64 { return float64(count.Get()) }, func(a SelectAction) { action = a }, SelectBarOptions{})
	}, 500, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Delete")
	if action != SelectDelete {
		t.Errorf("action %v", action)
	}
	uitest.Cues(t, before, sound.Tap)
	change(tt, count, 4)
	uitest.Rests(t, tt, "count")
	if !tt.HasText("4 selected") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestFileTags(t *testing.T) {
	selected := listed[string]()
	tt := open(t, func() { FileTags("Tags", []string{"work", "urgent"}, selected) }, 500, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "urgent")
	if now := selected.Peek(); len(now) != 1 || now[0] != "urgent" {
		t.Errorf("selected %q", now)
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestUploadButtonRow(t *testing.T) {
	action := UploadNone
	tt := open(t, func() { UploadButtonRow(func(a UploadAction) { action = a }, UploadButtonRowOptions{}) }, 500, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Upload")
	if action != UploadFiles {
		t.Errorf("action %v", action)
	}
	uitest.Click(t, tt, "New")
	choose(t, tt, "New folder")
	if action != UploadNewFolder {
		t.Errorf("menu action %v", action)
	}
	uitest.Cues(t, before, sound.Open, sound.Open)
}

func TestFileTypeFilter(t *testing.T) {
	selected := none()
	types := []TypeCount{{"t", "Text", "a.txt", 2}, {"g", "Go", "a.go", 1}}
	tt := open(t, func() { FileTypeFilter("Types", types, selected) }, 500, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Go 1")
	if selected.Peek() != "g" {
		t.Errorf("selected %q", selected.Peek())
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestThumbsCopy(t *testing.T) {
	tt := open(t, func() {
		Thumbs("Thumbs", sampleFiles(), ui.NewSignal(1.0), none(), ThumbsOptions{Zoom: "Magnification"})
	}, 500, 350)
	if !tt.HasText("Magnification") {
		t.Errorf("custom zoom %q", tt.Texts())
	}
}

func TestThumbs(t *testing.T) {
	zoom, selected, changed := ui.NewSignal(1.0), none(), 0
	tt := open(t, func() {
		Thumbs("Thumbs", sampleFiles(), zoom, selected, ThumbsOptions{}).OnChange(func() { changed++ })
	}, 500, 350)
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if zoom.Peek() <= 1 || changed != 1 {
		t.Errorf("zoom %v changed %d", zoom.Peek(), changed)
	}
	uitest.Click(t, tt, "a.go")
	if selected.Peek() != "a" || changed != 2 {
		t.Errorf("selected %q changed %d", selected.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick, sound.Select)
}
