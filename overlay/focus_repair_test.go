package overlay

import (
	"image"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPopoverCardKeepsItsControlsNames(t *testing.T) {
	open, agree := ui.NewSignal(false), ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		PopoverCard(toggle("Open", open), open, func() {
			ui.Text("Ada Lovelace")
			ui.Checkbox(agree, "Follow")
		})
	}, 600, 500)
	press(tt, ui.KeyTab)
	press(tt, ui.KeyEnter)
	panel := focused(tt)
	if panel.Name == "" || panel.Role == ui.RoleCheckBox {
		t.Errorf("focus on role %v, name %q", panel.Role, panel.Name)
	}
	var box string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleCheckBox {
			box = a.Name
		}
	}
	if box != "Follow" {
		t.Errorf("the check box is named %q", box)
	}
	uitest.Click(t, tt, "Ada Lovelace")
	if agree.Peek() {
		t.Error("a click on plain text ticked the box")
	}
}

func TestPopupPanelIsNoTabStop(t *testing.T) {
	open := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		PopoverCard(toggle("Open", open), open, func() {
			ui.Text("Ada")
			block("Inside", 100, 32)
		})
	}, 600, 500)
	press(tt, ui.KeyTab)
	press(tt, ui.KeyEnter)
	panel := focused(tt)
	press(tt, ui.KeyTab)
	if got := focused(tt).Name; got != "Inside" {
		t.Fatalf("Tab went to %q", got)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if got := focused(tt); got.Bounds == panel.Bounds {
		t.Errorf("Shift+Tab stops at the panel %q", got.Name)
	}
}

func TestLightboxPreviousClosesOnOneEscape(t *testing.T) {
	open := ui.NewSignal(false)
	img := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	tt := uitest.Open(t, func() {
		toggle("Open", open)
		Lightbox("T", []Photo{{ID: "a", Image: img}, {ID: "b", Image: img}}, ui.NewSignal("b"), open, LightboxOptions{})
	}, 600, 500)
	press(tt, ui.KeyTab)
	press(tt, ui.KeyEnter)
	press(tt, ui.KeyTab)
	if got := focused(tt).Name; got != "Previous" {
		t.Fatalf("focus on %q", got)
	}
	press(tt, ui.KeyEscape)
	if open.Peek() {
		t.Error("one Escape did not close")
	}
}

func TestCoachmarkLeavesATypingUser(t *testing.T) {
	open, query := ui.NewSignal(false), ui.NewSignal("")
	tt := uitest.Open(t, func() {
		ui.TextInput(query).Label("Search").Style(s.Width(200)).AutoFocus()
		Coachmark(block("Export", 100, 32), "Tip", "Text", open, CoachmarkOptions{})
	}, 600, 500)
	tt.Type("ab")
	turn(tt, open, true)
	tt.Type("cd")
	press(tt, ui.KeyEnter)
	if got := focused(tt).Name; got != "Search" || query.Peek() != "abcd" || !open.Peek() {
		t.Errorf("focus on %q, text %q, open %v", got, query.Peek(), open.Peek())
	}
}

func TestCoachmarkOpenByProgram(t *testing.T) {
	for name, at := range map[string]bool{"at build": true, "later": false} {
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(at)
			tt := uitest.Open(t, func() {
				block("Save", 100, 32).AutoFocus()
				Coachmark(block("Export", 100, 32), "Tip", "Text", open, CoachmarkOptions{})
			}, 600, 500)
			turn(tt, open, true)
			tt.Advance(time.Second)
			if got := focused(tt).Name; got != "Save" {
				t.Errorf("focus on %q", got)
			}
		})
	}
}

func TestCoachmarkTakesTheFocusOnSpace(t *testing.T) {
	open := ui.NewSignal(false)
	tt := uitest.Open(t, func() { Coachmark(toggle("Open", open), "Tip", "Text", open, CoachmarkOptions{}) }, 600, 500)
	press(tt, ui.KeyTab)
	press(tt, ui.KeySpace)
	if got := focused(tt).Name; got != "Got it" {
		t.Errorf("focus on %q", got)
	}
}

func TestCoachmarkForgetsALiftedKey(t *testing.T) {
	open := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		block("Save", 100, 32).AutoFocus()
		Coachmark(block("Export", 100, 32), "Tip", "Text", open, CoachmarkOptions{})
	}, 600, 500)
	press(tt, ui.KeySpace)
	turn(tt, open, true)
	tt.Advance(time.Second)
	if got := focused(tt).Name; got != "Save" {
		t.Errorf("focus on %q", got)
	}
}
