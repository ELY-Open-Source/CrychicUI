package desktop

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestClockItemTurnsOver(t *testing.T) {
	var first string
	tt := show(t, func() {
		first = ui.Current().Now().Format("15:04")
		ClockItem(ClockItemOptions{Format: "15:04"})
	}, 300, 200)
	if !exact(tt, first) {
		t.Errorf("clock shows %q, want %s", tt.Texts(), first)
	}
	for range 2 {
		tt.Advance(61 * time.Second)
		if now := tt.Now().Format("15:04"); !exact(tt, now) || exact(tt, first) {
			t.Errorf("the clock shows %q at %s", tt.Texts(), now)
		}
	}
}

func TestInspectorPaneFolds(t *testing.T) {
	changes := 0
	secs := list(InspectorSection{ID: "b", Title: "Booking", Rows: []InspectorRow{{ID: "k", Label: "Kiln", Value: "Kiln 2"}}},
		InspectorSection{ID: "f", Title: "Firing", Rows: []InspectorRow{{ID: "p", Label: "Peak", Value: "2232°F"}}})
	tt := show(t, func() { InspectorPane(secs).OnChange(func() { changes++ }) }, 320, 400)
	before := uitest.Baseline()
	click(t, tt, "Firing")
	uitest.Settles(t, tt, "fold")
	uitest.Cues(t, before, sound.Toggle)
	if r, ok := tt.Find("2232°F"); (ok && r.H > 0) || changes != 1 {
		t.Errorf("fold left %v, changes %d", r, changes)
	}
	secs.Set([]InspectorSection{{ID: "b", Title: "Booking", Rows: []InspectorRow{{ID: "k", Label: "Kiln", Value: "Kiln 3"}}}, secs.Peek()[1]})
	tt.Frame()
	uitest.Rests(t, tt, "new value")
	if _, ok := tt.Find("2232°F"); ok || !exact(tt, "Kiln 3") || changes != 1 {
		t.Errorf("texts %q, changes %d", tt.Texts(), changes)
	}
	panics(t, "needs rows", func() { InspectorPane([]InspectorSection{{ID: "a", Title: "A"}}) })
}

func TestUnifiedToolbarActions(t *testing.T) {
	query, changes, backs, forwards := ui.NewSignal(""), 0, 0, 0
	tt := uitest.Open(t, within(520, func() {
		UnifiedToolbar("Kiln calendar", query, func() { backs++ }, func() { forwards++ },
			UnifiedToolbarOptions{Subtitle: func() string { return "Week of Oct 26" }}).OnChange(func() { changes++ })
	}), 600, 200)
	uitest.Settles(t, tt, "arrival")
	before := uitest.Baseline()
	click(t, tt, "Back")
	click(t, tt, "Forward")
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	click(t, tt, "Search")
	tt.Type("kiln")
	tt.Frame()
	if backs != 1 || forwards != 1 || changes != 1 || query.Peek() != "kiln" {
		t.Errorf("backs %d, forwards %d, changes %d, query %q", backs, forwards, changes, query.Peek())
	}
	query.Set("raku")
	tt.Frame()
	if in, _ := tt.AccessByRole(ui.RoleTextField, "Search"); in.Value != "raku" || changes != 1 {
		t.Errorf("the field shows %q, changes %d", in.Value, changes)
	}
	panics(t, "a title and a query", func() { UnifiedToolbar(" ", ui.NewSignal(""), nothing, nothing, UnifiedToolbarOptions{}) })
}

