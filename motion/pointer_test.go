package motion

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// face is a card face with a colored patch.
func face(name string, k s.Color) func() {
	return func() {
		ui.Box().Style(s.Size(60, 40), s.Background(k))
		ui.Text(name)
	}
}

func TestFlipCard(t *testing.T) {
	flipped, changes := ui.NewSignal(false), 0
	tt := uitest.Open(t, padded(func() {
		FlipCard("Card", flipped, face("Front", s.Palette.Accent), face("Back", s.Palette.Danger)).OnChange(func() { changes++ })
	}), 300, 200)
	// Texts lists both faces; only the pixels tell which shows.
	shows := func(front, back bool) bool {
		th, all := ui.LightTheme(), ui.Rect{W: 300, H: 200}
		return (pixels(tt, all, th.Accent) > 0) == front && (pixels(tt, all, th.Danger) > 0) == back
	}
	if !shows(true, false) {
		t.Error("does not start on its front")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Card")
	if !flipped.Peek() || changes != 1 {
		t.Fatalf("flipped %v, changes %d", flipped.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Swipe)
	w0 := uitest.Find(t, tt, "Front").W
	tt.Advance(50 * time.Millisecond)
	if uitest.Find(t, tt, "Front").W == w0 {
		t.Error("card did not turn")
	}
	tt.Advance(2 * time.Second)
	if inMotion(tt) || !shows(false, true) {
		t.Errorf("after the turn: moving %v, back alone shows %v", inMotion(tt), shows(false, true))
	}
	flipped.Set(false)
	tt.Frame()
	uitest.Settles(t, tt, "turned by the app")
	if !shows(true, false) || changes != 1 {
		t.Errorf("turned by the app: front alone shows %v, changes %d", shows(true, false), changes)
	}
	panics(t, "motion: FlipCard needs a label, a flipped pointer and two faces", func() { FlipCard("x", nil, dot, dot) })
}

func TestFlipCardHoldsItsTallerFace(t *testing.T) {
	tall := ui.NewSignal(false)
	tt := uitest.Open(t, padded(func() {
		FlipCard("Tall", tall, func() { ui.Text("One") }, func() {
			ui.Text("A")
			ui.Text("B")
			ui.Text("C")
		})
	}), 300, 300)
	card, line := uitest.Find(t, tt, "Tall"), uitest.Find(t, tt, "One").H
	if card.H < 3*line {
		t.Errorf("card %v tall cannot hold a three-line back", card.H)
	}
	tt.ClickAt(at(card.X+5, card.Y+card.H-3))
	if !tall.Peek() {
		t.Fatal("a click near the bottom did not flip")
	}
	tt.Advance(2 * time.Second)
	if last := uitest.Find(t, tt, "C"); last.Y+last.H > card.Y+card.H {
		t.Errorf("back face spills: card %v, last line %v", card, last)
	}
}

func TestTiltCard(t *testing.T) {
	tt := uitest.Open(t, padded(func() {
		TiltCard(func() { ui.Box().Style(s.Size(120, 80)).Label("face") })
	}), 300, 220)
	flat := uitest.Find(t, tt, "face")
	tt.MoveTo(at(flat.X+5, flat.Y+5))
	tt.Advance(time.Second)
	if uitest.Find(t, tt, "face") == flat {
		t.Error("card did not tilt toward the pointer")
	}
	tt.MoveTo(at(2, 2))
	uitest.Settles(t, tt, "spring flat")
	if r := uitest.Find(t, tt, "face"); math.Abs(float64(r.W-flat.W)) > 0.5 || math.Abs(float64(r.H-flat.H)) > 0.5 {
		t.Errorf("rests at %v, flat was %v", r, flat)
	}
	panics(t, "motion: TiltCard needs content", func() { TiltCard(nil) })
}

func TestHoverZoom(t *testing.T) {
	tt := uitest.Open(t, padded(func() {
		HoverZoom(func() {
			ui.Box().Style(s.Size(100, 60), centered).Children(func() { ui.Box().Style(s.Size(50, 30)).Label("pic") })
		})
	}), 300, 200)
	tt.MoveTo(uitest.Find(t, tt, "pic").Center())
	uitest.Settles(t, tt, "zoom in")
	if w := uitest.Find(t, tt, "pic").W; w < 52.9 {
		t.Errorf("hovered width %v, want 53", w)
	}
	tt.MoveTo(at(2, 2))
	uitest.Settles(t, tt, "zoom out")
	if w := uitest.Find(t, tt, "pic").W; w != 50 {
		t.Errorf("rest width %v", w)
	}
	panics(t, "motion: HoverZoom needs content", func() { HoverZoom(nil) })
}

func TestParallax(t *testing.T) {
	layer := func(id string) {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), centered).Children(func() { ui.Box().Style(s.Size(20, 20)).Label(id) })
	}
	layers := ui.NewSignalFunc([]ParallaxLayer{{"far", 0}, {"near", 1}}, nil)
	tt := uitest.Open(t, func() { Parallax(layers, layer, ParallaxOptions{}) }, 300, 200)
	x0 := uitest.Find(t, tt, "near").X
	tt.MoveTo(at(5, 80))
	tt.Advance(time.Second)
	left := uitest.Find(t, tt, "near").X
	tt.MoveTo(at(295, 80))
	tt.Advance(time.Second)
	right := uitest.Find(t, tt, "near").X
	if left <= x0 || right >= x0 || uitest.Find(t, tt, "far").X != x0 {
		t.Errorf("near %v, left %v, right %v, far %v", x0, left, right, uitest.Find(t, tt, "far").X)
	}
	const want = "motion: Parallax needs finite numbers"
	bad := []ParallaxLayer{{"a", float32(nan())}}
	uitest.Panics(t, want, func() {
		layers.Set(bad)
		tt.Frame()
	})
	panics(t, want, func() { Parallax(bad, layer, ParallaxOptions{}) })
	panics(t, "motion: Parallax needs depths and a layer", func() { Parallax([]ParallaxLayer{}, layer, ParallaxOptions{}) })
	panics(t, "motion: Parallax duplicate key a (keys must be unique)", func() {
		Parallax([]ParallaxLayer{{"a", 0}, {"a", 1}}, layer, ParallaxOptions{})
	})
}

