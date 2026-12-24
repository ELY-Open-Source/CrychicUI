package dashboard

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// open shows view padded, once its arrival is over.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	uitest.Settles(t, tt, "arrival")
	return tt
}

// pulsing shows view, which never rests, for two seconds.
func pulsing(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	tt.Advance(2 * time.Second)
	return tt
}

// list is a caller's list; every Set wakes its readers.
func list[T any](items ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(items, nil) }

func narrow(view func()) func() {
	return func() { ui.Column().Style(width320).Children(view) }
}

// shows checks for texts that hold each of want.
func shows(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	for _, s := range want {
		if !tt.HasText(s) {
			t.Errorf("want %q in %q", s, tt.Texts())
		}
	}
}

// showsExactly checks for texts that are each of want.
func showsExactly(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	for _, s := range want {
		if !tt.HasExactText(s) {
			t.Errorf("want exactly %q in %q", s, tt.Texts())
		}
	}
}

func lacks(t *testing.T, tt *ui.Tester, gone ...string) {
	t.Helper()
	for _, s := range gone {
		if tt.HasText(s) {
			t.Errorf("still %q in %q", s, tt.Texts())
		}
	}
}

// moves checks that something moves now.
func moves(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if !tt.Animating() && !tt.FrameRequested() {
		t.Errorf("%s does not animate", what)
	}
}

func hover(tt *ui.Tester, x, y float32) {
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Advance(time.Second)
}

// panicsWith wants a panic of this package.
func panicsWith(t *testing.T, view func()) {
	t.Helper()
	panicsSaying(t, "dashboard: ", view)
}

// panicsSaying wants a panic whose message holds want.
func panicsSaying(t *testing.T, want string, view func()) {
	t.Helper()
	panicking(t, want, func() { ui.Render(view, 500, 400, 1) })
}

func panicking(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	fn()
}

// pixels copies what the window shows in r.
func pixels(t *testing.T, tt *ui.Tester, r ui.Rect) []byte {
	t.Helper()
	img := tt.Image()
	if r.W < 1 || r.H < 1 || int(r.X+r.W) > img.Bounds().Dx() || int(r.Y+r.H) > img.Bounds().Dy() {
		t.Fatalf("%v lies outside the window", r)
	}
	var out []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		from := img.PixOffset(int(r.X), y)
		out = append(out, img.Pix[from:from+4*int(r.W)]...)
	}
	return out
}

// plotAt finds the drawn element of role named name.
func plotAt(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.Rect {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("no plot %q", name)
	}
	return a.Bounds
}

func holds[T comparable](t *testing.T, what string, v *ui.Signal[T], want T) {
	t.Helper()
	if got := v.Peek(); got != want {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

func holdsList(t *testing.T, what string, v *ui.Signal[[]string], want ...string) {
	t.Helper()
	if got := v.Peek(); !slices.Equal(got, want) {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

// TestPlotsEndAsNew compares each changed plot with a fresh one.
func TestPlotsEndAsNew(t *testing.T) {
	ran := 0
	for _, c := range plotCases() {
		t.Run(c.name, func(t *testing.T) {
			ran++
			tt := pulsing(t, c.view, 440, 600)
			r := plotAt(t, tt, c.role, c.plot)
			before := pixels(t, tt, r)
			c.change()
			tt.Frame()
			moves(t, tt, c.name)
			tt.Advance(3 * time.Second)
			after := pixels(t, tt, r)
			if bytes.Equal(before, after) {
				t.Errorf("%s looks as before", c.name)
			}
			fresh := pulsing(t, c.view, 440, 600)
			fresh.Frame()
			fresh.Advance(3 * time.Second)
			if !bytes.Equal(after, pixels(t, fresh, r)) {
				t.Errorf("%s differs from one built on the same values", c.name)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}
