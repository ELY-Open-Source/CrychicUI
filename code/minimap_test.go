package code

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// goLines is n lines of plausible Go.
func goLines(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "\tv%d := compute(%d) // step\n", i, i)
	}
	return b.String()
}

func TestMinimap(t *testing.T) {
	at, changed := ui.NewSignal(0), 0
	src := goLines(200)
	tt := open(t, 300, 300, func() { Minimap("Editor map", "go", src, 20, at, MinimapOptions{}).OnChange(func() { changed++ }) })
	r := uitest.Find(t, tt, "Editor map")
	before := uitest.Baseline()
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H - 6}, 0)
	tt.Frame()
	if at.Peek() < 150 || changed != 1 {
		t.Fatalf("at %d changed %d after a press", at.Peek(), changed)
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H - 40})
	tt.Frame()
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H - 40})
	tt.Frame()
	if at.Peek() >= 180 || at.Peek() == 0 {
		t.Errorf("at %d after a drag", at.Peek())
	}
	uitest.Cues(t, before, sound.Tick)
	uitest.Rests(t, tt, "minimap")
	outside(t, tt, &changed, func() { at.Set(0) })

	keys := open(t, 300, 300, func() { Minimap("Keys", "go", src, 20, at, MinimapOptions{}) })
	keys.Key(0, ui.KeyTab)
	if !keys.Focused("Keys") {
		t.Fatal("minimap does not take the focus")
	}
	for _, step := range []struct {
		key  ui.Key
		want int
	}{{ui.KeyEnd, 180}, {ui.KeyDown, 180}, {ui.KeyUp, 179}, {ui.KeyPageUp, 159}, {ui.KeyPageDown, 179}, {ui.KeyHome, 0}, {ui.KeyRight, 1}, {ui.KeyLeft, 0}} {
		keys.Key(0, step.key)
		keys.Frame()
		if at.Peek() != step.want {
			t.Errorf("at %d after key %v, want %d", at.Peek(), step.key, step.want)
		}
	}
	rejects(t, `code: Minimap "x" needs code, a window and a start, got 0 of 10`, func() {
		Minimap("x", "go", goLines(10), 20, ui.NewSignal(0), MinimapOptions{})
	})
	rejects(t, `code: Minimap "x" needs code, a window and a start, got 200 of 200`, func() {
		Minimap("x", "go", src, 20, ui.NewSignal(200), MinimapOptions{})
	})
}

func TestMinimapDrawsTokens(t *testing.T) {
	tt := open(t, 300, 300, func() {
		Minimap("Tokens", "go", "func main() {\n\n\treturn\n}", 1, ui.NewSignal(0), MinimapOptions{Height: 160})
	})
	r := uitest.Find(t, tt, "Tokens")
	ink := func(y float32) bool {
		for x := r.X + 6; x < r.X+r.W/2; x++ {
			if p := tt.Image().RGBAAt(int(x), int(y)); p.R < 200 || p.G < 200 || p.B < 200 {
				return true
			}
		}
		return false
	}
	if !ink(r.Y+r.H*0.625) || ink(r.Y+r.H*0.375) {
		t.Error("lines do not follow the code: blank line inked or code line bare")
	}
}

func TestMinimapSlowDrag(t *testing.T) {
	at := ui.NewSignal(0)
	tt := open(t, 300, 300, func() { Minimap("Slow map", "go", goLines(10), 2, at, MinimapOptions{Height: 160}) })
	r := uitest.Find(t, tt, "Slow map")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 64; i++ {
		tt.MoveTo(ui.Point{X: x, Y: y + float32(i)})
		tt.Frame()
	}
	tt.Release(ui.Point{X: x, Y: y + 64})
	tt.Frame()
	if at.Peek() != 8 {
		t.Errorf("at %d after slow drag, want 8", at.Peek())
	}
}

func TestMinimapUnscrollable(t *testing.T) {
	at, changed := ui.NewSignal(0), 0
	tt := open(t, 300, 300, func() {
		Minimap("Whole file", "go", goLines(2), 2, at, MinimapOptions{}).OnChange(func() { changed++ })
	})
	before := uitest.Baseline()
	uitest.Click(t, tt, "Whole file")
	if at.Peek() != 0 || changed != 0 {
		t.Errorf("at %d changed %d without scroll range", at.Peek(), changed)
	}
	uitest.Cues(t, before)
}

func TestMinimapPressMotion(t *testing.T) {
	tt := open(t, 300, 300, func() { Minimap("Motion map", "go", goLines(20), 2, ui.NewSignal(9), MinimapOptions{}) })
	r := uitest.Find(t, tt, "Motion map")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Frame()
	if !tt.Animating() {
		t.Error("press has no motion")
	}
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	uitest.Rests(t, tt, "motion map")
}