func TestMarquee(t *testing.T) {
	tt := uitest.Open(t, func() { Marquee(MarqueeOptions{}, func() { ui.Text("News") }).Style(s.Width(200)) }, 300, 80)
	shown := func() float32 { return uitest.Find(t, tt, "News").X }
	tt.Advance(50 * time.Millisecond)
	w0 := shown()
	tt.Advance(200 * time.Millisecond)
	if w1 := shown(); w1 >= w0 {
		t.Fatalf("did not scroll: %v to %v", w0, w1)
	}
	if n := inked(tt, ui.Rect{X: 201, W: 99, H: 80}); n != 0 {
		t.Errorf("%d pixels drawn past the marquee's edge", n)
	}
	tt.MoveTo(at(100, 10))
	paused := shown()
	tt.Advance(500 * time.Millisecond)
	if w := shown(); w != paused || inMotion(tt) {
		t.Errorf("hover did not pause: %v to %v, moving %v", paused, w, inMotion(tt))
	}
	tt.MoveTo(at(290, 70))
	tt.Advance(100 * time.Millisecond)
	if shown() == paused {
		t.Error("did not resume after hover")
	}
	panics(t, "motion: Marquee needs content", func() { Marquee(MarqueeOptions{}, nil) })
	panics(t, "motion: Marquee needs a positive Speed", func() { Marquee(MarqueeOptions{Speed: -1}, dot) })
}

func TestMarqueeFillsAWideView(t *testing.T) {
	tt := uitest.Open(t, func() { Marquee(MarqueeOptions{}, func() { ui.Text("Hi") }).Style(s.Width(300)) }, 300, 40)
	for range 12 {
		tt.Advance(170 * time.Millisecond)
		if n := inked(tt, ui.Rect{X: 220, W: 80, H: 30}); n == 0 {
			t.Fatal("short content left the right of a wide marquee empty")
		}
	}
}

func TestMarqueeRestsAtFractionalSizes(t *testing.T) {
	for _, less := range []bool{false, true} {
		tt := uitest.Open(t, func() {
			Marquee(MarqueeOptions{}, func() { ui.Box().Style(s.Size(24.4, 24.4), s.Background(s.Palette.Accent)) }).Style(s.Width(112.8))
		}, 200, 60)
		tt.SetPreferences(ui.Preferences{ReduceMotion: less})
		tt.MoveTo(at(10, 10))
		tt.Advance(time.Second)
		if inMotion(tt) {
			t.Errorf("fractional sizes, paused, reduce motion %v: keeps moving", less)
		}
	}
}

func TestMarqueeStillUnderReduceMotion(t *testing.T) {
	tt := uitest.Open(t, func() { Marquee(MarqueeOptions{}, dot) }, 200, 60)
	stillUnderReduceMotion(t, tt, "marquee")
}

func TestVerticalMarquee(t *testing.T) {
	tt := uitest.Open(t, func() { VerticalMarquee(VerticalMarqueeOptions{Height: 60}, func() { ui.Text("Line") }) }, 300, 120)
	tt.Advance(50 * time.Millisecond)
	y0 := uitest.Find(t, tt, "Line").Y
	tt.Advance(500 * time.Millisecond)
	if y1 := uitest.Find(t, tt, "Line").Y; y1 >= y0 {
		t.Errorf("did not scroll up: %v to %v", y0, y1)
	}
	loops(t, tt, "vertical marquee")
	panics(t, "motion: VerticalMarquee needs content", func() { VerticalMarquee(VerticalMarqueeOptions{}, nil) })
	panics(t, "motion: VerticalMarquee needs finite numbers", func() {
		VerticalMarquee(VerticalMarqueeOptions{Height: float32(nan())}, dot)
	})
}

func TestMagnet(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Magnet(dot) }), 300, 300)
	r := uitest.Find(t, tt, "dot")
	tt.MoveTo(at(r.X-20, r.Y-20))
	tt.Advance(time.Second)
	if p := uitest.Find(t, tt, "dot"); p.X >= r.X || p.Y >= r.Y {
		t.Errorf("not pulled toward the pointer: %v from %v", p, r)
	}
	tt.MoveTo(at(290, 290))
	uitest.Settles(t, tt, "spring back")
	if p := uitest.Find(t, tt, "dot"); abs(p.X-r.X) > 0.5 || abs(p.Y-r.Y) > 0.5 {
		t.Errorf("rests at %v, want %v", p, r)
	}
	panics(t, "motion: Magnet needs content", func() { Magnet(nil) })
}

func TestFollower(t *testing.T) {
	tt := uitest.Open(t, func() { Follower(FollowerOptions{}) }, 300, 200)
	accent := ui.LightTheme().Accent
	tt.Advance(time.Second)
	if x, y := middle(tt, accent); x < 140 || x > 160 || y < 70 || y > 90 {
		t.Errorf("idle dot at %v,%v, want the center", x, y)
	}
	tt.MoveTo(at(50, 40))
	uitest.Settles(t, tt, "follow")
	if x, y := middle(tt, accent); x < 45 || x > 55 || y < 35 || y > 45 {
		t.Errorf("dot at %v,%v, want 50,40", x, y)
	}
	panics(t, "motion: Follower needs a positive Height", func() { Follower(FollowerOptions{Height: -1}) })
}