func TestSourceListPicksByName(t *testing.T) {
	today, wait, inbox := SourceItem{ID: "t", Name: "Today", Icon: "sun"}, SourceItem{ID: "w", Name: "Waitlist", Icon: "clock", Count: 5}, SourceItem{ID: "i", Name: "Inbox", Icon: "mail"}
	groups := list(SourceGroup{ID: "l", Title: "Library", Items: []SourceItem{today, wait, inbox}})
	current, changes := ui.NewSignal("i"), 0
	tt := show(t, func() { SourceList(groups, current).OnChange(func() { changes++ }) }, 300, 300)
	swapUnderPress(t, tt, "Waitlist", func() {
		groups.Set([]SourceGroup{{ID: "l", Title: "Library", Items: []SourceItem{wait, today, inbox}}})
	})
	if current.Peek() != "i" {
		t.Errorf("a reorder under the pointer picked %q", current.Peek())
	}
	uitest.Rests(t, tt, "reorder")
	before := uitest.Baseline()
	click(t, tt, "Waitlist")
	click(t, tt, "Waitlist")
	uitest.Cues(t, before, sound.Select)
	if current.Peek() != "w" || changes != 1 {
		t.Errorf("current %q, changes %d", current.Peek(), changes)
	}
	current.Set("t")
	tt.Frame()
	checked(t, tt, "Today", true)
	checked(t, tt, "Waitlist", false)
	panics(t, "repeated", func() {
		a := []SourceItem{{ID: "a", Name: "A", Icon: "sun"}}
		SourceList([]SourceGroup{{ID: "x", Title: "X", Items: a}, {ID: "y", Title: "Y", Items: a}}, ui.NewSignal("a"))
	})
	panics(t, "a current item among", func() { SourceList(groups, ui.NewSignal("none")) })
}

func TestPreferencesSwitchesPane(t *testing.T) {
	tabs := []PrefTab{{ID: "g", Name: "General", Icon: "settings-2"}, {ID: "a", Name: "Accounts", Icon: "user"}, {ID: "n", Name: "Notifications", Icon: "bell"}}
	picked, changes := ui.NewSignal("g"), 0
	tt := show(t, func() {
		Preferences(tabs, picked, func(id string) { ui.Text("pane " + id) }).OnChange(func() { changes++ })
	}, 520, 400)
	before := uitest.Baseline()
	click(t, tt, "Notifications")
	click(t, tt, "Notifications")
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "pane")
	n := 0
	for _, s := range tt.Texts() {
		if s == "Notifications" {
			n++
		}
	}
	// The tab, labeled by its text, and the window title.
	if picked.Peek() != "n" || n != 2 || changes != 1 || !exact(tt, "pane n") {
		t.Errorf("picked %q, Notifications shows %d times, changes %d", picked.Peek(), n, changes)
	}
	picked.Set("a")
	tt.Frame()
	if tab, ok := tt.AccessByRole(ui.RoleTab, "Accounts"); !ok || !(tab.Selected || tab.Checked) {
		t.Errorf("the Accounts tab is not picked: %+v", tab)
	}
	if tab, _ := tt.AccessByRole(ui.RoleTab, "Notifications"); tab.Selected || tab.Checked {
		t.Errorf("the Notifications tab stays picked: %+v", tab)
	}
	if !exact(tt, "pane a") || changes != 1 {
		t.Errorf("texts %q, changes %d", tt.Texts(), changes)
	}
	panics(t, "a picked one and a body", func() { Preferences(tabs, ui.NewSignal("g"), nil) })
	panics(t, "a picked one and a body", func() { Preferences(tabs, ui.NewSignal("z"), func(string) {}) })
}

func TestAboutAndProgress(t *testing.T) {
	done, closes := ui.NewSignal(12.0), 0
	tt := show(t, func() {
		About("Glaze", AboutOptions{Version: "3.2.0"})
		ProgressWindow("Exporting firing logs", done, 40, func() { closes++ }, ProgressWindowOptions{})
	}, 480, 800)
	if !exact(tt, "Version 3.2.0") || !exact(tt, "12 of 40 items") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Cancel")
	uitest.Cues(t, before, sound.Tap)
	done.Set(40)
	tt.Frame()
	uitest.Settles(t, tt, "bar")
	if closes != 1 || !exact(tt, "Done") {
		t.Errorf("closes %d, texts %q", closes, tt.Texts())
	}
	refuses(t, "done <= total", func() { done.Set(41) })
	panics(t, "done <= total", func() { ProgressWindow("Export", 5, 4, nothing, ProgressWindowOptions{}) })
	panics(t, "app name", func() { About(" ", AboutOptions{}) })
}

