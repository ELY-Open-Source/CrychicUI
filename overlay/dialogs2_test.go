package overlay

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestShortcutSheet(t *testing.T) {
	groups := []ShortcutGroup{{"Edit", []Shortcut{{"Copy", []string{"Ctrl", "C"}}}}, {"View", []Shortcut{{"Zoom in", []string{"Ctrl", "+"}}}}}
	open, closed := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() { ShortcutSheet("Shortcuts", groups, open, ShortcutSheetOptions{OnClose: bump(&closed)}) }, 700, 500)
	before := uitest.Baseline()
	turn(tt, open, true)
	uitest.Rests(t, tt, "sheet")
	if !tt.HasText("Zoom in") || !tt.HasText("Ctrl") {
		t.Fatalf("sheet %q", tt.Texts())
	}
	uitest.Click(t, tt, "Close")
	if open.Peek() || closed != 1 {
		t.Errorf("close: open %v, closed %d", open.Peek(), closed)
	}
	uitest.Cues(t, before, sound.Open, sound.Close)
	panics(t, `overlay: ShortcutSheet "x" shortcuts need labels and keys`, func() {
		ShortcutSheet("x", []ShortcutGroup{{"A", []Shortcut{{"Copy", nil}}}}, ui.NewSignal(true), ShortcutSheetOptions{})
	})
}

func TestStepDialog(t *testing.T) {
	step, open, changed := ui.NewSignal("name"), ui.NewSignal(true), 0
	steps := []DialogStep{{"name", "Name"}, {"plan", "Plan"}, {"pay", "Pay"}}
	tt := uitest.Open(t, func() {
		StepDialog("Checkout", steps, step, open, func(id string) { ui.Text("Page " + id) },
			StepDialogOptions{Count: "Paso %d de %d", OnChange: bump(&changed), OnAction: heard(&changed), OnClose: bump(&changed)})
	}, 600, 500)
	uitest.Rests(t, tt, "dialog")
	if !tt.HasText("Paso 1 de 3") || !tt.HasText("Page name") {
		t.Fatalf("first step %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Back")
	uitest.Click(t, tt, "Next")
	if step.Peek() != "plan" || !tt.Animating() {
		t.Fatalf("Next: step %s, sliding %v", step.Peek(), tt.Animating())
	}
	uitest.Rests(t, tt, "slide")
	uitest.Click(t, tt, "Next")
	uitest.Rests(t, tt, "last")
	uitest.Click(t, tt, "Done")
	if open.Peek() || changed != 3 {
		t.Errorf("Done: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
}

func TestRenameDialog(t *testing.T) {
	name, open, changed := ui.NewSignal("report.pdf"), ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		RenameDialog("Rename file", name, open, RenameDialogOptions{OnAction: heard(&changed), OnClose: bump(&changed)})
	}, 600, 400)
	turn(tt, open, true)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !open.Peek() || name.Peek() != "report.pdf" {
		t.Fatalf("unchanged Enter: open %v, name %q", open.Peek(), name.Peek())
	}
	before := uitest.Baseline()
	tt.Type("notes")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if name.Peek() != "notes.pdf" || open.Peek() || changed != 1 {
		t.Errorf("rename: name %q, open %v, changed %d", name.Peek(), open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Success)
}

func TestSessionTimeout(t *testing.T) {
	var deadline *ui.Signal[time.Time]
	open := ui.NewSignal(true)
	var said []string
	tt := uitest.Open(t, func() {
		deadline = ui.NewSignal(ui.Current().Now().Add(5 * time.Second))
		SessionTimeout(deadline.Get, open, SessionTimeoutOptions{OnAction: func(id string) { said = append(said, id) }})
	}, 600, 400)
	if !tt.HasText("You will be signed out in 5 s.") {
		t.Fatalf("start %q", tt.Texts())
	}
	tt.Advance(1100 * time.Millisecond)
	if !tt.HasText("You will be signed out in 4 s.") {
		t.Fatalf("a second on %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Stay signed in")
	if open.Peek() || len(said) != 1 || said[0] != "stay" {
		t.Fatalf("stay: open %v, said %q", open.Peek(), said)
	}
	uitest.Rests(t, tt, "stayed")
	deadline.Set(tt.Now().Add(2 * time.Second))
	turn(tt, open, true)
	tt.Advance(3 * time.Second)
	if open.Peek() || len(said) != 2 || said[1] != "expire" {
		t.Errorf("expiry: open %v, said %q", open.Peek(), said)
	}
	uitest.Cues(t, before, sound.Tap, sound.Warning)
	panics(t, "overlay: SessionTimeout needs a deadline and open", func() {
		SessionTimeout(func() time.Time { return time.Time{} }, ui.NewSignal(true), SessionTimeoutOptions{})
	})
}

func TestSessionTimeoutWarnsWhenOpenFromTheStart(t *testing.T) {
	before := uitest.Baseline()
	uitest.Open(t, func() {
		at := ui.Current().Now().Add(time.Minute)
		SessionTimeout(func() time.Time { return at }, ui.NewSignal(true), SessionTimeoutOptions{})
	}, 600, 400)
	uitest.Cues(t, before, sound.Warning)
}

func TestFeedbackWidget(t *testing.T) {
	text, open, sent := ui.NewSignal(""), ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
			FeedbackWidget(text, open, bump(&sent), FeedbackWidgetOptions{})
		})
	}, 600, 500)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Feedback")
	uitest.Rests(t, tt, "form")
	tt.Type("Great")
	tt.Frame()
	uitest.Click(t, tt, "Send")
	if text.Peek() != "Great" || sent != 1 || open.Peek() {
		t.Fatalf("send: text %q, sent %d, open %v", text.Peek(), sent, open.Peek())
	}
	uitest.Cues(t, before, sound.Open, sound.Send)
	text.Set("  ")
	turn(tt, open, true)
	uitest.Rests(t, tt, "reopened")
	uitest.Click(t, tt, "Send")
	if sent != 1 || !open.Peek() {
		t.Errorf("blank send: sent %d, open %v", sent, open.Peek())
	}
}

func TestAskReportsCloses(t *testing.T) {
	for _, rename := range []bool{false, true} {
		value, open, closed := ui.NewSignal("report.pdf"), ui.NewSignal(false), 0
		tt := uitest.Open(t, func() {
			if rename {
				RenameDialog("Rename file", value, open, RenameDialogOptions{OnClose: bump(&closed)})
			} else {
				PromptDialog("Rename file", value, open, PromptDialogOptions{OnClose: bump(&closed)})
			}
		}, 600, 400)
		closes := []func(){
			func() { uitest.Click(t, tt, "Cancel") },
			func() { tt.Key(0, ui.KeyEscape); tt.Frame() },
			func() { tt.ClickAt(ui.Point{X: 5, Y: 5}); tt.Frame() },
		}
		for i, shut := range closes {
			turn(tt, open, true)
			uitest.Rests(t, tt, "dialog")
			shut()
			if open.Peek() || closed != i+1 || value.Peek() != "report.pdf" {
				t.Errorf("rename %v, close %d: open %v, closed %d, value %q", rename, i, open.Peek(), closed, value.Peek())
			}
			uitest.Rests(t, tt, "closed")
		}
	}
}
