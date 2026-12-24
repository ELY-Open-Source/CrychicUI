package desktop

import (
	"bytes"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestWindowFrameAndLights(t *testing.T) {
	closes, zooms := 0, 0
	inactive := ui.NewSignal(false)
	tt := show(t, func() {
		WindowFrame("Kiln calendar", WindowFrameOptions{Inactive: inactive.Get}, func() { ui.Text("Kiln 2 · cone 6") })
		TrafficLights(func() { closes++ }, nothing, func() { zooms++ }, TrafficLightsOptions{})
	}, 480, 400)
	if !exact(tt, "Kiln 2 · cone 6") {
		t.Errorf("body missing: %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Close")
	click(t, tt, "Zoom")
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	if closes != 1 || zooms != 1 {
		t.Errorf("closes %d, zooms %d", closes, zooms)
	}
	uitest.Rests(t, tt, "press")
	active := bytes.Clone(tt.Image().Pix)
	inactive.Set(true)
	tt.Frame()
	if bytes.Equal(active, tt.Image().Pix) {
		t.Error("an inactive window looks active")
	}
	panics(t, "a title and a body", func() { WindowFrame("Kiln", WindowFrameOptions{}, nil) })
}

func TestTitleTabsPickAndReorder(t *testing.T) {
	tabs, picked, adds, changes := list("Kiln calendar", "Members", "Invoices"), ui.NewSignal("Kiln calendar"), 0, 0
	tt := show(t, func() {
		TitleTabs(tabs, picked, func() { adds++ }, TitleTabsOptions{}).OnChange(func() { changes++ })
	}, 520, 300)
	before := uitest.Baseline()
	click(t, tt, "Members")
	click(t, tt, "Members")
	click(t, tt, "New tab")
	uitest.Cues(t, before, sound.Select, sound.Tap)
	if picked.Peek() != "Members" || adds != 1 || changes != 1 {
		t.Errorf("picked %q, adds %d, changes %d", picked.Peek(), adds, changes)
	}
	swapUnderPress(t, tt, "Invoices", func() { tabs.Set([]string{"Invoices", "Members", "Kiln calendar"}) })
	if picked.Peek() != "Members" {
		t.Errorf("a reorder under the pointer picked %q", picked.Peek())
	}
	picked.Set("Invoices")
	tt.Frame()
	checked(t, tt, "Invoices", true)
	checked(t, tt, "Members", false)
	panics(t, "picked one", func() { TitleTabs([]string{"A"}, ui.NewSignal("D"), nothing, TitleTabsOptions{}) })
	panics(t, "repeated", func() { TitleTabs([]string{"A", "A"}, ui.NewSignal("A"), nothing, TitleTabsOptions{}) })
}

func menus() []Menu {
	return []Menu{
		{ID: "file", Title: "File", Items: []MenuItem{{ID: "new", Label: "New booking", Shortcut: "⌘N"}, {ID: "export", Label: "Export PDF"}}},
		{ID: "edit", Title: "Edit", Items: []MenuItem{{ID: "undo", Label: "Undo", Shortcut: "⌘Z"}}},
	}
}

func TestMenuBarOpensOneAndChooses(t *testing.T) {
	chosen, changes := ui.NewSignal(""), 0
	tt := show(t, func() { MenuBar("Glaze", menus(), chosen).OnChange(func() { changes++ }) }, 480, 400)
	before := uitest.Baseline()
	click(t, tt, "File")
	uitest.Rests(t, tt, "File")
	click(t, tt, "Edit")
	uitest.Rests(t, tt, "Edit")
	if r, ok := tt.Find("New booking"); ok && r.H > 0 {
		t.Errorf("opening Edit left File open: %v", r)
	}
	click(t, tt, "Undo")
	uitest.Cues(t, before, sound.Open, sound.Open, sound.Tap)
	if chosen.Peek() != "undo" || changes != 3 {
		t.Errorf("chosen %q, changes %d", chosen.Peek(), changes)
	}
	panics(t, "repeated", func() {
		MenuBar("Glaze", []Menu{{ID: "a", Title: "A", Items: []MenuItem{{ID: "1", Label: "Close"}}}, {ID: "b", Title: "B", Items: []MenuItem{{ID: "2", Label: "Close"}}}}, ui.NewSignal(""))
	})
}

func TestStatusBarTones(t *testing.T) {
	left := list(StatusItem{ID: "sync", Icon: "check", Text: "Synced", Tone: 1})
	tt := uitest.Open(t, within(480, func() { StatusBar(left, []StatusItem{{ID: "v", Text: "Glaze 3.2"}}) }), 600, 200)
	uitest.Settles(t, tt, "arrival")
	if !exact(tt, "Synced") || !exact(tt, "Glaze 3.2") {
		t.Errorf("texts %q", tt.Texts())
	}
	left.Set([]StatusItem{{ID: "sync", Text: "Offline", Tone: 3}})
	tt.Frame()
	uitest.Rests(t, tt, "new fact")
	if !exact(tt, "Offline") || exact(tt, "Synced") {
		t.Errorf("new texts %q", tt.Texts())
	}
	panics(t, "tone 0 to 3", func() { StatusBar([]StatusItem{{ID: "x", Text: "x", Tone: 4}}, []StatusItem(nil)) })
}

func TestDockReportsEveryClick(t *testing.T) {
	apps := []DockApp{{ID: "glaze", Name: "Glaze", Icon: "flame", Badge: 3}, {ID: "mail", Name: "Mail", Icon: "mail", Badge: 120}, {ID: "cal", Name: "Calendar", Icon: "calendar"}}
	opened, changes := ui.NewSignal(""), 0
	tt := show(t, func() { Dock(apps, opened).OnChange(func() { changes++ }) }, 480, 300)
	if !exact(tt, "99") {
		t.Errorf("a badge over 99 is not capped: %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Mail")
	uitest.Settles(t, tt, "bounce")
	click(t, tt, "Mail")
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	if opened.Peek() != "mail" || changes != 2 {
		t.Errorf("opened %q, changes %d", opened.Peek(), changes)
	}
	tt = show(t, func() { Dock(apps, opened) }, 480, 300)
	still := bytes.Clone(tt.Image().Pix)
	tt.MoveTo(uitest.Find(t, tt, "Glaze").Center())
	tt.Frame()
	tt.Advance(time.Second)
	if bytes.Equal(still, tt.Image().Pix) {
		t.Error("hovering an app did not magnify it")
	}
	tt.MoveTo(ui.Point{X: 470, Y: 290})
	uitest.Rests(t, tt, "leave")
	if !bytes.Equal(still, tt.Image().Pix) {
		t.Error("the dock stays magnified once left")
	}
	panics(t, "badge of 0 or more", func() { Dock([]DockApp{{ID: "a", Name: "A", Icon: "flame", Badge: -1}}, ui.NewSignal("")) })
}

func TestLauncherFiltersAndPicks(t *testing.T) {
	apps := []LaunchApp{{ID: "cal", Name: "Calendar", Icon: "calendar", Category: "Time"}, {ID: "mail", Name: "Mail", Icon: "mail", Category: "Messages"}}
	query, picked, changes := ui.NewSignal(""), ui.NewSignal(""), 0
	tt := show(t, func() { Launcher(apps, query, picked, LauncherOptions{}).OnChange(func() { changes++ }) }, 480, 500)
	click(t, tt, "Search apps")
	tt.Type("tim")
	uitest.Rests(t, tt, "filter")
	if !tt.HasText("Calendar") || tt.HasText("Mail") {
		t.Errorf("category filter: %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Calendar")
	click(t, tt, "Calendar")
	uitest.Cues(t, before, sound.Select)
	if changes != 2 {
		t.Errorf("changes %d, want a query and a pick", changes)
	}
	click(t, tt, "Search apps")
	tt.Type("zzz")
	uitest.Rests(t, tt, "none")
	if picked.Peek() != "cal" || !exact(tt, "No apps match") {
		t.Errorf("picked %q, texts %q", picked.Peek(), tt.Texts())
	}
	query.Set("")
	picked.Set("mail")
	tt.Frame()
	checked(t, tt, "Mail", true)
	checked(t, tt, "Calendar", false)
	panics(t, "repeated", func() {
		Launcher([]LaunchApp{apps[0], apps[0]}, ui.NewSignal(""), ui.NewSignal(""), LauncherOptions{})
	})
}

func TestWindowSwitcherCycles(t *testing.T) {
	windows := []SwitchWindow{{ID: "k", App: "Glaze", Title: "Kiln calendar", Icon: "flame"}, {ID: "i", App: "Mail", Title: "Inbox", Icon: "mail"}, {ID: "p", App: "Photos", Title: "Glaze tests", Icon: "image"}}
	current, changes := ui.NewSignal("k"), 0
	tt := show(t, func() { WindowSwitcher(windows, current, WindowSwitcherOptions{}).OnChange(func() { changes++ }) }, 600, 400)
	before := uitest.Baseline()
	click(t, tt, "Next window")
	click(t, tt, "Glaze tests")
	click(t, tt, "Next window")
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	if current.Peek() != "k" || changes != 3 {
		t.Errorf("next from the last window gave %q, changes %d", current.Peek(), changes)
	}
	current.Set("i")
	tt.Frame()
	checked(t, tt, "Inbox", true)
	checked(t, tt, "Kiln calendar", false)
	one := ui.NewSignal("k")
	tt = show(t, func() { WindowSwitcher(windows[:1], one, WindowSwitcherOptions{}) }, 600, 400)
	before = uitest.Baseline()
	click(t, tt, "Next window")
	uitest.Cues(t, before)
}

func TestDesktopIconSelectsThenOpens(t *testing.T) {
	selected, opened, changes := ui.NewSignal(false), ui.NewSignal(0), 0
	tt := show(t, func() { DesktopIcon("Firing logs", "folder", selected, opened).OnChange(func() { changes++ }) }, 300, 300)
	before := uitest.Baseline()
	click(t, tt, "Firing logs")
	tt.Advance(time.Second)
	at := uitest.Find(t, tt, "Firing logs").Center()
	tt.ClickCount(at, 1)
	tt.ClickCount(at, 2)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	uitest.Cues(t, before, sound.Select, sound.Open, sound.Open)
	if !selected.Peek() || opened.Peek() != 2 || changes != 3 {
		t.Errorf("selected %v, opened %d, changes %d", selected.Peek(), opened.Peek(), changes)
	}
	selected.Set(false)
	tt.Frame()
	checked(t, tt, "Firing logs", false)
	panics(t, "0 or more", func() { DesktopIcon("A", "folder", ui.NewSignal(false), ui.NewSignal(-1)) })
}

func TestNotificationCenterGroupsAndClears(t *testing.T) {
	notes := list(DesktopNote{ID: "a", App: "Glaze", Icon: "flame", Title: "Kiln 2 is cooling"}, DesktopNote{ID: "b", App: "Glaze", Icon: "flame", Title: "Waitlist"},
		DesktopNote{ID: "c", App: "Mail", Icon: "mail", Title: "Daniel Okafor"})
	tt := show(t, func() { NotificationCenter(notes, func() { notes.Set(nil) }, NotificationCenterOptions{}) }, 480, 600)
	if !exact(tt, "2") || !exact(tt, "1") {
		t.Errorf("group counts: %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Clear all")
	uitest.Rests(t, tt, "clear")
	uitest.Cues(t, before, sound.Delete)
	if !exact(tt, "No notifications") {
		t.Errorf("no empty state: %q", tt.Texts())
	}
	panics(t, "repeated", func() {
		NotificationCenter([]DesktopNote{notes0(), notes0()}, nothing, NotificationCenterOptions{})
	})
}

func notes0() DesktopNote { return DesktopNote{ID: "a", App: "Glaze", Icon: "flame", Title: "x"} }

func TestControlCenterToggles(t *testing.T) {
	v, changes := ui.NewSignal(Controls{Volume: 0.5, Brightness: 0.5}), 0
	tt := show(t, func() { ControlCenter(v, ControlCenterOptions{}).OnChange(func() { changes++ }) }, 400, 500)
	before := uitest.Baseline()
	click(t, tt, "Bluetooth")
	uitest.Cues(t, before, sound.Toggle)
	uitest.Rests(t, tt, "toggle")
	if !v.Peek().Bluetooth || !exact(tt, "On") || changes != 1 {
		t.Errorf("bluetooth %v, changes %d, texts %q", v.Peek().Bluetooth, changes, tt.Texts())
	}
	before = uitest.Baseline()
	slider, ok := tt.AccessByRole(ui.RoleSlider, "Sound")
	if !ok {
		t.Fatal("no Sound slider")
	}
	tt.ClickAt(slider.Bounds.Center())
	tt.Key(0, ui.KeyEnd)
	uitest.Cues(t, before, sound.Tick)
	if v.Peek().Volume != 1 || !v.Peek().Bluetooth || changes != 2 {
		t.Errorf("after End: %+v, changes %d", v.Peek(), changes)
	}
	v.Set(Controls{Wifi: true, Volume: 0.25})
	tt.Frame()
	checked(t, tt, "Wi-Fi", true)
	checked(t, tt, "Bluetooth", false)
	if a, _ := tt.AccessByRole(ui.RoleSlider, "Sound"); a.Now != 0.25 || changes != 2 {
		t.Errorf("the slider is at %v, changes %d", a.Now, changes)
	}
	refuses(t, "level 0 to 1", func() { v.Set(Controls{Brightness: 2}) })
	panics(t, "level 0 to 1", func() { ControlCenter(ui.NewSignal(Controls{Volume: 1.5}), ControlCenterOptions{}) })
}

func TestHUDFadesAfterChange(t *testing.T) {
	level := ui.NewSignal(0.5)
	tt := uitest.Open(t, uitest.Padded(func() { VolumeHUD(level, VolumeHUDOptions{}) }), 300, 300)
	tt.Advance(300 * time.Millisecond)
	first := bytes.Clone(tt.Image().Pix)
	tt.Advance(3 * time.Second)
	gone := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(first, gone) {
		t.Error("the overlay did not show at first")
	}
	level.Set(0.6)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(gone, tt.Image().Pix) {
		t.Error("a level change did not show the overlay")
	}
	tt.Advance(3 * time.Second)
	if !bytes.Equal(gone, tt.Image().Pix) {
		t.Error("the overlay did not fade")
	}
	refuses(t, "level 0 to 1", func() { level.Set(2) })
	panics(t, "level 0 to 1", func() { BrightnessHUD(2, BrightnessHUDOptions{}) })
}

func TestBatteryPercent(t *testing.T) {
	level := ui.NewSignal(0.0)
	tt := show(t, func() { BatteryItem(level, BatteryItemOptions{}) }, 300, 200)
	for _, c := range []struct {
		level float64
		want  string
	}{{0.996, "99%"}, {0.001, "1%"}, {1, "100%"}, {0, "0%"}, {0.5, "50%"}} {
		level.Set(c.level)
		tt.Frame()
		uitest.Rests(t, tt, "level")
		if !exact(tt, c.want) {
			t.Errorf("level %v shows %q, want %s", c.level, tt.Texts(), c.want)
		}
	}
	panics(t, "level 0 to 1", func() { BatteryItem(1.2, BatteryItemOptions{}) })
}

func TestWifiItemJoins(t *testing.T) {
	nets := []Network{{ID: "s", Name: "Kiln Studio", Bars: 3, Secure: true}, {ID: "g", Name: "Kiln Guest", Bars: 1}}
	current, changes := ui.NewSignal(""), 0
	tt := show(t, func() { WifiItem(nets, current, WifiItemOptions{}).OnChange(func() { changes++ }) }, 400, 400)
	before := uitest.Baseline()
	click(t, tt, "Wi-Fi")
	uitest.Rests(t, tt, "menu")
	click(t, tt, "Kiln Guest")
	uitest.Cues(t, before, sound.Open, sound.Select)
	if current.Peek() != "g" || changes != 2 {
		t.Errorf("current %q, changes %d", current.Peek(), changes)
	}
	current.Set("s")
	tt.Frame()
	click(t, tt, "Wi-Fi")
	uitest.Rests(t, tt, "menu again")
	checked(t, tt, "Kiln Studio", true)
	checked(t, tt, "Kiln Guest", false)
	panics(t, "or none", func() { WifiItem(nets, ui.NewSignal("Cafe"), WifiItemOptions{}) })
	panics(t, "0 to 3 bars", func() { WifiItem([]Network{{ID: "a", Name: "A", Bars: 4}}, ui.NewSignal(""), WifiItemOptions{}) })
}
