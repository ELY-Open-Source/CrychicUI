package gallery

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/desktop"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var desktopEntries = []Entry{
	{ID: 1456, Name: "WindowFrame", Category: "desktop", Summary: "Window with title bar and body.", Demo: demoDesktopWindowFrame},
	{ID: 1457, Name: "TrafficLights", Category: "desktop", Summary: "Close, minimize, zoom with hover glyphs; cue Tap.", Demo: demoDesktopTrafficLights},
	{ID: 1458, Name: "TitleTabs", Category: "desktop", Summary: "Tabs in a title bar; cue Select.", Demo: demoDesktopTitleTabs},
	{ID: 1459, Name: "MenuBar", Category: "desktop", Summary: "App menu bar; cue Open.", Demo: demoDesktopMenuBar},
	{ID: 1460, Name: "StatusBar", Category: "desktop", Summary: "Window status bar.", Demo: demoDesktopStatusBar},
	{ID: 1461, Name: "Dock", Category: "desktop", Summary: "Dock that magnifies; cue Tap.", Demo: demoDesktopDock},
	{ID: 1462, Name: "Launcher", Category: "desktop", Summary: "App grid with search; cue Select.", Demo: demoDesktopLauncher},
	{ID: 1463, Name: "WindowSwitcher", Category: "desktop", Summary: "Alt-tab strip; cue Tick.", Demo: demoDesktopWindowSwitcher},
	{ID: 1464, Name: "DesktopIcon", Category: "desktop", Summary: "Icon with label; select and open; cue Open.", Demo: demoDesktopIcon},
	{ID: 1465, Name: "NotificationCenter", Category: "desktop", Summary: "Notifications by app.", Demo: demoDesktopNotificationCenter},
	{ID: 1466, Name: "ControlCenter", Category: "desktop", Summary: "Toggles and sliders; cue Toggle.", Demo: demoDesktopControlCenter},
	{ID: 1467, Name: "VolumeHUD", Category: "desktop", Summary: "Volume overlay that fades.", Demo: demoDesktopVolumeHUD},
	{ID: 1468, Name: "BrightnessHUD", Category: "desktop", Summary: "Brightness overlay.", Demo: demoDesktopBrightnessHUD},
	{ID: 1469, Name: "BatteryItem", Category: "desktop", Summary: "Menu bar battery.", Demo: demoDesktopBatteryItem},
	{ID: 1470, Name: "WifiItem", Category: "desktop", Summary: "Menu bar wifi with networks; cue Select.", Demo: demoDesktopWifiItem},
}

func init() { register(desktopEntries...) }

// desk builds a demo in a column w wide.
func desk(w float32, content func()) ui.Element {
	return ui.Column().Style(s.Width(w)).Children(content)
}

func demoDesktopWindowFrame(func(string)) {
	desk(480, func() {
		desktop.WindowFrame("Glaze — Kiln calendar", desktop.WindowFrameOptions{}, func() {
			ui.Column().BaseStyle(s.Gap(8)).Style(s.Width(s.Fill)).Children(func() {
				for _, row := range [][2]string{{"Kiln 2 · cone 6", "Fri 8:00"}, {"Raku pit", "Sat 10:00"}, {"Kiln 1 · bisque", "Mon 7:30"}} {
					ui.Row().Style(s.Width(s.Fill)).Children(func() {
						ui.Text(row[0]).Style(s.FontSize(kit.Rem(0.84)), s.FontWeight(s.Bold), s.Grow(1))
						ui.Text(row[1]).Style(s.FontSize(kit.Rem(0.8)), s.TextColor(s.Palette.TextMuted))
					})
				}
			})
		})
	})
}

func demoDesktopTrafficLights(log func(string)) {
	desk(320, func() {
		desktop.TrafficLights(func() { log("close") }, func() { log("minimize") }, func() { log("zoom") }, desktop.TrafficLightsOptions{})
	})
}

func demoDesktopTitleTabs(log func(string)) {
	tabs := []string{"Kiln calendar", "Members", "Invoices"}
	picked := ui.NewSignal(tabs[0])
	desk(480, func() {
		desktop.TitleTabs(tabs, picked, func() { log("new tab") }, desktop.TitleTabsOptions{}).
			OnChange(func() { log(fmt.Sprintf("tab %d", slices.Index(tabs, picked.Peek()))) })
	})
}

// logChoice logs a menu opening or its command.
func logChoice(log func(string), chosen *ui.Signal[string]) func() {
	return func() {
		if chosen.Peek() == "" {
			log("menu open")
			return
		}
		log("chose " + chosen.Peek())
		chosen.Set("")
	}
}

