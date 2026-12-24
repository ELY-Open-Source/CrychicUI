package files

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestDownloadRowTimeLeft(t *testing.T) {
	item, share := FileItem{Name: "dataset.zip", Size: 10_000_000}, ui.NewSignal(0.5)
	tt := open(t, func() { DownloadRow(item, share, bytesOf(1_000_000), ui.NewSignal(false), DownloadRowOptions{}) }, 500, 200)
	if !tt.HasText("5s left") || tt.HasText("Open") {
		t.Errorf("texts %q", tt.Texts())
	}
	change(tt, share, 1)
	uitest.Settles(t, tt, "the last half")
	if !tt.HasText("Open") || tt.HasText("5s left") {
		t.Errorf("done texts %q", tt.Texts())
	}
}

func TestColumnBrowserHidesUnchosenDepths(t *testing.T) {
	columns := [][]string{{"Finance", "Marketing"}, {"Reports", "Receipts"}, {"Q3.pdf"}}
	selected := listed("Finance", "", "")
	tt := open(t, func() { ColumnBrowser("Browse", columns, selected) }, 600, 300)
	if !tt.HasText("Reports") || tt.HasText("Q3.pdf") {
		t.Fatalf("texts %q", tt.Texts())
	}
	uitest.Click(t, tt, "Reports")
	uitest.Rests(t, tt, "third column")
	if selected.Peek()[1] != "Reports" || !tt.HasText("Q3.pdf") {
		t.Errorf("selected %q texts %q", selected.Peek(), tt.Texts())
	}
	uitest.Click(t, tt, "Marketing")
	uitest.Rests(t, tt, "another folder")
	if selected.Peek()[1] != "" || tt.HasText("Q3.pdf") {
		t.Errorf("deeper columns stayed: %q %q", selected.Peek(), tt.Texts())
	}
}

func TestConflictShowsBothCopies(t *testing.T) {
	at := time.Date(2026, 10, 24, 9, 0, 0, 0, time.UTC)
	mine := FileItem{Name: "budget.xlsx", Size: 120_000, Modified: at}
	theirs := FileItem{Name: "budget.xlsx", Size: 98_000, Modified: at.Add(-time.Hour)}
	tt := open(t, func() {
		Conflict("budget.xlsx changed twice", mine, theirs, ui.NewSignal(ConflictNone), ConflictOptions{})
	}, 500, 300)
	if !tt.HasText("Your copy") || !tt.HasText("Their copy") || !tt.HasText("Oct 24, 08:00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestFileTagsAndThumbsMove(t *testing.T) {
	flags := listed[string]()
	tags := open(t, func() { FileTags("Tags", []string{"Invoices", "Urgent"}, flags) }, 500, 150)
	change(tags, flags, slices.Clone([]string{"Urgent"}))
	if !animating(tags) {
		t.Error("the tag check does not pop")
	}
	uitest.Rests(t, tags, "tag check")
	uitest.Click(t, tags, "Urgent")
	if !animating(tags) || len(flags.Peek()) != 0 {
		t.Errorf("a clicked tag does not pop off: %q", flags.Peek())
	}
	zoom := ui.NewSignal(1.0)
	thumbs := open(t, func() { Thumbs("Thumbs", sampleFiles(), zoom, none(), ThumbsOptions{}) }, 500, 400)
	before := uitest.Find(t, thumbs, "a.go")
	change(thumbs, zoom, 2)
	uitest.Settles(t, thumbs, "tiles growing to the new zoom")
	if after := uitest.Find(t, thumbs, "a.go"); after.W <= before.W {
		t.Errorf("tile did not grow: %v -> %v", before.W, after.W)
	}
}
