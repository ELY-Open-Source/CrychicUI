package fx

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSpotlight(t *testing.T) {
	tt := uitest.Open(t, func() { Spotlight(empty).Style(s.Height(200)) }, 400, 200)
	bg := ui.LightTheme().Background
	if lit(tt, 80, 60, bg) {
		t.Fatal("lit before the pointer came")
	}
	tt.MoveTo(at2(80, 60))
	tt.Advance(time.Second)
	if !lit(tt, 80, 60, bg) || lit(tt, 390, 190, bg) {
		t.Errorf("near %v, far %v", lit(tt, 80, 60, bg), lit(tt, 390, 190, bg))
	}
	tt.MoveTo(at2(300, 150))
	tt.Advance(time.Second)
	if !lit(tt, 300, 150, bg) || lit(tt, 40, 20, bg) {
		t.Error("light did not follow the pointer")
	}
	tt.MoveTo(at2(500, 500))
	tt.Advance(2 * time.Second)
	if busy(tt) || lit(tt, 300, 150, bg) {
		t.Error("light stayed after the pointer left")
	}
}

func TestSpotlightStartsWhereThePointerEnters(t *testing.T) {
	tt := uitest.Open(t, func() { Spotlight(empty).Style(s.Height(200)) }, 400, 200)
	bg := ui.LightTheme().Background
	for _, x := range []float32{330, 40} {
		tt.MoveTo(at2(x, 100))
		tt.Advance(100 * time.Millisecond)
		if !lit(tt, int(x), 100, bg) || lit(tt, 185, 100, bg) {
			t.Errorf("entered at %v: light there %v, midway %v", x, lit(tt, int(x), 100, bg), lit(tt, 185, 100, bg))
		}
		tt.MoveTo(at2(500, 500))
		tt.Advance(2 * time.Second)
	}
}

func TestPointerIsFollowedWhilePressingABareScene(t *testing.T) {
	bg := ui.LightTheme().Background
	for name, view := range map[string]func(func()) ui.Element{"Spotlight": Spotlight, "Trail": Trail} {
		tt := still(t, view)
		tt.Press(at2(60, 80), 0)
		tt.MoveTo(at2(200, 80))
		tt.Advance(300 * time.Millisecond)
		if !lit(tt, 200, 80, bg) {
			t.Errorf("%s did not follow a pressed pointer", name)
		}
		tt.Release(at2(200, 80))
	}
}

func TestTapsLeaveTheMovesToAScene(t *testing.T) {
	bg := ui.LightTheme().Background
	for name, view := range map[string]func(func()) ui.Element{"ClickBurst": burstsPlain, "WaterRipple": ripplesPlain} {
		tt := still(t, func(func()) ui.Element { return Spotlight(func() { view(empty) }) })
		tt.MoveTo(at2(200, 80))
		tt.Advance(time.Second)
		if !lit(tt, 200, 80, bg) {
			t.Errorf("no spotlight over a %s", name)
		}
	}
}

func TestMagicCard(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			MagicCard(func() { ui.Box().Style(s.Size(240, 120)).Label("face") })
		})
	}, 400, 260)
	th := ui.LightTheme()
	r := uitest.Find(t, tt, "face")
	x, y := int(r.X)-int(th.Space(4))-1, int(r.Y+60)
	if edge := pixel(tt, x, y); !near(edge, th.Border) {
		t.Fatalf("edge %v at rest, want %v", edge, th.Border)
	}
	tt.MoveTo(at2(r.X+20, r.Y+20))
	tt.Advance(time.Second)
	if !lit(tt, int(r.X+20), int(r.Y+20), th.Background) || lit(tt, int(r.X+230), int(r.Y+110), th.Background) {
		t.Error("glow not at the pointer")
	}
	if edge, want := pixel(tt, x, y), th.Border.Mix(th.Accent, 0.6); !near(edge, want) {
		t.Errorf("border %v, want the accent mix %v", edge, want)
	}
	uitest.Panics(t, "fx: MagicCard needs content", func() { render(func() { MagicCard(nil) }) })
}

// bursts runs view, whose run the test bumps from outside.
func bursts(t *testing.T, view func(run func() uint64, content func()) ui.Element) (*ui.Tester, *ui.Signal[uint64]) {
	run := ui.NewSignal(uint64(5))
	return uitest.Open(t, func() { view(run.Get, empty).Style(s.Height(200)) }, 300, 200), run
}

func TestConfetti(t *testing.T) {
	before := uitest.Baseline()
	tt, run := bursts(t, Confetti)
	rest := shot(tt)
	if busy(tt) {
		t.Error("bursts on first build")
	}
	run.Set(6)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if n := ink(tt, ui.Rect{W: 300, H: 200}); n < 200 {
		t.Errorf("%d pixels of pieces mid-burst", n)
	}
	uitest.Cues(t, before, sound.Pop)
	tt.Advance(2 * time.Second)
	if busy(tt) || shot(tt) != rest {
		t.Error("pieces stayed after the burst")
	}
	uitest.Panics(t, "fx: Confetti requires non-nil run", func() { render(func() { Confetti(nil, empty) }) })
}

func TestFireworks(t *testing.T) {
	before := uitest.Baseline()
	tt, run := bursts(t, Fireworks)
	rest := shot(tt)
	run.Set(6)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	rising := ink(tt, ui.Rect{X: 60, W: 30, H: 200})
	tt.Advance(600 * time.Millisecond)
	open := ink(tt, ui.Rect{W: 300, H: 120})
	if rising == 0 || open == 0 {
		t.Errorf("rising shell %d px, open sparks %d px", rising, open)
	}
	uitest.Cues(t, before, sound.Pop)
	tt.Advance(2 * time.Second)
	if busy(tt) || shot(tt) != rest {
		t.Error("sparks stayed after the show")
	}
	uitest.Panics(t, "fx: Fireworks requires non-nil run", func() { render(func() { Fireworks(nil, empty) }) })
}

func TestBurstsRestartAndRespectReducedMotion(t *testing.T) {
	for name, view := range map[string]func(func() uint64, func()) ui.Element{"Confetti": Confetti, "Fireworks": Fireworks} {
		before := uitest.Baseline()
		tt, run := bursts(t, view)
		rest := shot(tt)
		run.Set(6)
		tt.Frame()
		tt.Advance(1200 * time.Millisecond)
		run.Set(7)
		tt.Frame()
		tt.Advance(time.Second)
		if !busy(tt) || shot(tt) == rest {
			t.Errorf("%s: a second run did not start over", name)
		}
		tt.SetReduceMotion(true)
		tt.Frame()
		if busy(tt) || shot(tt) != rest {
			t.Errorf("%s kept drawing under reduced motion", name)
		}
		run.Set(8)
		tt.Frame()
		if busy(tt) || shot(tt) != rest {
			t.Errorf("%s burst under reduced motion", name)
		}
		uitest.Cues(t, before, sound.Pop, sound.Pop, sound.Pop)
	}
}
