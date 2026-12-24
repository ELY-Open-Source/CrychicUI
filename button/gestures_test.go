package button

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func inset(view func()) func() {
	return func() { ui.Column().Style(s.Padding(50)).Children(view) }
}

func TestRippleButton(t *testing.T) {
	tt := show(t, func() { RippleButton("Ripple", nothing) })
	uitest.Rests(t, tt, "arrival")
	uitest.Click(t, tt, "Ripple")
	uitest.Settles(t, tt, "RippleButton")
}

func TestRippleButtonPressOrigin(t *testing.T) {
	tt := show(t, inset(func() { RippleButton("Ripple", nothing) }))
	r := box(t, tt, "Ripple")
	press, release := at(r.X+6, r.Y+r.H-4), at(r.X+r.W-6, r.Y+r.H-4)
	before := tt.Image()
	tt.Press(press, 0)
	tt.MoveTo(at(290, 10))
	tt.MoveTo(release)
	tt.Release(release)
	tt.Advance(50 * time.Millisecond)
	img := tt.Image()
	if x, y := int(press.X), int(press.Y); img.RGBAAt(x, y) == before.RGBAAt(x, y) {
		t.Error("ripple did not start at the press point")
	}
	if x, y := int(release.X), int(release.Y); img.RGBAAt(x, y) != before.RGBAAt(x, y) {
		t.Error("ripple started at the release point")
	}
}

// TestRippleButtonKeyOrigin finds a key's ripple at the centre.
func TestRippleButtonKeyOrigin(t *testing.T) {
	tt := show(t, inset(func() { RippleButton("Ripple", nothing) }))
	r := box(t, tt, "Ripple")
	tt.ClickAt(at(r.X+6, r.Y+r.H-4))
	uitest.Rests(t, tt, "first ripple")
	tt.Key(0, ui.KeyTab)
	uitest.Rests(t, tt, "focus")
	before := tt.Image()
	tt.Key(0, ui.KeyEnter)
	tt.Advance(16 * time.Millisecond)
	img, y := tt.Image(), int(r.Y+4)
	if x := int(r.X + r.W/2); img.RGBAAt(x, y) == before.RGBAAt(x, y) {
		t.Error("no ripple at the centre")
	}
	if x := int(r.X + 5); img.RGBAAt(x, y) != before.RGBAAt(x, y) {
		t.Error("the ripple starts at the last press")
	}
}

func TestMagneticButton(t *testing.T) {
	tt := show(t, inset(func() { MagneticButton("Magnetic", nothing) }))
	r := box(t, tt, "Magnetic")
	tt.MoveTo(at(r.X+2, r.Y+r.H/2))
	uitest.Settles(t, tt, "MagneticButton toward")
	if got := box(t, tt, "Magnetic"); got.X >= r.X {
		t.Errorf("button did not lean: %v to %v", r, got)
	}
	tt.MoveTo(at(290, 190))
	uitest.Settles(t, tt, "MagneticButton back")
	if got := box(t, tt, "Magnetic"); got.X != r.X {
		t.Errorf("button did not return: %v to %v", r, got)
	}
}

func TestShimmerButton(t *testing.T) {
	tt := show(t, func() { ShimmerButton("Shimmer", nothing) })
	for range 2 {
		if !tt.Animating() {
			t.Error("shimmer does not loop")
		}
		tt.Advance(3 * time.Second)
	}
}

func TestPulseButton(t *testing.T) {
	tt := framed(t, func() { PulseButton("Pulse", nothing) })
	r, back := box(t, tt, "Pulse"), ui.LightTheme().Background
	tt.Advance(3 * time.Second)
	if !tt.Animating() {
		t.Error("pulse did not loop")
	}
	if outside(tt, r, back) == 0 {
		t.Error("no ring is painted")
	}
	uitest.Click(t, tt, "Pulse")
	uitest.Rests(t, tt, "PulseButton click")
	if n := outside(tt, r, back); n != 0 {
		t.Errorf("the ring keeps %d pixels after a click", n)
	}
}

