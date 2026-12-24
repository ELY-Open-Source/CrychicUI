package overlay

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestModal(t *testing.T) {
	open, closed := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		Modal("Settings", open, ModalOptions{OnClose: bump(&closed)}, func() { ui.Text("Body") })
	}, 600, 400)
	before := uitest.Baseline()
	turn(tt, open, true)
	if !tt.HasText("Body") || !tt.Animating() {
		t.Fatalf("did not scale in: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "Modal")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || closed != 1 || tt.HasText("Body") {
		t.Fatalf("Escape: open %v, closed %d", open.Peek(), closed)
	}
	turn(tt, open, true)
	uitest.Click(t, tt, "Close")
	if open.Peek() || closed != 2 {
		t.Errorf("close button: open %v, closed %d", open.Peek(), closed)
	}
	uitest.Cues(t, before, sound.Open, sound.Close, sound.Open, sound.Close)
	turn(tt, open, true)
	turn(tt, open, false)
	if closed != 2 {
		t.Error("the app's own close was reported")
	}
	panics(t, `overlay: Modal "x" needs open and content`, func() { Modal("x", ui.NewSignal(true), ModalOptions{}, nil) })
}

func TestConfirmAndDangerDialogs(t *testing.T) {
	open, yes, closed := ui.NewSignal(true), 0, 0
	tt := uitest.Open(t, func() {
		ConfirmDialog("Publish?", "Everyone will see it.", open, ConfirmDialogOptions{OnAction: heard(&yes), OnClose: bump(&closed)})
	}, 600, 400)
	uitest.Click(t, tt, "Confirm")
	if open.Peek() || yes != 1 {
		t.Fatalf("confirm: open %v, confirmed %d", open.Peek(), yes)
	}
	before := uitest.Baseline()
	turn(tt, open, true)
	uitest.Click(t, tt, "Cancel")
	if open.Peek() || yes != 1 || closed != 1 {
		t.Errorf("cancel: open %v, confirmed %d, closed %d", open.Peek(), yes, closed)
	}
	uitest.Cues(t, before, sound.Open, sound.Tap)

	open, yes = ui.NewSignal(false), 0
	td := uitest.Open(t, func() {
		DangerDialog("Delete project?", "This cannot be undone.", open, DangerDialogOptions{OnAction: heard(&yes)})
	}, 600, 400)
	before = uitest.Baseline()
	turn(td, open, true)
	uitest.Click(t, td, "Delete")
	if open.Peek() || yes != 1 {
		t.Errorf("danger: open %v, confirmed %d", open.Peek(), yes)
	}
	uitest.Cues(t, before, sound.Warning, sound.Delete)
}

func TestPromptDialog(t *testing.T) {
	value, open, changed := ui.NewSignal("old"), ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		PromptDialog("Rename", value, open, PromptDialogOptions{OnAction: heard(&changed), OnClose: bump(&changed)})
	}, 600, 400)
	turn(tt, open, true)
	before := uitest.Baseline()
	tt.Command("selectAll")
	tt.Type("Ada")
	tt.Frame()
	if value.Peek() != "old" || changed != 0 {
		t.Fatalf("typing reached the value: %q, changed %d", value.Peek(), changed)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value.Peek() != "Ada" || open.Peek() || changed != 1 {
		t.Fatalf("Enter: value %q, open %v, changed %d", value.Peek(), open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Success)
	uitest.Rests(t, tt, "submitted")
	turn(tt, open, true)
	tt.Command("selectAll")
	tt.Type(" ")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !open.Peek() || value.Peek() != "Ada" {
		t.Errorf("blank submitted: open %v, value %q", open.Peek(), value.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || value.Peek() != "Ada" || changed != 2 {
		t.Errorf("Escape: open %v, value %q, changed %d", open.Peek(), value.Peek(), changed)
	}
}

func TestFullscreenModal(t *testing.T) {
	open := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		FullscreenModal("Editor", open, FullscreenModalOptions{}, func() { ui.Text("Canvas") })
	}, 600, 400)
	before := uitest.Baseline()
	turn(tt, open, true)
	if !tt.HasText("Canvas") || !tt.Animating() {
		t.Fatalf("did not slide up: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "FullscreenModal")
	if r := uitest.Find(t, tt, "Editor"); r.W < 500 {
		t.Errorf("does not fill the window: %+v", r)
	}
	uitest.Click(t, tt, "Close")
	if open.Peek() {
		t.Error("still open")
	}
	uitest.Cues(t, before, sound.Open)
}

func TestWhatsNew(t *testing.T) {
	page, open, changed := ui.NewSignal("themes"), ui.NewSignal(true), 0
	fs := []Feature{{"themes", "sparkles", "Themes", "Pick a look."}, {"speed", "zap", "Speed", "Twice as fast."}, {"alerts", "bell", "Alerts", "Hear about it."}}
	tt := uitest.Open(t, func() {
		WhatsNew("What's new", fs, page, open, WhatsNewOptions{OnChange: bump(&changed), OnClose: bump(&changed)})
	}, 600, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Next")
	if page.Peek() != "speed" || !tt.Animating() {
		t.Fatalf("page %s, sliding %v", page.Peek(), tt.Animating())
	}
	uitest.Click(t, tt, "Back")
	uitest.Click(t, tt, "Next")
	uitest.Click(t, tt, "Next")
	if page.Peek() != "alerts" || tt.HasText("Next") {
		t.Fatalf("last page %s, %q", page.Peek(), tt.Texts())
	}
	uitest.Click(t, tt, "Done")
	if open.Peek() || changed != 5 {
		t.Errorf("done: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Swipe, sound.Swipe, sound.Swipe, sound.Swipe, sound.Tap)
	panics(t, `overlay: WhatsNew "x" needs features, a page and open`, func() {
		WhatsNew("x", fs, ui.NewSignal("other"), ui.NewSignal(true), WhatsNewOptions{})
	})
}
