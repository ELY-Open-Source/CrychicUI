package chart

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func none() *ui.Signal[int] { return ui.NewSignal(-1) }

func followed[T any](v T) *ui.Signal[T] { return ui.NewSignalFunc(v, nil) }

// panics checks the whole panic text of a first render.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 500, 400, 1) })
}

// themed sets *to from the theme inside a view.
func themed[T any](to *T, read func(t *ui.Theme) T) {
	c := ui.Current()
	*to = ui.Untrack(func() T { return read(c.Theme()) })
}

func near(a, b uint8) bool { return a-b < 24 || b-a < 24 }

// inkedIn counts pixels near k inside r.
func inkedIn(tt *ui.Tester, r ui.Rect, k s.Color) int {
	img := tt.Image()
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); near(p.R, k.R) && near(p.G, k.G) && near(p.B, k.B) {
				n++
			}
		}
	}
	return n
}

// chartCase is a chart, a tip and the tip's choice.
type chartCase struct {
	name string
	view func(at *ui.Signal[int]) ui.Element
	tip  string
	want int
}

// runAll runs each case and fails when none ran.
func runAll[C any](t *testing.T, cases []C, name func(k C) string, fn func(t *testing.T, k C)) {
	t.Helper()
	ran := 0
	for _, k := range cases {
		t.Run(name(k), func(t *testing.T) {
			ran++
			fn(t, k)
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

func (k chartCase) title() string { return k.name }