func TestUpdateAndPermission(t *testing.T) {
	access, changes, installs, laters := ui.NewSignal(Undecided), 0, 0, 0
	tt := show(t, func() {
		UpdatePrompt("Glaze", "3.3.0", []string{"Faster calendar."}, func() { installs++ }, func() { laters++ }, UpdatePromptOptions{})
		PermissionPrompt("Glaze", "camera", access, PermissionPromptOptions{}).OnChange(func() { changes++ })
	}, 480, 900)
	before := uitest.Baseline()
	click(t, tt, "Later")
	click(t, tt, "Install update")
	click(t, tt, "Allow")
	click(t, tt, "Allow")
	click(t, tt, "Don't allow")
	uitest.Cues(t, before, sound.Tap, sound.Success, sound.Tap, sound.Tap)
	uitest.Rests(t, tt, "answer")
	if access.Peek() != Denied || changes != 2 || installs != 1 || laters != 1 || !exact(tt, "Access denied. Change it in Settings.") {
		t.Errorf("access %d, changes %d, installs %d, laters %d, texts %q", access.Peek(), changes, installs, laters, tt.Texts())
	}
	access.Set(Allowed)
	tt.Frame()
	checked(t, tt, "Allow", true)
	if !exact(tt, "Access allowed. Change it in Settings.") || changes != 2 {
		t.Errorf("texts %q, changes %d", tt.Texts(), changes)
	}
	panics(t, "known answer", func() { PermissionPrompt("Glaze", "camera", ui.NewSignal(Access(5)), PermissionPromptOptions{}) })
}

func TestTrayMenuAndSpaces(t *testing.T) {
	chosen, space, changes := ui.NewSignal(""), ui.NewSignal("Studio"), 0
	count := func() { changes++ }
	tt := show(t, func() {
		Spaces([]string{"Studio", "Bookkeeping"}, space).OnChange(count)
		TrayMenu([]TrayItem{{ID: "open", Label: "Open Glaze"}, {ID: "pause", Label: "Pause sync", Icon: "pause"}}, chosen, TrayMenuOptions{Label: "Glaze"}).OnChange(count)
	}, 400, 500)
	before := uitest.Baseline()
	click(t, tt, "Bookkeeping")
	click(t, tt, "Bookkeeping")
	click(t, tt, "Glaze")
	uitest.Rests(t, tt, "menu")
	click(t, tt, "Pause sync")
	uitest.Cues(t, before, sound.Select, sound.Open, sound.Tap)
	if space.Peek() != "Bookkeeping" || chosen.Peek() != "pause" || changes != 3 {
		t.Errorf("space %q, chosen %q, changes %d", space.Peek(), chosen.Peek(), changes)
	}
	space.Set("Studio")
	tt.Frame()
	checked(t, tt, "Studio", true)
	checked(t, tt, "Bookkeeping", false)
	if changes != 3 {
		t.Errorf("the app's own Set reported a change")
	}
	panics(t, "current one", func() { Spaces([]string{"A"}, ui.NewSignal("B")) })
}

func TestSnapLayoutsPicks(t *testing.T) {
	picked, changes := ui.NewSignal(Snap{Layout: -1}), 0
	tt := show(t, func() { SnapLayouts(picked, SnapLayoutsOptions{}).OnChange(func() { changes++ }) }, 400, 400)
	before := uitest.Baseline()
	click(t, tt, "Layout 4, area 3")
	click(t, tt, "Layout 4, area 3")
	uitest.Cues(t, before, sound.Select)
	if picked.Peek() != (Snap{3, 2}) || changes != 1 {
		t.Errorf("picked %v, changes %d", picked.Peek(), changes)
	}
	picked.Set(Snap{0, 1})
	tt.Frame()
	checked(t, tt, "Layout 1, area 2", true)
	checked(t, tt, "Layout 4, area 3", false)
	panics(t, "known layout", func() { SnapLayouts(ui.NewSignal(Snap{0, 5}), SnapLayoutsOptions{}) })
}

