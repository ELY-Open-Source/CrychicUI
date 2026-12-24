package button

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// TestMenus holds the buttons that open a menu.
func TestMenus(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name, trigger string
		build         func(targets []Item, selected *ui.Signal[string]) ui.Element
	}{
		{"ShareButton", "Share", func(l []Item, id *ui.Signal[string]) ui.Element { return ShareButton("Share", l, id) }},
		{"MoreButton", "More", func(l []Item, id *ui.Signal[string]) ui.Element { return MoreButton("More", l, id) }},
		{"SplitButton", "Publish menu", func(l []Item, id *ui.Signal[string]) ui.Element { return SplitButton("Publish", l, id, nothing) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			selected, changed := ui.NewSignal(""), 0
			tt := show(t, func() { heard(&changed, tc.build(items("Email", "Copy"), selected)) })
			choose := func(item string) {
				t.Helper()
				cues := uitest.Baseline()
				uitest.Click(t, tt, tc.trigger)
				if got := tt.Menu(); len(got) != 2 || got[0] != "Email" || got[1] != "Copy" {
					t.Fatalf("menu %q", got)
				}
				uitest.Cues(t, cues, sound.Open)
				if err := tt.ChooseMenuItem(item); err != nil {
					t.Fatal(err)
				}
				uitest.Cues(t, cues, sound.Open)
			}
			choose("Copy")
			if selected.Peek() != "id-Copy" || changed != 1 {
				t.Errorf("selected %q, changed %d", selected.Peek(), changed)
			}
			choose("Copy")
			if changed != 1 {
				t.Error("the chosen item was reported again")
			}
			selected.Set("id-Email")
			tt.Frame()
			if changed != 1 {
				t.Error("an outside change was reported as an edit")
			}
			choose("Copy")
			if selected.Peek() != "id-Copy" || changed != 2 {
				t.Errorf("selected %q, changed %d after an outside change", selected.Peek(), changed)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestSplitButtonMainAction(t *testing.T) {
	selected, changed, clicks := ui.NewSignal(""), 0, 0
	tt := show(t, func() { heard(&changed, SplitButton("Publish", items("Draft"), selected, counts(&clicks))) })
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Publish")
	if clicks != 1 || changed != 0 || selected.Peek() != "" || len(tt.Menu()) != 0 {
		t.Errorf("clicks %d, changed %d, selected %q, menu %q", clicks, changed, selected.Peek(), tt.Menu())
	}
	uitest.Cues(t, cues, sound.Tap)
}

func TestDropdownButton(t *testing.T) {
	open, selected, changed := ui.NewSignal(false), ui.NewSignal(""), 0
	tt := uitest.Open(t, func() { heard(&changed, DropdownButton("Assign", items("Email", "Call"), open, selected)) }, 400, 300)
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Assign")
	uitest.Settles(t, tt, "DropdownButton open")
	if !open.Peek() || changed != 1 || !tt.HasText("Email") || !access(t, tt, "Assign").Expanded {
		t.Error("dropdown did not open")
	}
	uitest.Click(t, tt, "Email")
	if open.Peek() || selected.Peek() != "id-Email" || changed != 2 {
		t.Errorf("open %v, selected %q, changed %d", open.Peek(), selected.Peek(), changed)
	}
	uitest.Cues(t, cues, sound.Open, sound.Tap)
	uitest.Rests(t, tt, "DropdownButton closed")
	if tt.HasText("Email") {
		t.Error("the panel stays after a choice")
	}
}

func TestDropdownButtonDismissal(t *testing.T) {
	for name, dismiss := range map[string]func(tt *ui.Tester){
		"outside": func(tt *ui.Tester) { tt.ClickAt(at(390, 290)) },
		"escape":  func(tt *ui.Tester) { tt.Key(0, ui.KeyEscape) },
		"trigger": func(tt *ui.Tester) { tt.ClickAt(at(20, 10)) },
	} {
		open, changed := ui.NewSignal(false), 0
		tt := uitest.Open(t, func() { heard(&changed, DropdownButton("Assign", items("Email"), open, ui.NewSignal(""))) }, 400, 300)
		cues := uitest.Baseline()
		uitest.Click(t, tt, "Assign")
		uitest.Rests(t, tt, name)
		dismiss(tt)
		uitest.Rests(t, tt, name)
		if open.Peek() || changed != 2 || tt.HasText("Email") {
			t.Errorf("%s: open %v, changed %d", name, open.Peek(), changed)
		}
		uitest.Cues(t, cues, sound.Open, sound.Close)
	}
}

// TestDropdownButtonPanelWidth fits the panel to a narrow button.
func TestDropdownButtonPanelWidth(t *testing.T) {
	label := ui.NewSignal("Assign")
	tt := uitest.Open(t, func() { DropdownButton(label, items("A"), ui.NewSignal(true), ui.NewSignal("")) }, 500, 300)
	for _, text := range []string{"Assign", "Assign this to somebody"} {
		label.Set(text)
		rest(tt)
		// The panel's border and padding lie around its row.
		if got, want := box(t, tt, "A").W+10, box(t, tt, text).W; got-want > 0.5 || want-got > 0.5 {
			t.Errorf("%q: panel %v wide, button %v", text, got, want)
		}
	}
}

func TestDropdownButtonFollowsTheApp(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() { heard(&changed, DropdownButton("Assign", items("Email"), open, ui.NewSignal(""))) }, 400, 300)
	cues := uitest.Baseline()
	for _, on := range []bool{true, false, true} {
		open.Set(on)
		rest(tt)
		if tt.HasText("Email") != on {
			t.Errorf("open %v: shows %q", on, tt.Texts())
		}
	}
	if changed != 0 {
		t.Errorf("the app's own changes were reported %d times", changed)
	}
	uitest.Cues(t, cues)
}

func dial() []SpeedDialAction {
	return []SpeedDialAction{{ID: "edit", Label: "Edit", Icon: "pencil"}, {ID: "share", Label: "Share", Icon: "share-2"}}
}

func TestSpeedDial(t *testing.T) {
	open, selected, changed := ui.NewSignal(false), ui.NewSignal(""), 0
	tt := uitest.Open(t, func() { heard(&changed, SpeedDial(open, dial(), selected, SpeedDialOptions{})) }, 300, 300)
	uitest.Rests(t, tt, "arrival")
	cues := uitest.Baseline()
	uitest.Click(t, tt, "Actions")
	uitest.Settles(t, tt, "SpeedDial open")
	if !open.Peek() || changed != 1 || !has(tt, "Edit") {
		t.Error("dial did not open")
	}
	uitest.Click(t, tt, "Edit")
	if open.Peek() || selected.Peek() != "edit" || changed != 2 {
		t.Errorf("open %v, selected %q, changed %d", open.Peek(), selected.Peek(), changed)
	}
	uitest.Settles(t, tt, "SpeedDial close")
	if has(tt, "Edit") {
		t.Error("the actions stay after a choice")
	}
	uitest.Click(t, tt, "Actions")
	uitest.Click(t, tt, "Actions")
	if open.Peek() || changed != 4 {
		t.Errorf("open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, cues, sound.Open, sound.Tap, sound.Open, sound.Close)
	open.Set(true)
	rest(tt)
	if !has(tt, "Share") || changed != 4 {
		t.Error("an outside change is not shown, or was reported")
	}
}

// TestSpeedDialStaggers finds the second action behind the first.
func TestSpeedDialStaggers(t *testing.T) {
	open := ui.NewSignal(false)
	tt := uitest.Open(t, func() { SpeedDial(open, dial(), ui.NewSignal(""), SpeedDialOptions{}) }, 300, 300)
	uitest.Rests(t, tt, "arrival")
	open.Set(true)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	first, second := box(t, tt, "Edit").Y, box(t, tt, "Share").Y
	rest(tt)
	a, b := first-box(t, tt, "Edit").Y, second-box(t, tt, "Share").Y
	if a <= 0 || b <= a {
		t.Errorf("the first has %v to go, the second %v", a, b)
	}
}

func TestSpeedDialKeepsFocus(t *testing.T) {
	open := ui.NewSignal(false)
	tt := uitest.Open(t, func() { SpeedDial(open, dial(), ui.NewSignal(""), SpeedDialOptions{}) }, 300, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open.Peek() || !tt.Focused("Actions") {
		t.Errorf("open %v, focused %v", open.Peek(), tt.Focused("Actions"))
	}
	tt.Key(0, ui.KeyEnter)
	if open.Peek() {
		t.Error("second Enter did not close the dial")
	}
}