// TestDrawnLoops paints new frames, under Reduce Motion too.
func TestDrawnLoops(t *testing.T) {
	ran := 0
	for name, view := range map[string]func(){
		"PulseButton":   func() { PulseButton("Go", nothing) },
		"ShimmerButton": func() { ShimmerButton("Go", nothing) },
		"VoiceButton":   func() { VoiceButton(ui.NewSignal(true), VoiceButtonOptions{}) },
	} {
		for _, reduced := range []bool{false, true} {
			ran++
			tt := framed(t, view)
			tt.SetPreferences(ui.Preferences{ReduceMotion: reduced})
			tt.SetDark(true)
			rest(tt)
			// The sheen is out of sight for a while.
			if n := moves(tt); n < 7 {
				t.Errorf("%s, reduced %v: the picture changes in %d of 10 steps", name, reduced, n)
			}
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// half is a disabled thumb's green over its track.
func half(theme *ui.Theme) s.Color { return theme.Success.Mix(theme.Surface, 0.5) }

func slide(t *testing.T, done *int) *ui.Tester {
	return show(t, func() { SlideConfirm("Slide to confirm", counts(done), SlideConfirmOptions{}) })
}

func TestSlideConfirm(t *testing.T) {
	for _, tc := range []struct {
		name string
		to   float32
		wait time.Duration
		want int
	}{{"short drag", 60, 0, 0}, {"short fling", 140, time.Millisecond, 0}, {"most of the way", 215, 0, 1}, {"full drag", 270, 0, 1}} {
		done := 0
		tt := slide(t, &done)
		cues := uitest.Baseline()
		tt.Press(at(20, 20), 0)
		tt.MoveTo(at(tc.to, 20))
		tt.Advance(tc.wait)
		if done != 0 {
			t.Errorf("%s: confirmed before the release", tc.name)
		}
		tt.Release(at(tc.to, 20))
		uitest.Rests(t, tt, tc.name)
		if done != tc.want {
			t.Errorf("%s: confirmed %d times, want %d", tc.name, done, tc.want)
		}
		if tc.want == 0 {
			uitest.Cues(t, cues)
			continue
		}
		uitest.Cues(t, cues, sound.Success)
		if !near(tt.Image(), 226, 20, half(ui.LightTheme())) {
			t.Errorf("%s: the thumb shows no success at the end", tc.name)
		}
		tt.Drag(at(236, 20), at(20, 20))
		tt.Drag(at(20, 20), at(270, 20))
		uitest.Rests(t, tt, tc.name)
		if done != tc.want {
			t.Errorf("%s: confirmed again", tc.name)
		}
	}
}

func TestSlideConfirmCatchSpring(t *testing.T) {
	done := 0
	tt := slide(t, &done)
	tt.Press(at(20, 20), 0)
	tt.MoveTo(at(60, 20))
	tt.Release(at(60, 20))
	tt.Advance(50 * time.Millisecond)
	position := func() int {
		img := tt.Image()
		for x := range 300 {
			if near(img, x, 20, ui.LightTheme().Accent) {
				return x
			}
		}
		return -1
	}
	before := position()
	if before < 5 {
		t.Fatalf("thumb at %d, want it on its way back", before)
	}
	tt.Press(at(float32(before), 20), 0)
	tt.MoveTo(at(float32(before+5), 20))
	if after := position(); after < before-1 {
		t.Fatalf("thumb jumped from %d to %d", before, after)
	}
	tt.MoveTo(at(270, 20))
	tt.Release(at(270, 20))
	uitest.Rests(t, tt, "caught drag")
	if done != 1 {
		t.Error("caught drag did not confirm")
	}
}

// TestSlideConfirmAtAnotherSpacing moves the end of the track.
func TestSlideConfirmAtAnotherSpacing(t *testing.T) {
	done := 0
	var c *ui.Context
	tt := show(t, func() {
		c = ui.Current()
		SlideConfirm("Slide to confirm", counts(&done), SlideConfirmOptions{})
	})
	wide := ui.LightTheme()
	wide.Spacing = 6
	c.SetTheme(wide)
	rest(tt)
	tt.Drag(at(30, 30), at(290, 30))
	uitest.Rests(t, tt, "full drag")
	if done != 1 {
		t.Fatalf("confirmed %d times", done)
	}
	img := tt.Image()
	if !near(img, 256-6-4, 30, half(wide)) || near(img, 256-3, 30, half(wide)) {
		t.Error("the thumb does not stop at the inset")
	}
}

func shortcut(onClick func()) ui.Element {
	return ShortcutButton("Command", ui.Cmd, ui.KeyK, []string{"Ctrl", "K"}, onClick)
}

func TestShortcutButton(t *testing.T) {
	fired := 0
	tt := show(t, func() {
		ui.Column().Children(func() {
			shortcut(counts(&fired))
			ui.Button("Focus").AutoFocus()
		})
	})
	cues := uitest.Baseline()
	tt.Key(ui.Cmd, ui.KeyK)
	if fired != 1 {
		t.Errorf("fired %d by the shortcut", fired)
	}
	uitest.Click(t, tt, "Command")
	if fired != 2 || !tt.HasText("Ctrl+K") {
		t.Errorf("fired %d, shows %q", fired, tt.Texts())
	}
	uitest.Cues(t, cues, sound.Tap, sound.Tap)
}

func TestShortcutButtonDisabled(t *testing.T) {
	for name, build := range map[string]func(off *ui.Signal[bool], fn func()){
		"itself":   func(off *ui.Signal[bool], fn func()) { shortcut(fn).Disabled(off) },
		"ancestor": func(off *ui.Signal[bool], fn func()) { ui.Column().Disabled(off).Children(func() { shortcut(fn) }) },
	} {
		off, fired := ui.NewSignal(true), 0
		tt := show(t, func() { build(off, counts(&fired)) })
		cues := uitest.Baseline()
		tt.Key(ui.Cmd, ui.KeyK)
		if fired != 0 {
			t.Errorf("%s: fired while disabled", name)
		}
		uitest.Cues(t, cues)
		off.Set(false)
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyK)
		if fired != 1 {
			t.Errorf("%s: fired %d once enabled", name, fired)
		}
		off.Set(true)
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyK)
		if fired != 1 {
			t.Errorf("%s: fired after it was disabled again", name)
		}
	}
}
