package code

import (
	"bytes"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// open shows view 10 DIP in, at rest.
func open(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), w, h)
	uitest.Rests(t, tt, "view")
	return tt
}

// rejects checks that building view panics with want.
func rejects(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 500, 400, 1) })
}

// moves reports whether the frame changes over d.
func moves(tt *ui.Tester, d time.Duration) bool {
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(d)
	return !bytes.Equal(a, tt.Image().Pix)
}

// shows checks that every text is shown.
func shows(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, s := range texts {
		if !tt.HasText(s) {
			t.Errorf("%q not shown in %q", s, tt.Texts())
		}
	}
}

// hides checks that no text is shown.
func hides(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, s := range texts {
		if tt.HasText(s) {
			t.Errorf("%q still shown in %q", s, tt.Texts())
		}
	}
}

// outside checks an app change: new look, no OnChange.
func outside(t *testing.T, tt *ui.Tester, changed *int, set func()) {
	t.Helper()
	was := *changed
	before := bytes.Clone(tt.Image().Pix)
	set()
	tt.Advance(2 * time.Second)
	if *changed != was {
		t.Errorf("the app's own change fired OnChange %d times", *changed-was)
	}
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("the app's own change does not show")
	}
}