func demoDesktopMenuBar(log func(string)) {
	chosen := ui.NewSignal("")
	item := func(label, shortcut string) desktop.MenuItem {
		return desktop.MenuItem{ID: label, Label: label, Shortcut: shortcut}
	}
	desk(480, func() {
		desktop.MenuBar("Glaze", []desktop.Menu{
			{ID: "file", Title: "File", Items: []desktop.MenuItem{item("New booking", "⌘N"), item("Open…", "⌘O"), item("Export PDF", "⇧⌘E")}},
			{ID: "edit", Title: "Edit", Items: []desktop.MenuItem{item("Undo", "⌘Z"), item("Redo", "⇧⌘Z")}},
			{ID: "view", Title: "View", Items: []desktop.MenuItem{item("Show calendar", "⌘1"), item("Show members", "⌘2")}},
		}, chosen).OnChange(logChoice(log, chosen))
	}).Style(s.Height(260))
}

func demoDesktopStatusBar(func(string)) {
	desk(480, func() {
		desktop.StatusBar(
			[]desktop.StatusItem{{ID: "sync", Icon: "check", Text: "Synced", Tone: 1}, {ID: "firings", Text: "3 firings today"}},
			[]desktop.StatusItem{{ID: "net", Icon: "wifi", Text: "Online", Tone: 1}, {ID: "version", Text: "Glaze 3.2"}})
	})
}

func demoDesktopDock(log func(string)) {
	opened := ui.NewSignal("")
	desk(520, func() {
		desktop.Dock([]desktop.DockApp{
			{ID: "Glaze", Name: "Glaze", Icon: "flame", Running: true, Badge: 3}, {ID: "Mail", Name: "Mail", Icon: "mail", Running: true, Badge: 12},
			{ID: "Calendar", Name: "Calendar", Icon: "calendar"}, {ID: "Photos", Name: "Photos", Icon: "image"}, {ID: "Music", Name: "Music", Icon: "music"},
			{ID: "Terminal", Name: "Terminal", Icon: "square-terminal", Running: true}, {ID: "Settings", Name: "Settings", Icon: "settings-2"},
		}, opened).OnChange(func() { log("opened " + opened.Peek()) })
	}).Style(s.Padding(40, 0, 0, 0), s.Align(s.Center))
}

func demoDesktopLauncher(log func(string)) {
	query, picked, before := ui.NewSignal(""), ui.NewSignal(""), ""
	app := func(name, icon, category string) desktop.LaunchApp {
		return desktop.LaunchApp{ID: name, Name: name, Icon: icon, Category: category}
	}
	desk(480, func() {
		desktop.Launcher([]desktop.LaunchApp{
			app("Glaze", "flame", "Studio"), app("Calendar", "calendar", "Time"),
			app("Mail", "mail", "Messages"), app("Photos", "image", "Media"),
			app("Music", "music", "Media"), app("Notes", "notebook-pen", "Writing"),
			app("Terminal", "square-terminal", "Developer"), app("Settings", "settings-2", "System"),
		}, query, picked, desktop.LauncherOptions{}).OnChange(func() {
			if picked.Peek() != before {
				before = picked.Peek()
				log("picked " + before)
			} else {
				log(fmt.Sprintf("query %d runes", utf8.RuneCountInString(query.Peek())))
			}
		})
	})
}

func demoDesktopWindowSwitcher(log func(string)) {
	windows := []desktop.SwitchWindow{
		{ID: "glaze", App: "Glaze", Title: "Kiln calendar — week of Oct 26", Icon: "flame"},
		{ID: "mail", App: "Mail", Title: "Inbox — 12 unread", Icon: "mail"},
		{ID: "photos", App: "Photos", Title: "Spring glaze tests", Icon: "image"},
		{ID: "terminal", App: "Terminal", Title: "glaze-cli — zsh", Icon: "square-terminal"},
	}
	current := ui.NewSignal(windows[0].ID)
	desk(520, func() {
		desktop.WindowSwitcher(windows, current, desktop.WindowSwitcherOptions{}).OnChange(func() {
			at := slices.IndexFunc(windows, func(w desktop.SwitchWindow) bool { return w.ID == current.Peek() })
			log(fmt.Sprintf("window %d", at))
		})
	}).Style(s.Align(s.Center))
}