func TestTaskManagerBusiestFirst(t *testing.T) {
	procs := list(Process{ID: "m", Name: "Mail", Icon: "mail", CPU: 0.8}, Process{ID: "b", Name: "Browser", Icon: "globe", CPU: 31})
	tt := show(t, func() { TaskManager(procs, TaskManagerOptions{}) }, 480, 400)
	if b, m := uitest.Find(t, tt, "Browser"), uitest.Find(t, tt, "Mail"); b.Y > m.Y || !exact(tt, "31.0%") {
		t.Errorf("order %v, %v; texts %q", b, m, tt.Texts())
	}
	procs.Set([]Process{{ID: "m", Name: "Mail", Icon: "mail", CPU: 64}, procs.Peek()[1]})
	tt.Frame()
	uitest.Settles(t, tt, "load")
	if b, m := uitest.Find(t, tt, "Browser"), uitest.Find(t, tt, "Mail"); b.Y < m.Y || !exact(tt, "64.0%") {
		t.Errorf("new order %v, %v; texts %q", b, m, tt.Texts())
	}
	panics(t, "CPU 0 to 100", func() {
		TaskManager([]Process{{ID: "a", Name: "A", Icon: "cpu", CPU: math.NaN()}}, TaskManagerOptions{})
	})
}

func TestTerminalWindowPrompt(t *testing.T) {
	output := list("$ glaze login", "Signed in")
	tt := uitest.Open(t, uitest.Padded(func() { TerminalWindow("zsh", output, TerminalWindowOptions{}) }), 480, 400)
	tt.Advance(2 * time.Second)
	if !tt.HasText("glaze login") || !exact(tt, "Signed in") {
		t.Errorf("texts %q", tt.Texts())
	}
	on := bytes.Clone(tt.Image().Pix)
	tt.Advance(550 * time.Millisecond)
	if bytes.Equal(on, tt.Image().Pix) {
		t.Error("the caret does not blink")
	}
	output.Set(append(output.Peek(), "Booked kiln 2"))
	tt.Frame()
	if !exact(tt, "Booked kiln 2") {
		t.Errorf("a new line is missing: %q", tt.Texts())
	}
}

func TestLockScreenUnlocks(t *testing.T) {
	password, unlocked, changes := ui.NewSignal(""), ui.NewSignal(false), 0
	tt := show(t, func() {
		LockScreen("Maya Chen", password, func(s string) bool { return s == "glaze" }, unlocked, LockScreenOptions{}).OnChange(func() { changes++ })
	}, 480, 700)
	before := uitest.Baseline()
	click(t, tt, "Unlock")
	click(t, tt, "Password")
	tt.Type("kiln")
	tt.Frame()
	click(t, tt, "Unlock")
	if password.Peek() != "" || unlocked.Peek() || changes != 2 {
		t.Errorf("a wrong password: kept %q, unlocked %v, changes %d", password.Peek(), unlocked.Peek(), changes)
	}
	click(t, tt, "Password")
	tt.Type("glaze")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	uitest.Cues(t, before, sound.Error, sound.Success)
	if !unlocked.Peek() || !exact(tt, "Welcome back") || changes != 4 {
		t.Errorf("unlocked %v, changes %d, texts %q", unlocked.Peek(), changes, tt.Texts())
	}
	unlocked.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, "locked again")
	if _, ok := tt.Find("Unlock"); !ok || changes != 4 {
		t.Errorf("no field once locked again, changes %d", changes)
	}
	panics(t, "a check", func() { LockScreen("Maya", ui.NewSignal(""), nil, ui.NewSignal(false), LockScreenOptions{}) })
}
