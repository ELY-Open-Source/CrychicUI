package form

import (
	"hash/fnv"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func text(v string) *ui.Signal[string] { return ui.NewSignal(v) }

func list[T any](v ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(v, nil) }

// counts returns a func that counts its calls in n.
func counts(n *int) func() { return func() { *n++ } }

func nop() {}

func open(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return uitest.Open(t, view, w, h)
}

// show opens a form and counts what its OnChange hears.
func show(t *testing.T, w, h float32, form func() ui.Element) (*ui.Tester, *int) {
	t.Helper()
	heard := new(int)
	return open(t, w, h, func() { form().OnChange(counts(heard)) }), heard
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Frame()
}

// typeInto focuses the field labeled name and types text.
func typeInto(t *testing.T, tt *ui.Tester, name, text string) {
	t.Helper()
	click(t, tt, name)
	tt.Type(text)
	tt.Frame()
}

// heard checks how often a caller's OnChange ran since.
func heard(t *testing.T, n *int, want int, what string) {
	t.Helper()
	if *n != want {
		t.Errorf("%s: OnChange ran %d times, want %d", what, *n, want)
	}
	*n = 0
}

func shown(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Find(t, tt, name)
}

func hidden(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if tt.HasText(name) {
		t.Errorf("%q shown in %q", name, tt.Texts())
	}
}

// holds checks the value of the control named name.
func holds(t *testing.T, tt *ui.Tester, name, want string) {
	t.Helper()
	for _, n := range tt.AccessAll() {
		if n.Name == name && n.Focusable {
			if n.Value != want {
				t.Errorf("%s holds %q, want %q", name, n.Value, want)
			}
			return
		}
	}
	t.Errorf("no control named %s", name)
}

// rejects checks the panic of building view.
func rejects(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 400, 600).Close() })
}

// shot hashes the last frame.
func shot(tt *ui.Tester) uint64 {
	h := fnv.New64a()
	h.Write(tt.Image().Pix)
	return h.Sum64()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	uitest.Cues(t, before, want...)
}
