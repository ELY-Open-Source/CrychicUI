package fx

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTrail(t *testing.T) {
	tt := still(t, Trail)
	rest := shot(tt)
	bg := ui.LightTheme().Background
	for x := float32(40); x <= 200; x += 20 {
		tt.MoveTo(at2(x, 80))
		tt.Advance(16 * time.Millisecond)
	}
	if !lit(tt, 200, 80, bg) || !lit(tt, 160, 80, bg) || lit(tt, 260, 80, bg) {
		t.Error("no trail behind the pointer")
	}
	if weight(tt, ui.Rect{X: 195, Y: 75, W: 10, H: 10}, bg) <= weight(tt, ui.Rect{X: 75, Y: 75, W: 10, H: 10}, bg) {
		t.Error("older dots did not fade")
	}
	tt.Advance(time.Second)
	if busy(tt) || shot(tt) != rest {
		t.Error("trail stayed after the pointer stopped")
	}
	tt.SetReduceMotion(true)
	tt.MoveTo(at2(120, 60))
	tt.Frame()
	if busy(tt) || shot(tt) != rest {
		t.Error("trail drawn under reduced motion")
	}
}

func TestTrailStopsWhenMotionTurnsOff(t *testing.T) {
	tt := still(t, Trail)
	rest := shot(tt)
	tt.MoveTo(at2(100, 80))
	tt.Advance(16 * time.Millisecond)
	if shot(tt) == rest {
		t.Fatal("no dot to stop")
	}
	tt.SetReduceMotion(true)
	tt.Frame()
	if busy(tt) || shot(tt) != rest {
		t.Error("dots kept fading under reduced motion")
	}
}

func burstsPlain(content func()) ui.Element  { return ClickBurst(ClickBurstOptions{}, content) }
func ripplesPlain(content func()) ui.Element { return WaterRipple(WaterRippleOptions{}, content) }

func TestTapsStopWhenMotionTurnsOff(t *testing.T) {
	for name, view := range map[string]func(content func()) ui.Element{"ClickBurst": burstsPlain, "WaterRipple": ripplesPlain} {
		tt := still(t, view)
		rest := shot(tt)
		tt.ClickAt(at2(80, 60))
		tt.Advance(100 * time.Millisecond)
		if shot(tt) == rest {
			t.Fatalf("%s drew nothing to stop", name)
		}
		tt.SetReduceMotion(true)
		tt.Frame()
		if busy(tt) || shot(tt) != rest {
			t.Errorf("%s kept drawing under reduced motion", name)
		}
	}
}

// tapped clicks view at (80, 60) and samples it mid-life.
func tapped(t *testing.T, view func(content func()) ui.Element, cue sound.Cue, mid time.Duration) {
	t.Helper()
	before := uitest.Baseline()
	tt := still(t, view)
	rest := shot(tt)
	tt.ClickAt(at2(80, 60))
	tt.Frame()
	uitest.Cues(t, before, cue)
	tt.Advance(mid)
	if n := ink(tt, ui.Rect{X: 30, Y: 10, W: 100, H: 100}); n == 0 || ink(tt, ui.Rect{X: 200, W: 100, H: 160}) != 0 {
		t.Errorf("%d pixels near the click, or some far off", n)
	}
	tt.Advance(time.Second)
	if busy(tt) || shot(tt) != rest {
		t.Error("drawing stayed after its life")
	}
	tt.SetReduceMotion(true)
	before = uitest.Baseline()
	tt.ClickAt(at2(80, 60))
	tt.Frame()
	uitest.Cues(t, before, cue)
	if busy(tt) || shot(tt) != rest {
		t.Error("drawn under reduced motion")
	}
}

func TestClickBurst(t *testing.T) { tapped(t, burstsPlain, sound.Pop, 200*time.Millisecond) }

func TestWaterRipple(t *testing.T) { tapped(t, ripplesPlain, sound.Drop, 300*time.Millisecond) }

func TestTapsTellTheCaller(t *testing.T) {
	burst, ripple, inner := 0, 0, 0
	tt := uitest.Open(t, func() {
		ClickBurst(ClickBurstOptions{OnClick: func() { burst++ }}, func() {
			ui.Button("Inside").OnClick(func() { inner++ })
		})
		WaterRipple(WaterRippleOptions{OnClick: func() { ripple++ }}, empty)
	}, 300, 320)
	tt.ClickAt(at2(200, 120))
	tt.ClickAt(at2(200, 240))
	uitest.Click(t, tt, "Inside")
	if burst != 1 || ripple != 1 || inner != 1 {
		t.Errorf("burst %d, ripple %d, button %d, want one each", burst, ripple, inner)
	}
}

func TestTapsLetAFingerScroll(t *testing.T) {
	for name, view := range map[string]func(content func()) ui.Element{"ClickBurst": burstsPlain, "WaterRipple": ripplesPlain} {
		tt := uitest.Open(t, func() {
			ui.Column().Style(s.Height(300), s.Overflow(s.Scroll)).Children(func() {
				view(empty).Style(s.Size(200, 260), s.NoShrink(true))
				ui.Box().Style(s.Height(900), s.NoShrink(true)).Label("below")
			})
		}, 400, 300)
		top := uitest.Find(t, tt, "below").Y
		tt.FingerDown(at2(100, 200))
		for y := float32(190); y >= 100; y -= 10 {
			tt.Advance(16 * time.Millisecond)
			tt.FingerMove(at2(100, y))
		}
		if up := top - uitest.Find(t, tt, "below").Y; up < 80 {
			t.Errorf("%s: a finger moved 100 up scrolled %v", name, up)
		}
		tt.FingerCancel()
	}
}

func TestTapsDrawAtTheFinger(t *testing.T) {
	for name, view := range map[string]func(content func()) ui.Element{"ClickBurst": burstsPlain, "WaterRipple": ripplesPlain} {
		tt := still(t, view)
		tt.FingerDown(at2(220, 90))
		tt.FingerUp(at2(220, 90))
		tt.Advance(200 * time.Millisecond)
		if near, far := ink(tt, ui.Rect{X: 170, Y: 40, W: 100, H: 100}), ink(tt, ui.Rect{W: 120, H: 160}); near == 0 || far != 0 {
			t.Errorf("%s: %d pixels at the finger, %d far off", name, near, far)
		}
	}
}

func TestFrostedBlursWhatIsBehind(t *testing.T) {
	stripes := func(p *ui.Painter, r ui.Rect) {
		for x := float32(0); x < r.W; x += 8 {
			p.Fill(ui.Rect{X: r.X + x, Y: r.Y, W: 4, H: r.H}, ui.LightTheme().Danger, 0)
		}
	}
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Size(300, 160), s.Padding(40)).Draw(stripes).Children(func() {
			Frosted(func() { ui.Box().Style(s.Size(120, 40)).Label("pane") })
		})
	}, 300, 160)
	tt.Advance(time.Second)
	if busy(tt) {
		t.Error("still moving after it arrived")
	}
	r := uitest.Find(t, tt, "pane")
	y := int(r.Y + 20)
	in := abs(int(pixel(tt, int(r.X)+41, y).G) - int(pixel(tt, int(r.X)+45, y).G))
	out := abs(int(pixel(tt, 1, 5).G) - int(pixel(tt, 5, 5).G))
	if in*4 > out {
		t.Errorf("stripe contrast %d under the pane, %d outside", in, out)
	}
	uitest.Panics(t, "fx: Frosted needs content", func() { render(func() { Frosted(nil) }) })
}
