package fx

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestGradientText(t *testing.T) {
	tt := uitest.Open(t, func() { GradientText("Gradient headline") }, 400, 80)
	all, bg := ui.Rect{W: 400, H: 80}, ui.LightTheme().Background
	start := weight(tt, all, bg)
	tt.Advance(time.Second)
	if end := weight(tt, all, bg); start*4 > end || busy(tt) {
		t.Errorf("weight %d as it arrives, %d at rest, still moving %v", start, end, busy(tt))
	}
	r := uitest.Find(t, tt, "Gradient headline")
	left, right := tone(tt, ui.Rect{X: r.X, Y: r.Y, W: r.W / 5, H: r.H}), tone(tt, ui.Rect{X: r.X + r.W*0.8, Y: r.Y, W: r.W / 5, H: r.H})
	if !(left[2] > left[1] && right[1] > right[2]) {
		t.Errorf("left %v should lean blue, right %v green", left, right)
	}
}

func TestGradientTextFadesInUnderReducedMotion(t *testing.T) {
	tt := ui.NewTesterWith(func() { GradientText("Gradient headline") }, 400, 80, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	all, bg := ui.Rect{W: 400, H: 80}, ui.LightTheme().Background
	start := weight(tt, all, bg)
	tt.Advance(time.Second)
	if end := weight(tt, all, bg); start*4 > end || busy(tt) {
		t.Errorf("weight %d as it opens, %d at rest, still moving %v", start, end, busy(tt))
	}
	if at := slices.Concat(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites()); len(at) > 0 {
		t.Errorf("reports %q", at)
	}
}

// tone is the mean color of r's dark pixels.
func tone(tt *ui.Tester, r ui.Rect) [3]float32 {
	var sum [3]float32
	n := pixels(tt, r, func(c s.Color) bool {
		if int(c.R)+int(c.G)+int(c.B) >= 500 {
			return false
		}
		sum[0], sum[1], sum[2] = sum[0]+float32(c.R), sum[1]+float32(c.G), sum[2]+float32(c.B)
		return true
	})
	d := float32(max(n, 1))
	return [3]float32{sum[0] / d, sum[1] / d, sum[2] / d}
}

func TestFlowingTextShifts(t *testing.T) {
	tt := uitest.Open(t, func() { FlowingText("Flowing headline") }, 400, 80)
	r := uitest.Find(t, tt, "Flowing headline")
	left := ui.Rect{X: r.X, Y: r.Y, W: r.W / 5, H: r.H}
	a := tone(tt, left)
	tt.Advance(time.Second)
	if b := tone(tt, left); a == b {
		t.Errorf("left colors held at %v", a)
	}
}

func TestFlickerDims(t *testing.T) {
	tt := uitest.Open(t, func() { Flicker("OPEN LATE") }, 300, 60)
	r := uitest.Find(t, tt, "OPEN LATE")
	bg := ui.LightTheme().Background
	full := weight(tt, r, bg)
	tt.Advance(440 * time.Millisecond)
	if dim := weight(tt, r, bg); dim*2 >= full {
		t.Errorf("lit %d, dipped %d", full, dim)
	}
	tt.Advance(560 * time.Millisecond)
	if weight(tt, r, bg) != full {
		t.Error("did not relight")
	}
	holds(t, tt, "Flicker")
}

func TestCaretBlinks(t *testing.T) {
	th := ui.LightTheme()
	tt := uitest.Open(t, func() { ui.Column().Style(s.Padding(10)).Children(func() { Caret() }) }, 60, 60)
	if !near(pixel(tt, 11, 20), th.Accent) {
		t.Fatalf("caret %v not shown", pixel(tt, 11, 20))
	}
	tt.Advance(800 * time.Millisecond)
	if !near(pixel(tt, 11, 20), th.Background) {
		t.Error("caret did not blink off")
	}
	holds(t, tt, "Caret")
	if !near(pixel(tt, 11, 20), th.Accent) {
		t.Error("caret hidden under reduced motion")
	}
}

// texts are the four text fills, over one signal.
var texts = map[string]func(text *ui.Signal[string]) ui.Element{
	"Flicker": Flicker[*ui.Signal[string]], "FlowingText": FlowingText[*ui.Signal[string]],
	"GradientText": GradientText[*ui.Signal[string]], "ShinyText": ShinyText[*ui.Signal[string]],
}

func TestTextFillsFollowTheirText(t *testing.T) {
	for name, view := range texts {
		text := ui.NewSignal("Short")
		tt := uitest.Open(t, func() { ui.Row().Children(func() { view(text) }) }, 500, 60)
		tt.SetReduceMotion(true)
		tt.Advance(time.Second)
		short, a := uitest.Find(t, tt, "Short"), shot(tt)
		text.Set("A longer headline")
		tt.Frame()
		if long := uitest.Find(t, tt, "A longer headline"); long.W <= short.W || shot(tt) == a {
			t.Errorf("%s: %v wide, then %v", name, short.W, long.W)
		}
		if ink(tt, ui.Rect{X: short.W + 10, W: 60, H: 60}) == 0 {
			t.Errorf("%s: the longer text is not painted", name)
		}
		text.Set("")
		tt.Frame()
		if n := ink(tt, ui.Rect{W: 500, H: 60}); n != 0 {
			t.Errorf("%s: %d pixels left of an emptied text", name, n)
		}
	}
}

func TestTextFillsRepaintAtTheSameWidth(t *testing.T) {
	for name, view := range texts {
		text := ui.NewSignal("OPEN")
		tt := uitest.Open(t, func() { ui.Row().Children(func() { view(text) }) }, 300, 60)
		tt.SetReduceMotion(true)
		tt.Advance(time.Second)
		was, a := uitest.Find(t, tt, "OPEN"), shot(tt)
		text.Set("NEPO")
		tt.Frame()
		if now := uitest.Find(t, tt, "NEPO"); now != was {
			t.Fatalf("%s: %v then %v, the test needs one size", name, was, now)
		}
		if shot(tt) == a {
			t.Errorf("%s still shows the old text", name)
		}
	}
}

func TestTextFillsTakeEveryTextValue(t *testing.T) {
	type name string
	tt := uitest.Open(t, func() {
		Flicker(name("Named"))
		Flicker(func() string { return "Func" })
		Flicker(ui.NewMemo(func() string { return "Memo" }))
	}, 300, 200)
	for _, want := range []string{"Named", "Func", "Memo"} {
		uitest.Find(t, tt, want)
	}
}

func TestTextFillsNeedText(t *testing.T) {
	const want = "fx: text effects need text"
	for name, view := range texts {
		t.Log(name)
		uitest.Panics(t, want, func() { render(func() { view(nil) }) })
		uitest.Panics(t, want, func() { render(func() { view(ui.NewSignal("")) }) })
	}
	uitest.Panics(t, want, func() { render(func() { ShinyText("") }) })
	uitest.Panics(t, want, func() { render(func() { Flicker("") }) })
}

func TestTextFollowsTheFontSize(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		ui.Row().Children(func() { Flicker("OPEN LATE") })
	}, 600, 120)
	small := uitest.Find(t, tt, "OPEN LATE")
	th := *ui.LightTheme()
	th.FontSize = th.Rem(2)
	c.SetTheme(&th)
	tt.Frame()
	if big := uitest.Find(t, tt, "OPEN LATE"); big.W < 1.8*small.W || big.H < 1.8*small.H {
		t.Errorf("%v at twice the font size of %v", big, small)
	}
}
