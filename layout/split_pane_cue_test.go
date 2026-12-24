package layout

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSplitPaneTicksOnceForEachDrag(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt := uitest.Open(t, uitest.Padded(func() {
		ui.Box().Style(s.Size(400, 200)).Children(func() { SplitPane(size, area("Left"), area("Right")) })
	}), 420, 300)
	tt.Press(at(300, 100), 0)
	tt.MoveTo(at(350, 100))
	tt.Release(at(350, 100))
	tt.Frame()
	uitest.Cues(t, before)
	for i, end := range []ui.Point{at(144, 100), at(174, 280)} {
		tt.Press(at(114+30*float32(i), 100), 0)
		tt.MoveTo(at(124+30*float32(i), 100))
		tt.KeyRepeat(0, ui.KeyRight)
		tt.KeyPress(0, ui.KeyA)
		tt.MoveTo(end)
		tt.Release(end)
		tt.Frame()
		uitest.Cues(t, before, []sound.Cue{sound.Tick, sound.Tick}[:i+1]...)
	}
	if size.Peek() != 160 {
		t.Errorf("size %v, want 160", size.Peek())
	}
}

func TestSplitPaneRemovedInADrag(t *testing.T) {
	size, shown, before := ui.NewSignal[float32](100), ui.NewSignal(true), uitest.Baseline()
	tt := uitest.Open(t, func() {
		ui.Show(shown, func() { SplitPane(size, area("Left"), area("Right")) })
	}, 400, 200)
	tt.Press(at(104, 100), 0)
	tt.MoveTo(at(154, 100))
	shown.Set(false)
	tt.Frame()
	tt.Release(at(154, 100))
	tt.Frame()
	shown.Set(true)
	tt.Frame()
	tt.MoveTo(at(300, 100))
	if l := uitest.Find(t, tt, "Left"); l.W != 150 || size.Peek() != 150 {
		t.Errorf("shown again: width %v, size %v, want 150", l.W, size.Peek())
	}
	uitest.Cues(t, before)
}

func TestSplitPaneHeldKeyTicksOnce(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt, changes := open(t, size, 400, 200)
	if err := tt.Focus("Divider"); err != nil {
		t.Fatal(err)
	}
	for i, hold := range []struct {
		key  ui.Key
		size float32
	}{{ui.KeyRight, 150}, {ui.KeyRight, 200}, {ui.KeyLeft, 150}, {ui.KeyLeft, 100}} {
		ticks := slices.Repeat([]sound.Cue{sound.Tick}, i+1)
		tt.KeyPress(0, hold.key)
		uitest.Cues(t, before, ticks...)
		for range 4 {
			tt.KeyRepeat(0, hold.key)
			tt.Frame()
			uitest.Cues(t, before, ticks...)
		}
		tt.KeyRelease(0, hold.key)
		tt.Frame()
		uitest.Cues(t, before, ticks...)
		if size.Peek() != hold.size || *changes != 5*(i+1) {
			t.Errorf("hold %d: size %v, changes %d, want %v and one for each step", i, size.Peek(), *changes, hold.size)
		}
	}
}

