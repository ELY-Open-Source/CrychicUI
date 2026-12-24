package files

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestColumnBrowserScrollsLongColumns(t *testing.T) {
	var names []string
	for i := range 20 {
		names = append(names, fmt.Sprintf("invoice-%02d.pdf", i+1))
	}
	selected := listed("")
	tt := open(t, func() { ColumnBrowser("Browse", [][]string{names}, selected) }, 500, 400)
	tt.Scroll(middleOf(uitest.Find(t, tt, names[0])), 0, 2000)
	uitest.Rests(t, tt, "scroll")
	if r := uitest.Find(t, tt, names[19]); r.H == 0 {
		t.Fatal("the last row has no height after scrolling")
	}
	uitest.Click(t, tt, names[19])
	if selected.Peek()[0] != names[19] {
		t.Errorf("selected %q", selected.Peek())
	}
}

func TestColumnBrowserKeysWholePaths(t *testing.T) {
	columns := [][]string{{"Finance", "Marketing"}, {"Reports"}, {"budget.xlsx"}}
	selected := listed("Finance", "Reports", "")
	tt := open(t, func() { ColumnBrowser("Browse", columns, selected) }, 600, 300)
	p := middleOf(uitest.Find(t, tt, "budget.xlsx"))
	tt.PressButton(p, 0, 1)
	change(tt, selected, []string{"Marketing", "Reports", ""})
	tt.ReleaseButton(p, 0)
	tt.Frame()
	if selected.Peek()[2] != "" {
		t.Errorf("a file under a new ancestor took the held click: %q", selected.Peek())
	}
}

func TestCopyNeverBecomesAKey(t *testing.T) {
	render := func(view func()) { ui.Render(view, 500, 400, 1) }
	render(func() { Storage("Storage", []StoragePart{{"f", "Free", 1}}, bytesOf(10), StorageOptions{}) })
	render(func() { Compress("Zip", bytesOf(10), bytesOf(5), CompressOptions{Before: "Size", After: "Size"}) })
	f := FileItem{Name: "a.txt"}
	render(func() {
		Conflict("a.txt", f, f, ui.NewSignal(ConflictNone), ConflictOptions{Yours: "Copy", Theirs: "Copy"})
	})
}

func TestZipListTotals(t *testing.T) {
	half := []ZipEntry{{"a", "a", math.MaxInt64 / 2, math.MaxInt64 / 4}, {"b", "b", math.MaxInt64 / 2, math.MaxInt64 / 4}}
	tt := open(t, func() { ZipList("big.zip", half, none(), ZipListOptions{}) }, 500, 300)
	if !tt.HasText("−50%") {
		t.Errorf("savings %q", tt.Texts())
	}
	panics(t, `files: ZipList "x" totals exceed int64`, func() {
		ZipList("x", []ZipEntry{{ID: "a", Name: "a", Size: math.MaxInt64}, {ID: "b", Name: "b", Size: 1}}, none(), ZipListOptions{})
	})
}

func TestDownloadRowLongWait(t *testing.T) {
	item := FileItem{Name: "archive.tar", Size: 10_000_000_000}
	tt := open(t, func() { DownloadRow(item, 0.0, bytesOf(1), ui.NewSignal(false), DownloadRowOptions{}) }, 500, 200)
	if strings.Contains(strings.Join(tt.Texts(), " "), "-") || !tt.HasText("115740d left") {
		t.Errorf("texts %q", tt.Texts())
	}
	for secs, want := range map[float64]string{45.9: "45s", 724: "12m 4s", 5400: "1h 30m", 1e10: "115740d"} {
		if got := leftText(secs); got != want {
			t.Errorf("leftText(%v) = %q, want %q", secs, got, want)
		}
	}
}

func TestChipsStayInsideAndHover(t *testing.T) {
	long := strings.Repeat("contract", 25)
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(10), s.Gap(8)).Children(func() {
			FileTags("Tags", []string{long}, listed[string]())
			FileTypeFilter("Types", []TypeCount{{"c", long, "a.pdf", 3}}, none())
		})
	}, 600, 300)
	uitest.Rests(t, tt, "arrival")
	tag, kind := uitest.Find(t, tt, long), uitest.Find(t, tt, long+" 3")
	if tag.X+tag.W > 311 || kind.X+kind.W > 311 {
		t.Errorf("chips run to %v and %v past 310", tag.X+tag.W, kind.X+kind.W)
	}
	tt.MoveTo(middleOf(tag))
	tt.Frame()
	if !animating(tt) {
		t.Error("a tag does not answer hover")
	}
}
