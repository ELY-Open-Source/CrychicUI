package layout

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSplitStackDrags(t *testing.T) {
	size, changes, before := ui.NewSignal[float32](80), 0, uitest.Baseline()
	tt := uitest.Open(t, func() { SplitStack(size, area("Top"), area("Bottom")).OnChange(func() { changes++ }) }, 300, 300)
	tt.Press(at(150, 84), 0)
	tt.MoveTo(at(150, 120))
	tt.MoveTo(at(150, 144))
	uitest.Cues(t, before)
	tt.Release(at(150, 144))
	tt.Frame()
	if size.Peek() != 140 || changes != 2 {
		t.Errorf("size %v, changes %d, want 140 and one for each move", size.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Tick)
	if a, b := uitest.Find(t, tt, "Top"), uitest.Find(t, tt, "Bottom"); a.H != 140 || b.Y != 148 {
		t.Errorf("panes %v, %v, want 140 high and at 148", a, b)
	}
	tt.Drag(at(150, 144), at(150, 600))
	if want := float32(300 - 8 - 40); size.Peek() != want {
		t.Errorf("size %v, want clamp to %v", size.Peek(), want)
	}
	tt.Drag(at(150, 256), at(150, -50))
	if size.Peek() != 40 {
		t.Errorf("size %v, want clamp to 40", size.Peek())
	}
}

func TestSplitStackKeys(t *testing.T) {
	size, before := ui.NewSignal[float32](50), uitest.Baseline()
	tt := uitest.Open(t, func() { SplitStack(size, area("Top"), area("Bottom")) }, 300, 300)
	if err := tt.Focus("Divider"); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		key  ui.Key
		size float32
	}{{ui.KeyDown, 60}, {ui.KeyUp, 50}, {ui.KeyLeft, 50}} {
		tt.Key(0, step.key)
		tt.Frame()
		if size.Peek() != step.size {
			t.Errorf("key %v: size %v, want %v", step.key, size.Peek(), step.size)
		}
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
}

func TestSplitStackLine(t *testing.T) {
	size, th := ui.NewSignal[float32](100), ui.LightTheme()
	tt := uitest.Open(t, func() { SplitStack(size, area("Top"), area("Bottom")) }, 300, 300)
	border := th.Resolve(th.Border)
	for y := 100; y < 108; y++ {
		if got := near(tt.Image(), 150, y, border); got != (y == 104) {
			t.Errorf("row %d: line %v", y, got)
		}
	}
	size.Set(0)
	tt.Frame()
	if _, ok := tt.Find("Top"); ok {
		t.Error("closed: first pane still shown")
	}
	if b := uitest.Find(t, tt, "Bottom"); b.Y != 0 || b.H != 300 {
		t.Errorf("closed: second pane %v, want all 300", b)
	}
}

func TestSplitStackKeepsItsPlaceByKey(t *testing.T) {
	order, made := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal), map[string]int{}
	size := map[string]*ui.Signal[float32]{"a": ui.NewSignal[float32](60), "b": ui.NewSignal[float32](60)}
	tt := uitest.Open(t, func() {
		ui.Column().Style(filled).Children(func() {
			ui.For(order, same[string], func(k string) {
				made[k]++
				ui.Box().Style(s.Height(150), s.Width(s.Fill)).Children(func() { SplitStack(size[k], area(k), none) })
			})
		})
	}, 300, 300)
	order.Set([]string{"b", "a"})
	tt.Frame()
	tt.Advance(time2s)
	if made["a"] != 1 || made["b"] != 1 {
		t.Errorf("made again with the order: %v", made)
	}
	tt.Drag(at(150, 64), at(150, 84))
	if size["b"].Peek() != 80 || size["a"].Peek() != 60 {
		t.Errorf("sizes a %v, b %v, want 60 and 80", size["a"].Peek(), size["b"].Peek())
	}
}

func TestSidebarLayoutIconFollows(t *testing.T) {
	open := ui.NewSignal(true)
	tt := uitest.Open(t, func() { SidebarLayout(open, text("Side"), text("Main")) }, 600, 300)
	icon := func() string {
		tt.Advance(time2s)
		b := uitest.Find(t, tt, "Toggle sidebar")
		return crop(tt.Image(), ui.Rect{X: b.X + b.W/2 - 8, Y: b.Y + b.H/2 - 8, W: 16, H: 16})
	}
	shown := icon()
	open.Set(false)
	tt.Frame()
	if icon() == shown {
		t.Error("the icon stayed as the sidebar closed")
	}
	open.Set(true)
	tt.Frame()
	if icon() != shown {
		t.Error("the icon did not come back")
	}
}

func TestSidebarLayoutToggles(t *testing.T) {
	open, changes := ui.NewSignal(true), 0
	tt := uitest.Open(t, func() { SidebarLayout(open, text("Side"), text("Main")).OnChange(func() { changes++ }) }, 600, 300)
	uitest.Rests(t, tt, "SidebarLayout")
	start, before := uitest.Find(t, tt, "Main").X, uitest.Baseline()
	uitest.Click(t, tt, "Toggle sidebar")
	if open.Peek() || changes != 1 {
		t.Errorf("open %v, changes %d", open.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Toggle)
	tt.Advance(80 * time.Millisecond)
	mid := uitest.Find(t, tt, "Main").X
	uitest.Settles(t, tt, "SidebarLayout width")
	if after := uitest.Find(t, tt, "Main").X; !(start > mid && mid > after) {
		t.Errorf("main did not slide: %v, %v, %v", start, mid, after)
	}
	open.Set(true)
	tt.Frame()
	uitest.Settles(t, tt, "SidebarLayout opened from outside")
	if x := uitest.Find(t, tt, "Main").X; x != start || changes != 1 {
		t.Errorf("opened from outside: main at %v, changes %d", x, changes)
	}
}
