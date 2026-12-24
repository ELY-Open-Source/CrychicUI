package motion

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func nan() float64 { return math.NaN() }

func at(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

// inMotion reports an animation, a loop or a painted frame.
func inMotion(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

// loops checks that frames keep coming.
func loops(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.Advance(3 * time.Second)
	if !inMotion(tt) {
		t.Errorf("%s: loop stopped", what)
	}
}

// panics checks the whole text view panics with when built.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 200, 200) })
}

// padded builds content inside room to move.
func padded(content func()) func() {
	return func() { ui.Column().Style(s.Padding(40)).Children(content) }
}

// spaced builds view under a theme with the given spacing.
func spaced(spacing *ui.Signal[float32], view func()) func() {
	return func() {
		c := ui.Current()
		ui.Watch(spacing.Get, func(v, _ float32) {
			th := *ui.LightTheme()
			th.Spacing = v
			c.SetTheme(&th)
		})
		padded(view)()
	}
}

// never is a run counter that stays.
func never() uint64 { return 0 }

// dot is a labeled accent square.
func dot() { ui.Box().Style(s.Size(40, 40), s.Background(s.Palette.Accent)).Label("dot") }

// tinted reports whether the frame pixel is exactly k.
func tinted(tt *ui.Tester, x, y int, k s.Color) bool {
	p := tt.Image().RGBAAt(x, y)
	return p.R == k.R && p.G == k.G && p.B == k.B
}

// tally counts the pixels in r that ok accepts.
func tally(tt *ui.Tester, r ui.Rect, ok func(red, green, blue uint8) bool) int {
	img, n := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); ok(p.R, p.G, p.B) {
				n++
			}
		}
	}
	return n
}

// pixels counts the pixels in r that are exactly k.
func pixels(tt *ui.Tester, r ui.Rect, k s.Color) int {
	return tally(tt, r, func(red, green, blue uint8) bool { return red == k.R && green == k.G && blue == k.B })
}

// inked counts pixels in r that differ from the background.
func inked(tt *ui.Tester, r ui.Rect) int {
	bg := ui.LightTheme().Background
	return tally(tt, r, func(red, green, blue uint8) bool { return red != bg.R || green != bg.G || blue != bg.B })
}

// darks counts pixels in r darker than mid gray.
func darks(tt *ui.Tester, r ui.Rect) int {
	return tally(tt, r, func(red, green, blue uint8) bool { return int(red)+int(green)+int(blue) < 3*96 })
}

// inkRows counts inked pixels per row of r.
func inkRows(tt *ui.Tester, r ui.Rect) []int {
	var rows []int
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		rows = append(rows, inked(tt, ui.Rect{X: r.X, Y: float32(y), W: r.W, H: 1}))
	}
	return rows
}

// looks compares tt's frame with a plain Text of text.
func looks(tt *ui.Tester, text string, features ...string) bool {
	b := tt.Image().Bounds()
	r := ui.Rect{W: float32(b.Dx()), H: float32(b.Dy())}
	ref := ui.NewTester(func() {
		e := ui.Text(text)
		for _, f := range features {
			e.Style(s.FontFeatures(f))
		}
	}, r.W, r.H)
	defer ref.Close()
	return slices.Equal(inkRows(tt, r), inkRows(ref, r))
}

const unknownIcon = `icon: Must no icon "no-such-icon"`
