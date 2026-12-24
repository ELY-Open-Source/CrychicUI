package form

import (
	"image"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTakesKeepsTheFirstDrop(t *testing.T) {
	path := text("")
	before := uitest.Baseline()
	tt, changed := show(t, 100, 100, func() ui.Element {
		root := ui.Box().Style(s.Size(100, 100))
		takes(root, path, "Test")
		return root
	})
	at := ui.Point{X: 50, Y: 50}
	if !tt.DropFiles(at, "/tmp/a.png", "/tmp/b.png") {
		t.Fatal("took no files")
	}
	tt.Frame()
	if path.Peek() != "/tmp/a.png" {
		t.Errorf("path %q", path.Peek())
	}
	heard(t, changed, 1, "a drop")
	tt.DropFiles(at, "/tmp/a.png")
	heard(t, changed, 0, "the same file again")
	cues(t, before, sound.Drop, sound.Drop)
}

func TestFileField(t *testing.T) {
	path, browsed := text(""), 0
	before := uitest.Baseline()
	tt, changed := show(t, 400, 100, func() ui.Element {
		return FileField("Attachment", path, counts(&browsed), FileFieldOptions{})
	})
	shown(t, tt, "Drop a file here")
	if _, ok := tt.Find("Remove file"); ok {
		t.Error("remove shown with no file")
	}
	click(t, tt, "Browse")
	path.Set("/tmp/report.pdf")
	tt.Frame()
	shown(t, tt, "report.pdf")
	click(t, tt, "Remove file")
	if path.Peek() != "" || browsed != 1 {
		t.Errorf("path %q, browsed %d", path.Peek(), browsed)
	}
	heard(t, changed, 1, "the file removed")
	cues(t, before, sound.Open, sound.Delete)
	uitest.Rests(t, tt, "FileField")
	still, at := shot(tt), ui.Point{X: 40, Y: 25}
	if !tt.DragFiles(at) {
		t.Fatal("took no drag")
	}
	uitest.Settles(t, tt, "FileField under a drag")
	if shot(tt) == still {
		t.Error("a drag over it did not show")
	}
	tt.DropFiles(at, "/tmp/new.txt")
	tt.Frame()
	shown(t, tt, "new.txt")
	heard(t, changed, 1, "a drop")
	rejects(t, "form: FileField needs a label and a path", func() { FileField("A", nil, nop, FileFieldOptions{}) })
}

func TestImageField(t *testing.T) {
	path, picked := text("/tmp/cat.png"), 0
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	pic := ui.NewSignal(ui.NewBitmap(img))
	before := uitest.Baseline()
	tt, changed := show(t, 400, 120, func() ui.Element {
		return ImageField("Photo", path, pic.Get, counts(&picked), ImageFieldOptions{})
	})
	click(t, tt, "Replace")
	click(t, tt, "Remove image")
	if path.Peek() != "" || picked != 1 {
		t.Errorf("path %q, picked %d", path.Peek(), picked)
	}
	heard(t, changed, 1, "the image removed")
	shown(t, tt, "Drop an image")
	click(t, tt, "Choose image")
	if picked != 2 {
		t.Errorf("the empty field offered no picker: %d", picked)
	}
	cues(t, before, sound.Open, sound.Delete, sound.Open)
	uitest.Rests(t, tt, "ImageField")
	old := shot(tt)
	pic.Set(nil)
	tt.Frame()
	uitest.Rests(t, tt, "ImageField without a picture")
	if shot(tt) == old {
		t.Error("the picture stayed")
	}
}

func TestBugReport(t *testing.T) {
	v := ui.NewSignal(Bug{Severity: "Low"})
	sent, attached := 0, 0
	before := uitest.Baseline()
	tt, changed := show(t, 500, 600, func() ui.Element {
		return BugReport(v, []string{"Low", "High"}, counts(&sent), counts(&attached), BugReportOptions{})
	})
	click(t, tt, "Send report")
	typeInto(t, tt, "Title", "Crash on save")
	typeInto(t, tt, "Steps to reproduce", "Open, save")
	heard(t, changed, 2, "two texts")
	click(t, tt, "Browse")
	click(t, tt, "Send report")
	if sent != 1 || attached != 1 || v.Peek() != (Bug{"Crash on save", "Open, save", "Low", ""}) {
		t.Errorf("sent %d, attached %d, value %+v", sent, attached, v.Peek())
	}
	cues(t, before, sound.Open, sound.Send)
	v.Set(Bug{"Slow", "Wait", "High", "/tmp/trace.log"})
	tt.Frame()
	holds(t, tt, "Title", "Slow")
	shown(t, tt, "trace.log")
	heard(t, changed, 0, "the app's own bug")
	rejects(t, "form: BugReport needs a value and severities", func() { BugReport(v, nil, nop, nop, BugReportOptions{}) })
}
