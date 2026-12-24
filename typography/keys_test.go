package typography

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestKbd(t *testing.T) {
	pressed := ui.NewSignal(false)
	tt := uitest.Open(t, func() { Kbd("S", pressed) }, 300, 200)
	before := uitest.Find(t, tt, "S").Y
	if tt.Animating() || tt.FrameRequested() {
		t.Error("the cap moves before a match")
	}
	for range 2 {
		pressed.Set(true)
		tt.Frame()
		if !tt.Animating() && !tt.FrameRequested() {
			t.Fatal("match did not start the press")
		}
		tt.Advance(44 * time.Millisecond)
		if got := uitest.Find(t, tt, "S").Y - before; got <= 1 || got > 2 {
			t.Errorf("cap went down %v, want about 2", got)
		}
		uitest.Settles(t, tt, "Kbd release")
		if got := uitest.Find(t, tt, "S").Y; got != before {
			t.Errorf("cap rests at %v, want %v", got, before)
		}
		pressed.Set(false)
		tt.Frame()
		if tt.Animating() || tt.FrameRequested() {
			t.Error("the end of a match moved the cap")
		}
	}
}

func TestKbdFollowsItsLabel(t *testing.T) {
	label := ui.NewSignal("S")
	tt := uitest.Open(t, func() { Kbd(label, false) }, 300, 200)
	label.Set("D")
	tt.Frame()
	if !tt.HasExactText("D") || tt.HasExactText("S") {
		t.Errorf("texts %q", tt.Texts())
	}
}

// A plain true presses once, as the cap is built.
func TestKbdBuiltPressed(t *testing.T) {
	tt := uitest.Open(t, func() { Kbd("S", true) }, 300, 200)
	uitest.Settles(t, tt, "Kbd built pressed")
}

func TestKeyboardHintsAllowShortcuts(t *testing.T) {
	s, combo := 0, 0
	tt := uitest.Open(t, func() {
		Kbd("S", false)
		KeyCombo([]string{"Ctrl", "K"}, false)
		ui.Shortcut(0, ui.KeyS, func() { s++ })
		ui.Shortcut(ui.Cmd, ui.KeyK, func() { combo++ })
	}, 300, 200)
	tt.Key(0, ui.KeyS)
	tt.Key(ui.Cmd, ui.KeyK)
	if s != 1 || combo != 1 {
		t.Errorf("application actions: S %d, combo %d", s, combo)
	}
}

func TestKeyCombo(t *testing.T) {
	matched := ui.NewSignal(false)
	tt := uitest.Open(t, func() { KeyCombo([]string{"Ctrl", "K"}, matched) }, 300, 200)
	y := func(label string) float32 { return uitest.Find(t, tt, label).Y }
	ctrl, k := y("Ctrl"), y("K")
	if textCount(tt, "+") != 1 {
		t.Errorf("texts %q, want one +", tt.Texts())
	}
	matched.Set(true)
	tt.Frame()
	matched.Set(false)
	tt.Advance(20 * time.Millisecond)
	if y("Ctrl") <= ctrl {
		t.Error("first cap did not press")
	}
	if y("K") != k {
		t.Error("second cap pressed before its turn")
	}
	tt.Advance(60 * time.Millisecond)
	if y("K") <= k {
		t.Error("second cap did not press")
	}
	uitest.Settles(t, tt, "KeyCombo")
	if y("Ctrl") != ctrl || y("K") != k {
		t.Error("caps did not return to rest")
	}
	refuses(t, "typography: KeyCombo needs labels", func() { KeyCombo(nil, false) })
}
