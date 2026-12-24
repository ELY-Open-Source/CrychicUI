package choice

import (
	"image"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// texts makes a signal of several choices.
func texts(items ...string) *ui.Signal[[]string] { return ui.NewSignalFunc(items, nil) }

// count returns a counter and what adds to it.
func count() (*int, func()) {
	n := new(int)
	return n, func() { *n++ }
}

// rejects checks that building view panics with want.
func rejects(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 100, 100, 1) })
}

// later checks that change makes view panic with want.
func later(t *testing.T, want string, view, change func()) {
	t.Helper()
	tt := ui.NewTester(view, 400, 300)
	defer tt.Close()
	uitest.Panics(t, want, func() {
		change()
		tt.Frame()
	})
}

// differ counts the pixels two pictures do not share.
func differ(a, b *image.RGBA) int {
	n := 0
	for i := 0; i < len(a.Pix); i += 4 {
		if [4]byte(a.Pix[i:i+4]) != [4]byte(b.Pix[i:i+4]) {
			n++
		}
	}
	return n
}
