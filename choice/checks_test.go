package choice

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCheck(t *testing.T) {
	on := ui.NewSignal(false)
	changes, changed := count()
	tt := uitest.Open(t, func() { Check("Sync", on).OnChange(changed) }, 200, 80)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Sync")
	if !on.Peek() || *changes != 1 {
		t.Fatalf("on %v changes %d", on.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle)
	uitest.Settles(t, tt, "Check mark")
	rejects(t, `choice: Check "x" needs a label and state`, func() { Check("x", nil) })
}

func TestCheckCard(t *testing.T) {
	on := ui.NewSignal(false)
	changes, changed := count()
	tt := uitest.Open(t, func() { CheckCard("Backups", "Nightly copies.", on).OnChange(changed) }, 320, 120)
	uitest.Find(t, tt, "Nightly copies.")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Backups")
	if !on.Peek() || *changes != 1 {
		t.Fatalf("card on %v changes %d", on.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle)
	uitest.Settles(t, tt, "CheckCard border")
	rejects(t, `choice: CheckCard "x" needs a title and state`, func() { CheckCard("x", "", nil) })
}

func TestCheckGroup(t *testing.T) {
	sel := texts("Mail")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		CheckGroup([]string{"Mail", "Calendar", "Messages"}, sel, CheckGroupOptions{AllLabel: "Everything"}).OnChange(changed)
	}, 300, 200)
	mixed := func() bool {
		a, ok := tt.AccessByRole(ui.RoleCheckBox, "Everything")
		return ok && a.Mixed
	}
	if !mixed() {
		t.Error("parent of one check in three is not mixed")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Everything")
	if len(sel.Peek()) != 3 || *changes != 1 || mixed() {
		t.Fatalf("selection %v changes %d", sel.Peek(), *changes)
	}
	uitest.Click(t, tt, "Calendar")
	if slices.Contains(sel.Peek(), "Calendar") || *changes != 2 {
		t.Fatalf("selection %v changes %d", sel.Peek(), *changes)
	}
	uitest.Click(t, tt, "Everything")
	if len(sel.Peek()) != 3 {
		t.Errorf("mixed parent did not select all: %v", sel.Peek())
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)
	uitest.Settles(t, tt, "CheckGroup marks")
	uitest.Click(t, tt, "Everything")
	if len(sel.Peek()) != 0 {
		t.Errorf("full parent did not clear: %v", sel.Peek())
	}
	const unknown = "choice: CheckGroup selection holds an unknown or repeated item"
	rejects(t, unknown, func() { CheckGroup([]string{"A"}, texts("Nope"), CheckGroupOptions{}) })
	rejects(t, "choice: CheckGroup needs distinct, non-empty items", func() { CheckGroup([]string{"A", "A"}, texts(), CheckGroupOptions{}) })
	rejects(t, "choice: CheckGroup needs a selection", func() { CheckGroup([]string{"A"}, nil, CheckGroupOptions{}) })
	bad := texts()
	later(t, unknown, func() { CheckGroup([]string{"A"}, bad, CheckGroupOptions{}) }, func() { bad.Set([]string{"Nope"}) })
	list := texts("A", "B")
	later(t, "choice: CheckGroup needs distinct, non-empty items",
		func() { CheckGroup(list, texts(), CheckGroupOptions{}) }, func() { list.Set([]string{"A", "A"}) })
}

func TestToggle(t *testing.T) {
	on := ui.NewSignal(false)
	changes, changed := count()
	tt := uitest.Open(t, func() { Toggle("Wi-Fi", on).OnChange(changed) }, 200, 80)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Wi-Fi")
	if !on.Peek() || *changes != 1 {
		t.Fatalf("switch on %v changes %d", on.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle)
	uitest.Settles(t, tt, "Toggle knob")
	rejects(t, `choice: Toggle "x" needs a label and state`, func() { Toggle("x", nil) })
}

func TestToggleRow(t *testing.T) {
	on := ui.NewSignal(true)
	changes, changed := count()
	tt := uitest.Open(t, func() { ToggleRow("Sounds", "Play cues on actions.", on).OnChange(changed) }, 360, 100)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Play cues on actions.")
	if on.Peek() || *changes != 1 {
		t.Fatalf("on %v changes %d", on.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle)
	uitest.Settles(t, tt, "ToggleRow knob")
	rejects(t, `choice: ToggleRow "x" needs a title and state`, func() { ToggleRow("x", "", nil) })
}

func TestOptions(t *testing.T) {
	plan, seats := ui.NewSignal("Free"), ui.NewSignal("One")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			OptionGroup("Plan", []string{"Free", "Pro"}, plan, OptionGroupOptions{Row: true}).OnChange(changed)
			OptionCard("Team", "For five or more.", "Team", seats).OnChange(changed)
		})
	}, 400, 200)
	if a, b := uitest.Find(t, tt, "Free"), uitest.Find(t, tt, "Pro"); a.Y != b.Y || a.X >= b.X {
		t.Errorf("Row options at %v and %v", a, b)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Pro")
	if plan.Peek() != "Pro" || *changes != 1 {
		t.Fatalf("plan %q changes %d", plan.Peek(), *changes)
	}
	tt.Key(0, ui.KeyLeft)
	if plan.Peek() != "Free" || *changes != 2 {
		t.Fatalf("arrow left gave %q, changes %d", plan.Peek(), *changes)
	}
	uitest.Click(t, tt, "Team")
	if seats.Peek() != "Team" || *changes != 3 {
		t.Fatalf("card gave %q, changes %d", seats.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select, sound.Select, sound.Select)
	uitest.Settles(t, tt, "Option dots")
	const invalid = `choice: OptionGroup "Plan" needs a label and a valid selection`
	later(t, invalid, func() { OptionGroup("Plan", []string{"Free", "Pro"}, plan, OptionGroupOptions{}) }, func() { plan.Set("Nope") })
	rejects(t, invalid, func() { OptionGroup("Plan", []string{"Free"}, nil, OptionGroupOptions{}) })
	rejects(t, `choice: OptionCard "x" needs a title and selection`, func() { OptionCard("x", "", "x", nil) })
}
