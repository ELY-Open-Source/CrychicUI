package mail

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// tabTo presses Tab until name holds the focus.
func tabTo(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	for range 30 {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused(name) {
			return
		}
	}
	t.Fatalf("Tab never reaches %q", name)
}

// press sends one key and lets its effects show.
func press(tt *ui.Tester, mods ui.Modifiers, key ui.Key) {
	tt.Key(mods, key)
	tt.Advance(time.Second)
}

// clean fails on MyGo's diagnostics.
func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if n := len(tt.Untracked()) + len(tt.OwnedWrites()) + len(tt.StaticEffects()) + len(tt.StoreWrites()); n != 0 {
		t.Errorf("diagnostics: %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites())
	}
}

func TestMailRowArchivesByKeys(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyDelete, ui.KeyBackspace} {
		archived, changes := ui.NewSignal(false), 0
		m := Mail{ID: "a", Sender: "Ana", Subject: "Plan", Body: "Body", Time: "09:00"}
		tt := uitest.Open(t, uitest.Padded(func() {
			MailRow(func() Mail { return m }, archived).OnChange(func() { changes++ })
		}), 400, 200)
		tt.Advance(2 * time.Second)
		tabTo(t, tt, "Plan")
		before := uitest.Baseline()
		press(tt, 0, key)
		uitest.Cues(t, before, sound.Swipe)
		press(tt, 0, key)
		if !archived.Peek() || changes != 1 {
			t.Errorf("key %v: archived %v, %d changes", key, archived.Peek(), changes)
		}
		clean(t, tt)
	}
}

func TestMailListsHoldListItems(t *testing.T) {
	mails := ui.NewSignalFunc([]Mail{{ID: "a", Sender: "Ana", Subject: "Plan", Body: "Body", Time: "09:00"}}, nil)
	chosen := ui.NewSignal("a")
	for name, view := range map[string]func(){
		"Inbox":       func() { Inbox(mails, chosen, InboxOptions{}) },
		"ReadingPane": func() { ReadingPane(mails, chosen) },
	} {
		tt := uitest.Open(t, uitest.Padded(view), 600, 400)
		tt.Advance(2 * time.Second)
		items := 0
		for _, a := range tt.AccessAll() {
			switch a.Role {
			case ui.RoleRow:
				t.Errorf("%s: a row outside a table", name)
			case ui.RoleListItem:
				items++
			}
		}
		if items != 1 {
			t.Errorf("%s: %d list items", name, items)
		}
		clean(t, tt)
	}
}
