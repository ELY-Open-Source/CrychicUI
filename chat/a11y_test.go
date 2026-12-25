package chat

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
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

func TestMessageMenuByKeys(t *testing.T) {
	action, changes := ui.NewSignal(MessageNone), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		MessageMenu("Message", action, MessageMenuOptions{}, func() { ui.Text("Lunch?") }).OnChange(func() { changes++ })
		ui.Button("After")
	}), 400, 200)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Message")
	tt.Advance(time.Second)
	gone := func(when string) {
		t.Helper()
		if _, ok := tt.Find("Reply"); ok {
			t.Errorf("the menu shows %s", when)
		}
	}
	gone("on focus alone")
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyDown, ui.KeySpace} {
		press(tt, 0, key)
		if !tt.Focused("Reply") {
			t.Fatalf("key %v does not enter the menu", key)
		}
		// The tool's tip must not take this Escape.
		tt.Advance(2 * time.Second)
		press(tt, 0, ui.KeyEscape)
		gone("after one Escape")
		if !tt.Focused("Message") {
			t.Fatal("Escape does not return to the message")
		}
	}
	press(tt, 0, ui.KeyEnter)
	press(tt, 0, ui.KeyRight)
	press(tt, 0, ui.KeyRight)
	press(tt, 0, ui.KeyLeft)
	if !tt.Focused("Copy") {
		t.Error("Right and Left do not move among the tools")
	}
	press(tt, 0, ui.KeyUp)
	press(tt, 0, ui.KeyDown)
	press(tt, 0, ui.KeyEnter)
	if action.Peek() != MessageCopy || changes != 1 || !tt.Focused("Message") {
		t.Errorf("action %v, %d changes, on the message %v", action.Peek(), changes, tt.Focused("Message"))
	}
	gone("after a choice")
	press(tt, 0, ui.KeyEnter)
	press(tt, 0, ui.KeyTab)
	gone("after the focus left")
	// Tabbed into from hover, the tools outlast the pointer.
	press(tt, ui.Shift, ui.KeyTab)
	tabTo(t, tt, "Message")
	tt.MoveTo(uitest.Find(t, tt, "Lunch?").Center())
	tt.Advance(time.Second)
	press(tt, 0, ui.KeyTab)
	tt.MoveTo(ui.Point{X: 390, Y: 190})
	tt.Advance(time.Second)
	if !tt.Focused("Reply") {
		t.Fatal("the focused tool goes with the pointer")
	}
	press(tt, 0, ui.KeyEscape)
	gone("after Escape on a tabbed tool")
	// Back on the message, a key enters again.
	press(tt, 0, ui.KeyEnter)
	tabTo(t, tt, "After")
	clean(t, tt)
}

func TestMessageMenuAfterClick(t *testing.T) {
	action := ui.NewSignal(MessageNone)
	tt := uitest.Open(t, uitest.Padded(func() {
		MessageMenu("One", action, MessageMenuOptions{}, func() { ui.Text("Lunch?") })
		ui.Box().Style(s.Height(80))
		MessageMenu("Two", action, MessageMenuOptions{}, func() { ui.Text("Noon?") })
	}), 400, 400)
	tt.Advance(2 * time.Second)
	bars := func() (n int) {
		for _, a := range tt.AccessAll() {
			if a.Name == "Reply" {
				n++
			}
		}
		return n
	}
	at := func(text string) ui.Point { return uitest.Find(t, tt, text).Center() }
	lunch := at("Lunch?")
	tt.ClickAt(lunch)
	tt.MoveTo(ui.Point{X: 390, Y: 390})
	tt.Advance(time.Second)
	if n := bars(); n != 0 {
		t.Errorf("%d Reply tools after a click and the pointer left", n)
	}
	tt.MoveTo(at("Noon?"))
	tt.Advance(time.Second)
	if n := bars(); n != 1 {
		t.Errorf("%d Reply tools while another message is hovered", n)
	}
	clean(t, tt)
}

func TestHoldToRecordBySpace(t *testing.T) {
	recording, changes, cancels := ui.NewSignal(false), 0, 0
	tt := uitest.Open(t, uitest.Padded(func() {
		HoldToRecord("Voice note", recording, func() { cancels++ }, HoldToRecordOptions{}).OnChange(func() { changes++ })
		ui.Button("After")
	}), 400, 200)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Voice note")
	before := uitest.Baseline()
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(time.Second)
	if !recording.Peek() {
		t.Fatal("holding Space does not record")
	}
	tt.KeyRelease(0, ui.KeySpace)
	tt.Advance(time.Second)
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	if recording.Peek() || changes != 2 || cancels != 0 {
		t.Errorf("recording %v, %d changes, %d cancels", recording.Peek(), changes, cancels)
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(time.Second)
	press(tt, 0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeySpace)
	tt.Advance(time.Second)
	if recording.Peek() || changes != 4 || cancels != 1 {
		t.Errorf("after Escape: recording %v, %d changes, %d cancels", recording.Peek(), changes, cancels)
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(time.Second)
	press(tt, 0, ui.KeyTab)
	if recording.Peek() {
		t.Error("still recording after the focus left")
	}
	clean(t, tt)
}

func TestMessageMenuEscapeUnderPointer(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() {
		MessageMenu("Message", ui.NewSignal(MessageNone), MessageMenuOptions{}, func() { ui.Text("Lunch?") })
	}), 400, 200)
	tt.Advance(2 * time.Second)
	over := uitest.Find(t, tt, "Lunch?").Center()
	tt.MoveTo(over)
	tabTo(t, tt, "Message")
	press(tt, 0, ui.KeyEnter)
	tt.Advance(2 * time.Second)
	press(tt, 0, ui.KeyEscape)
	if _, ok := tt.Find("Reply"); ok || !tt.Focused("Message") {
		t.Errorf("after Escape: menu shown %v, on the message %v", ok, tt.Focused("Message"))
	}
	// Hovering anew shows the tools again.
	tt.MoveTo(ui.Point{X: 390, Y: 190})
	tt.MoveTo(over)
	tt.Advance(time.Second)
	if _, ok := tt.Find("Reply"); !ok {
		t.Error("hover shows no menu after Escape")
	}
	clean(t, tt)
}

func TestMessageMenuHeldKeys(t *testing.T) {
	action, changes := ui.NewSignal(MessageNone), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		MessageMenu("Message", action, MessageMenuOptions{}, func() { ui.Text("Lunch?") }).OnChange(func() { changes++ })
	}), 400, 200)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Message")
	hold := func(key ui.Key) {
		tt.KeyPress(0, key)
		tt.Advance(time.Second)
		for range 3 {
			tt.KeyRepeat(0, key)
			tt.Advance(time.Second)
		}
		tt.KeyRelease(0, key)
		tt.Advance(time.Second)
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		hold(key)
		if action.Peek() != MessageNone || changes != 0 || !tt.Focused("Reply") {
			t.Fatalf("held %v: action %v, %d changes, on Reply %v", key, action.Peek(), changes, tt.Focused("Reply"))
		}
		press(tt, 0, ui.KeyEscape)
	}
	press(tt, 0, ui.KeyEnter)
	press(tt, 0, ui.KeyRight)
	hold(ui.KeyEnter)
	if _, ok := tt.Find("Reply"); ok || action.Peek() != MessageCopy || changes != 1 || !tt.Focused("Message") {
		t.Errorf("held on Copy: menu %v, action %v, %d changes, on the message %v", ok, action.Peek(), changes, tt.Focused("Message"))
	}
	clean(t, tt)
}
