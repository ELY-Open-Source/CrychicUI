package motion

import (
	"fmt"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCardStackLeavesAUserWhoTabbedAway(t *testing.T) {
	top, note := ui.NewSignal(0), ui.NewSignal("")
	tt := uitest.Open(t, padded(func() {
		ui.Column().Style(s.Width(260)).Children(func() {
			CardStack(identity(3), same[int], top, func(i int) { ui.Text(fmt.Sprint("Card ", i)) }, CardStackOptions{})
			ui.TextInput(note).Label("Note")
		})
	}), 400, 400)
	press(tt, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyTab)
	if got := focused(tt); got != "Note" {
		t.Fatalf("focus on %q", got)
	}
	tt.Advance(2 * time.Second)
	tt.Type("hi")
	if got := focused(tt); got != "Note" || top.Peek() != 1 || note.Peek() != "hi" {
		t.Errorf("focus on %q, top %d, note %q", got, top.Peek(), note.Peek())
	}
}

func TestCardStackIsAList(t *testing.T) {
	tt := uitest.Open(t, padded(func() { CardStack(cards, same[string], ui.NewSignal(0), card, CardStackOptions{}) }), 400, 300)
	lists, items := 0, 0
	for _, a := range tt.AccessAll() {
		switch a.Role {
		case ui.RoleList:
			lists++
		case ui.RoleListItem:
			items++
		}
	}
	if lists != 1 || items != len(cards) {
		t.Errorf("%d lists, %d items", lists, items)
	}
}

func TestSwipeActionsShowTheFocusedAction(t *testing.T) {
	for name, way := range map[string]ui.Direction{"ltr": ui.LeftToRight, "rtl": ui.RightToLeft} {
		t.Run(name, func(t *testing.T) {
			chosen := ui.NewSignal("")
			tt := uitest.Open(t, padded(func() {
				SwipeActions(pair, chosen, row)
				ui.Button("After")
			}), 400, 200)
			tt.SetDirection(way)
			tt.Frame()
			shut := uitest.Find(t, tt, "row")
			// clear reports that a click reaches the action.
			clear := func(action string) bool {
				r, m := uitest.Find(t, tt, "row"), uitest.Find(t, tt, action).Center()
				return m.X < r.X || m.X > r.X+r.W
			}
			for _, action := range []string{"Archive", "Delete"} {
				press(tt, ui.KeyTab)
				if got := focused(tt); got != action || !clear(action) {
					t.Fatalf("focus on %q, %q in view %v", got, action, clear(action))
				}
			}
			press(tt, ui.KeyEnter)
			if chosen.Peek() != "d" || !clear("Delete") {
				t.Errorf("chose %q, still in view %v", chosen.Peek(), clear("Delete"))
			}
			press(tt, ui.KeyTab)
			if r := uitest.Find(t, tt, "row"); focused(tt) != "After" || r.X != shut.X {
				t.Errorf("focus on %q, row at %v, shut at %v", focused(tt), r.X, shut.X)
			}
		})
	}
}
