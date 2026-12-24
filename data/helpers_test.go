package data

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// count is a counter and the func that bumps it.
func count() (*int, func()) {
	n := new(int)
	return n, func() { *n++ }
}

// rejects checks that building view panics with want.
func rejects(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 400, 600).Close() })
}

// later checks that view panics with want after change.
func later(t *testing.T, want string, view, change func()) {
	t.Helper()
	tt := ui.NewTester(view, 400, 600)
	uitest.Panics(t, want, func() {
		change()
		tt.Frame()
	})
}

func moving(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

func near(a, b uint8) bool { return a+8 >= b && b+8 >= a }

// ink counts pixels near k in r.
func ink(tt *ui.Tester, r ui.Rect, k s.Color) int {
	img, n := tt.Image(), 0
	c := ui.LightTheme().Resolve(k)
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); near(p.R, c.R) && near(p.G, c.G) && near(p.B, c.B) {
				n++
			}
		}
	}
	return n
}

// tinted reports whether r holds ink near color k.
func tinted(tt *ui.Tester, r ui.Rect, k s.Color) bool { return ink(tt, r, k) > 0 }

// band counts pixels near k beside r, 600 wide.
func band(tt *ui.Tester, r ui.Rect, k s.Color) int {
	return ink(tt, ui.Rect{X: 0, Y: r.Y - 4, W: 600, H: r.H + 8}, k)
}

func middle(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// person is a row of test data.
type person struct{ id, name, age string }

func personID(p person) string { return p.id }

func (p person) cell(col int) { ui.Text([]string{p.name, p.age}[col]) }

var (
	people  = []person{{"1", "Ada", "36"}, {"2", "Grace", "45"}, {"3", "Linus", "28"}}
	nameAge = []Column{{Title: "Name"}, {Title: "Age"}}
)
