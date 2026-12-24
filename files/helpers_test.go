package files

import (
	"bytes"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// open shows view padded and at rest.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	uitest.Rests(t, tt, "arrival")
	return tt
}

// change sets a value from outside and shows a frame.
func change[T any](tt *ui.Tester, sig *ui.Signal[T], v T) {
	sig.Set(v)
	tt.Frame()
}

// listed is a signal of a list.
func listed[T any](v ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(v, nil) }

func none() *ui.Signal[string] { return ui.NewSignal("") }

func animating(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

// moves reports whether the frame changes over d.
func moves(tt *ui.Tester, d time.Duration) bool {
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(d)
	return !bytes.Equal(a, tt.Image().Pix)
}

// panics checks that view panics with the whole message.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 500, 300, 1) })
}

// middleOf is the center of a rect.
func middleOf(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func choose(t *testing.T, tt *ui.Tester, item string) {
	t.Helper()
	if err := tt.ChooseMenuItem(item); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func sampleFiles() []FileItem {
	now := time.Now()
	return []FileItem{{ID: "z", Name: "z.txt", Size: 1, Modified: now}, {ID: "a", Name: "a.go", Size: 2, Modified: now.Add(time.Hour)}}
}