func TestSplitPaneKeyTicksAtOnce(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt := uitest.Open(t, func() {
		SplitPane(size, func() { ui.Button("Hold") }, area("Right"))
	}, 400, 200)
	tt.Press(uitest.Find(t, tt, "Hold").Center(), 0)
	if err := tt.Focus("Divider"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	uitest.Cues(t, before, sound.Tick)
}

func TestSplitPaneRemovedByAKey(t *testing.T) {
	size, shown, before := ui.NewSignal[float32](100), ui.NewSignal(true), uitest.Baseline()
	tt := uitest.Open(t, func() {
		ui.Show(shown, func() {
			SplitPane(size, area("Left"), area("Right")).OnChange(func() { shown.Set(false) })
		})
	}, 400, 200)
	if err := tt.Focus("Divider"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if _, ok := tt.Find("Left"); ok || size.Peek() != 110 {
		t.Errorf("still shown %v, size %v, want gone and 110", ok, size.Peek())
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestSplitPaneArrowInADrag(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt, _ := open(t, size, 400, 200)
	tt.Press(at(104, 100), 0)
	tt.KeyPress(0, ui.KeyRight)
	uitest.Cues(t, before, sound.Tick)
	tt.MoveTo(at(134, 100))
	tt.MoveTo(at(144, 100))
	uitest.Cues(t, before, sound.Tick)
	tt.Release(at(144, 100))
	tt.Frame()
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	tt.Press(at(size.Peek()+4, 100), 0)
	tt.MoveTo(at(size.Peek()+34, 100))
	tt.KeyPress(0, ui.KeyRight)
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	tt.Release(at(size.Peek()+4, 100))
	tt.Frame()
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
}

func TestSplitPaneDragWithAnArrowBack(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt, _ := open(t, size, 400, 200)
	tt.Press(at(104, 100), 0)
	tt.MoveTo(at(114, 100))
	tt.KeyPress(0, ui.KeyLeft)
	uitest.Cues(t, before, sound.Tick)
	tt.Release(at(104, 100))
	tt.Frame()
	if size.Peek() != 100 {
		t.Errorf("size %v, want 100", size.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
}

func TestSplitPaneKeyAndMoveInOneTurn(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   ui.Key
		up    bool
		ticks int
	}{{"another key", ui.KeyA, false, 0}, {"an arrow let go", ui.KeyLeft, true, 1}} {
		var tt *ui.Tester
		size, before := ui.NewSignal[float32](100), uitest.Baseline()
		move := func(ui.KeyEvent) bool {
			tt.MoveTo(at(134, 100))
			return false
		}
		tt = uitest.Open(t, func() {
			around := ui.Box().Style(filled)
			if tc.up {
				around.OnKeyUp(move)
			} else {
				around.OnKey(move)
			}
			around.Children(func() { SplitPane(size, area("Left"), area("Right")) })
		}, 400, 200)
		tt.Press(at(104, 100), 0)
		tt.KeyPress(0, tc.key)
		tt.KeyRelease(0, tc.key)
		if size.Peek() != 130 {
			t.Errorf("%s: size %v, want 130", tc.name, size.Peek())
		}
		ticks := slices.Repeat([]sound.Cue{sound.Tick}, tc.ticks+1)
		uitest.Cues(t, before, ticks[1:]...)
		tt.Release(at(134, 100))
		tt.Frame()
		uitest.Cues(t, before, ticks...)
	}
}

func TestSplitPaneTicksOutsideAPaint(t *testing.T) {
	painting, heard := false, 0
	t.Cleanup(sound.OnPlay(func() {
		heard++
		if painting {
			t.Error("the app hears the tick inside a paint")
		}
	}))
	tt := uitest.Open(t, func() {
		ui.Box().Style(filled).Draw(func(*ui.Painter, ui.Rect) { painting = true }).
			DrawOver(func(*ui.Painter, ui.Rect) { painting = false }).
			Children(func() { SplitPane(ui.NewSignal[float32](100), area("Left"), area("Right")) })
	}, 400, 200)
	tt.Drag(at(104, 100), at(134, 100))
	tt.Frame()
	if heard != 1 {
		t.Errorf("%d ticks, want 1", heard)
	}
}

func TestSplitPaneCanceledDrag(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt, _ := open(t, size, 400, 200)
	tt.Press(at(104, 100), 0)
	tt.MoveTo(at(154, 100))
	tt.CancelPress()
	tt.Frame()
	if size.Peek() != 150 {
		t.Errorf("size %v, want 150 kept", size.Peek())
	}
	uitest.Cues(t, before)
}

func TestSplitPaneTicksAtItsLimits(t *testing.T) {
	for _, tc := range []struct {
		name        string
		size, w     float32
		press, move ui.Point
		release     ui.Point
	}{
		{"past the least", 40, 400, at(44, 100), at(20, 100), at(20, 100)},
		{"past the most", 352, 400, at(356, 100), at(380, 100), at(380, 100)},
		{"out of the pane", 40, 400, at(44, 100), at(-50, 100), at(-50, 100)},
		{"below the pane", 40, 400, at(44, 100), at(44, 280), at(44, 280)},
		{"along the divider", 100, 400, at(104, 100), at(104, 140), at(104, 140)},
		{"no move before the release", 40, 400, at(44, 100), at(44, 100), at(30, 100)},
		{"no room", 40, 60, at(44, 50), at(50, 50), at(50, 50)},
	} {
		size, before, out := ui.NewSignal(tc.size), uitest.Baseline(), logs(t)
		tt, changes := open(t, size, tc.w, 200)
		for i := range 2 {
			tt.Press(tc.press, 0)
			tt.MoveTo(tc.move)
			uitest.Cues(t, before, slices.Repeat([]sound.Cue{sound.Tick}, i)...)
			tt.Release(tc.release)
			tt.Frame()
			uitest.Cues(t, before, slices.Repeat([]sound.Cue{sound.Tick}, i+1)...)
		}
		if size.Peek() != tc.size || *changes != 0 {
			t.Errorf("%s: size %v, %d changes, want %v and none", tc.name, size.Peek(), *changes, tc.size)
		}
		if want := strings.Repeat(resized(tc.size), 2); out.String() != want {
			t.Errorf("%s: logged %q, want %q", tc.name, out, want)
		}
	}
}

func TestSplitPaneDragOutAndBackTicks(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt, changes := open(t, size, 400, 200)
	tt.Press(at(104, 100), 0)
	tt.MoveTo(at(124, 100))
	tt.MoveTo(at(104, 100))
	tt.Release(at(104, 100))
	tt.Frame()
	if size.Peek() != 100 || *changes != 2 {
		t.Errorf("size %v, %d changes, want 100 and 2", size.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestSplitPaneSilentPresses(t *testing.T) {
	for name, press := range map[string]func(tt *ui.Tester, off, hidden *ui.Signal[bool]){
		"canceled at its limit": func(tt *ui.Tester, _, _ *ui.Signal[bool]) {
			tt.Press(at(44, 100), 0)
			tt.MoveTo(at(20, 100))
			tt.CancelPress()
		},
		"window left at its limit": func(tt *ui.Tester, _, _ *ui.Signal[bool]) {
			tt.Press(at(44, 100), 0)
			tt.MoveTo(at(20, 100))
			tt.SetFocused(false)
		},
		"drag inside a pane": func(tt *ui.Tester, _, _ *ui.Signal[bool]) {
			tt.Press(at(300, 100), 0)
			tt.MoveTo(at(44, 100))
			tt.Release(at(44, 100))
		},
		"second button": func(tt *ui.Tester, _, _ *ui.Signal[bool]) {
			tt.PressButton(at(44, 100), 2, 1)
			tt.MoveTo(at(80, 100))
			tt.ReleaseButton(at(80, 100), 2)
		},
		"turned off by the caller": func(tt *ui.Tester, off, _ *ui.Signal[bool]) {
			tt.Press(at(44, 100), 0)
			tt.Frame()
			off.Set(true)
			tt.Frame()
			tt.Release(at(44, 100))
		},
		"hidden and shown again": func(tt *ui.Tester, _, hidden *ui.Signal[bool]) {
			tt.Press(at(44, 100), 0)
			tt.Frame()
			hidden.Set(true)
			tt.Frame()
			tt.Release(at(44, 100))
			hidden.Set(false)
		},
		"finger that scrolls the page": func(tt *ui.Tester, _, _ *ui.Signal[bool]) {
			tt.FingerDown(at(44, 150))
			tt.Advance(200 * time.Millisecond)
			tt.FingerMove(at(44, 130))
			tt.FingerMove(at(44, 60))
			tt.FingerUp(at(44, 60))
			if r := uitest.Find(t, tt, "Below"); r.Y >= 200 {
				t.Errorf("the page did not scroll: next part at %v", r.Y)
			}
		},
	} {
		size, off, hidden := ui.NewSignal[float32](40), ui.NewSignal(false), ui.NewSignal(false)
		before, out := uitest.Baseline(), logs(t)
		tt := uitest.Open(t, func() {
			ui.Column().Style(filled, s.Overflow(s.Scroll)).Children(func() {
				ui.Box().Style(s.Size(400, 200), s.NoShrink(true)).Children(func() {
					SplitPane(size, area("Left"), func() { ui.Button("Right").Style(filled) }).Disabled(off).Hidden(hidden)
				})
				ui.Box().Label("Below").Style(s.Size(400, 600), s.NoShrink(true))
			})
		}, 400, 200)
		press(tt, off, hidden)
		tt.Frame()
		tt.MoveTo(at(200, 100))
		if size.Peek() != 40 || out.String() != "" {
			t.Errorf("%s: size %v, log %q", name, size.Peek(), out)
		}
		uitest.Cues(t, before)
	}
}

func TestSplitPaneDragsTurnedOffTick(t *testing.T) {
	for _, tc := range []struct {
		name        string
		size, moved float32
		to          ui.Point
	}{{"after a change", 100, 120, at(124, 100)}, {"at its limit, outside", 40, 40, at(-50, 100)}} {
		size, off, out := ui.NewSignal(tc.size), ui.NewSignal(false), logs(t)
		tt := uitest.Open(t, func() { SplitPane(size, area("Left"), area("Right")).Disabled(off) }, 400, 200)
		tt.Press(at(tc.size+4, 100), 0)
		tt.MoveTo(tc.to)
		tt.Frame()
		off.Set(true)
		tt.Frame()
		tt.Release(tc.to)
		tt.Frame()
		if want := resized(tc.moved); out.String() != want {
			t.Errorf("%s: logged %q, want %q", tc.name, out, want)
		}
	}
}

func TestSplitPaneFingerTicksAtItsLimit(t *testing.T) {
	out := logs(t)
	tt, _ := open(t, ui.NewSignal[float32](40), 400, 200)
	tt.FingerDown(at(44, 100))
	tt.Advance(200 * time.Millisecond)
	tt.FingerMove(at(30, 100))
	tt.FingerMove(at(10, 100))
	tt.FingerUp(at(10, 100))
	tt.Frame()
	if want := resized(40); out.String() != want {
		t.Errorf("logged %q, want %q", out, want)
	}
}

func TestSplitPaneTakesThePointer(t *testing.T) {
	clicks, over := 0, s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(400, 200))
	tt := uitest.Open(t, func() {
		ui.Button("Behind").OnClick(func() { clicks++ }).Style(over)
		ui.Box().Style(over).Children(func() { SplitPane(ui.NewSignal[float32](100), func() {}, func() {}) })
	}, 400, 200)
	for _, when := range []string{"before", "after"} {
		tt.ClickAt(at(300, 100))
		if clicks != 0 {
			t.Errorf("%s a drag: %d clicks behind the pane", when, clicks)
		}
		tt.Press(at(104, 100), 0)
		tt.MoveTo(at(124, 100))
		tt.Release(at(124, 100))
		tt.Frame()
	}
}

func TestSplitPanePressThatClosesASelect(t *testing.T) {
	size, before := ui.NewSignal[float32](40), uitest.Baseline()
	tt := uitest.Open(t, func() {
		SplitPane(size, area("Left"), func() {
			ui.Select(ui.NewSignal("Go"), []string{"Go", "Rust"})
		})
	}, 400, 200)
	uitest.Click(t, tt, "Go")
	if !tt.HasExactText("Rust") {
		t.Fatal("the select does not open")
	}
	tt.Press(at(44, 180), 0)
	tt.MoveTo(at(45, 180))
	tt.Release(at(45, 180))
	tt.Frame()
	if tt.HasExactText("Rust") {
		t.Error("the select stays open")
	}
	// The hover paints the pane once more.
	tt.MoveTo(at(200, 100))
	tt.MoveTo(at(44, 100))
	uitest.Cues(t, before)
}
