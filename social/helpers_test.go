package social

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func open(t *testing.T, view func(), w, h float32) *ui.Tester {
	t.Helper()
	return uitest.Open(t, view, w, h)
}

func padded(view func()) func() { return uitest.Padded(view) }

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(2 * time.Second)
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Frame()
}

// held is a signal without a comparison.
func held[T any](v T) *ui.Signal[T] { return ui.NewSignalFunc(v, nil) }

func flags() *ui.Signal[map[string]bool] { return held(map[string]bool{}) }

// swap trades the first two items.
func swap[T any](list *ui.Signal[[]T]) {
	next := slices.Clone(list.Peek())
	next[0], next[1] = next[1], next[0]
	list.Set(next)
}

func testUser() User {
	return User{ID: "ana", Name: "Ana", Handle: "@ana", Bio: "Designer"}
}

func testPost() PostData {
	return PostData{ID: "p1", Text: "Shipping", Author: testUser(), Likes: 2, Comments: 1}
}