func demoDesktopIcon(log func(string)) {
	ui.Row().Style(s.Width(480), s.Gap(8)).Children(func() {
		for _, f := range [][2]string{{"Firing logs", "folder"}, {"Shelf map.pdf", "file-text"}, {"Members.csv", "file-spreadsheet"}} {
			selected, opened, before := ui.NewSignal(false), ui.NewSignal(0), 0
			desktop.DesktopIcon(f[0], f[1], selected, opened).OnChange(func() {
				if opened.Peek() != before {
					before = opened.Peek()
					log(fmt.Sprintf("opened %s %d", f[0], before))
				} else {
					log("selected " + f[0])
				}
			})
		}
	})
}

func demoDesktopNotificationCenter(log func(string)) {
	at := func(h, m int) time.Time { return time.Date(2026, 10, 26, h, m, 0, 0, time.UTC) }
	notes := ui.NewSignalFunc([]desktop.DesktopNote{
		{ID: "g1", App: "Glaze", Icon: "flame", Title: "Kiln 2 is cooling", Text: "Your cone 6 firing peaked at 2232°F.", Time: at(9, 40)},
		{ID: "g2", App: "Glaze", Icon: "flame", Title: "Waitlist spot open", Text: "Priya Nair can join Tuesday's class.", Time: at(9, 12)},
		{ID: "m1", App: "Mail", Icon: "mail", Title: "Daniel Okafor", Text: "Photos from the shoot are up.", Time: at(8, 55)},
		{ID: "c1", App: "Calendar", Icon: "calendar", Title: "Glaze mixing at 11:00", Time: at(8, 30)},
	}, nil)
	desk(400, func() {
		desktop.NotificationCenter(notes, func() {
			notes.Set(nil)
			log("cleared")
		}, desktop.NotificationCenterOptions{})
	})
}

func demoDesktopControlCenter(log func(string)) {
	controls := ui.NewSignal(desktop.Controls{Wifi: true, Volume: 0.6, Brightness: 0.8})
	desk(360, func() {
		desktop.ControlCenter(controls, desktop.ControlCenterOptions{}).OnChange(func() {
			v := controls.Peek()
			log(fmt.Sprintf("wifi %v, bluetooth %v, focus %v, dark %v, sound %.0f%%, display %.0f%%",
				v.Wifi, v.Bluetooth, v.Focus, v.Dark, v.Volume*100, v.Brightness*100))
		})
	})
}

// levelDemo is an overlay over a button raising its level.
func levelDemo(log func(string), start int, label, word string, overlay func(level func() float64)) {
	level := ui.NewSignal(start)
	desk(320, func() {
		overlay(func() float64 { return float64(level.Get()) / 10 })
		button.Outline(label, func() {
			level.Set(level.Peek() + 1)
			log(fmt.Sprintf("%s %d", word, level.Peek()*10))
		}).Disabled(func() bool { return level.Get() >= 10 })
	}).Style(s.Gap(12), s.Align(s.Center))
}

func demoDesktopVolumeHUD(log func(string)) {
	levelDemo(log, 6, "Volume up", "volume", func(level func() float64) { desktop.VolumeHUD(level, desktop.VolumeHUDOptions{}) })
}

func demoDesktopBrightnessHUD(log func(string)) {
	levelDemo(log, 4, "Brighter", "brightness", func(level func() float64) { desktop.BrightnessHUD(level, desktop.BrightnessHUDOptions{}) })
}

func demoDesktopBatteryItem(func(string)) {
	ui.Row().Style(s.Width(360), s.Gap(12)).Children(func() {
		desktop.BatteryItem(0.82, desktop.BatteryItemOptions{})
		desktop.BatteryItem(0.14, desktop.BatteryItemOptions{})
		desktop.BatteryItem(0.64, desktop.BatteryItemOptions{Charging: func() bool { return true }})
	})
}

func demoDesktopWifiItem(log func(string)) {
	current, before := ui.NewSignal("Kiln Studio"), "Kiln Studio"
	desk(360, func() {
		desktop.WifiItem([]desktop.Network{
			{ID: "Kiln Studio", Name: "Kiln Studio", Bars: 3, Secure: true}, {ID: "Kiln Guest", Name: "Kiln Guest", Bars: 2},
			{ID: "Riverbend Cafe", Name: "Riverbend Cafe", Bars: 1, Secure: true}, {ID: "Pottery Co-op", Name: "Pottery Co-op", Bars: 2, Secure: true},
		}, current, desktop.WifiItemOptions{}).OnChange(func() {
			if current.Peek() == before {
				log("menu open")
			} else {
				before = current.Peek()
				log("joined " + before)
			}
		})
	}).Style(s.Height(300))
}
