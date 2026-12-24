package shop

import (
	"image"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// open shows view inset and lets its arrival settle.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	uitest.Rests(t, tt, "arrival")
	return tt
}

// clicked clicks name and checks the cues it plays.
func clicked(t *testing.T, tt *ui.Tester, name string, want ...sound.Cue) {
	t.Helper()
	before := uitest.Baseline()
	uitest.Click(t, tt, name)
	uitest.Cues(t, before, want...)
	tt.Frame()
}

// shows checks that each text shows, whole.
func shows(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	for _, s := range want {
		if !tt.HasExactText(s) {
			t.Errorf("no %q in %q", s, tt.Texts())
		}
	}
}

// hides checks that no text holds any of gone.
func hides(t *testing.T, tt *ui.Tester, gone ...string) {
	t.Helper()
	for _, s := range gone {
		if tt.HasText(s) {
			t.Errorf("%q in %q", s, tt.Texts())
		}
	}
}

func holds[T comparable](t *testing.T, what string, v *ui.Signal[T], want T) {
	t.Helper()
	if got := v.Peek(); got != want {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

func chose(t *testing.T, what string, v *ui.Signal[[]string], want ...string) {
	t.Helper()
	if got := v.Peek(); !slices.Equal(got, want) {
		t.Errorf("%s: %q, want %q", what, got, want)
	}
}

// refuses checks that view panics with want.
func refuses(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 600, 600) })
}

func middleOf(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func sig[T comparable](v T) *ui.Signal[T] { return ui.NewSignal(v) }

func lists[T any](v ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(v, nil) }

// turn reverses a list.
func turn[T any](v *ui.Signal[[]T]) {
	list := slices.Clone(v.Peek())
	slices.Reverse(list)
	v.Set(list)
}

func bitmap() *ui.Bitmap { return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2))) }

func testProduct() Product {
	return Product{ID: "lamp", Name: "Desk lamp", Price: 80, OldPrice: 100, Stock: 4, Image: bitmap()}
}

func named(name string, price float64) Product {
	p := testProduct()
	p.ID, p.Name, p.Price, p.OldPrice = name, name, price, 0
	return p
}

func testReviews() []Review {
	return []Review{{ID: "1", Rating: 5, Author: "Ana", Text: "Great", Helpful: 2}, {ID: "2", Rating: 3, Author: "Kai", Text: "Fine"}}
}
