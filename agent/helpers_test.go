package agent

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// open shows view padded, once it rests.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	uitest.Rests(t, tt, "arrival")
	return tt
}

// first shows view padded, one frame in.
func first(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	tt.Frame()
	return tt
}

// items is a caller's list; every Set wakes its readers.
func items[T any](all ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(all, nil) }

// counted adds one to n for each change e reports.
func counted(e ui.Element, n *int) { e.OnChange(func() { *n++ }) }

func shows(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, x := range texts {
		if !tt.HasExactText(x) {
			t.Errorf("missing %q: %q", x, tt.Texts())
		}
	}
}

func lacks(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, x := range texts {
		if tt.HasExactText(x) {
			t.Errorf("still shows %q: %q", x, tt.Texts())
		}
	}
}

// click clicks name and lets a frame pass.
func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Frame()
}

// panics checks the whole message as view is first built.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 500, 400, 1) })
}

// moves reports whether the frame changes over d.
func moves(tt *ui.Tester, d time.Duration) bool {
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(d)
	return !bytes.Equal(a, tt.Image().Pix)
}

// swapUnderPress presses name, reorders, then releases on it.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	tt.PressButton(uitest.Find(t, tt, name).Center(), 0, 1)
	tt.Frame()
	reorder()
	tt.Frame()
	tt.ReleaseButton(uitest.Find(t, tt, name).Center(), 0)
	tt.Frame()
}

func near(a, b uint8) bool { return max(a, b)-min(a, b) < 24 }

// inked counts pixels near ink.
func inked(tt *ui.Tester, ink s.Color) int {
	img, n := tt.Image(), 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if p := img.RGBAAt(x, y); like(p, ink) {
				n++
			}
		}
	}
	return n
}

func like(p color.RGBA, ink s.Color) bool {
	return near(p.R, ink.R) && near(p.G, ink.G) && near(p.B, ink.B)
}
