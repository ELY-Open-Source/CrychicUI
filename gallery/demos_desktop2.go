package gallery

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/desktop"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var desktopEntries2 = []Entry{
	{ID: 1471, Name: "ClockItem", Category: "desktop", Summary: "Menu bar clock.", Demo: demoDesktopClockItem},
	{ID: 1472, Name: "InspectorPane", Category: "desktop", Summary: "Inspector with sections.", Demo: demoDesktopInspectorPane},
	{ID: 1473, Name: "UnifiedToolbar", Category: "desktop", Summary: "Toolbar with title and search.", Demo: demoDesktopUnifiedToolbar},
	{ID: 1474, Name: "SourceList", Category: "desktop", Summary: "Sidebar source list; cue Select.", Demo: demoDesktopSourceList},
	{ID: 1475, Name: "Preferences", Category: "desktop", Summary: "Preferences window with tabs; cue Select.", Demo: demoDesktopPreferences},
	{ID: 1476, Name: "About", Category: "desktop", Summary: "About window.", Demo: demoDesktopAbout},
	{ID: 1477, Name: "ProgressWindow", Category: "desktop", Summary: "Task progress window.", Demo: demoDesktopProgressWindow},
	{ID: 1478, Name: "UpdatePrompt", Category: "desktop", Summary: "Update available with install; cue Success.", Demo: demoDesktopUpdatePrompt},
	{ID: 1479, Name: "PermissionPrompt", Category: "desktop", Summary: "Allow access prompt; cue Tap.", Demo: demoDesktopPermissionPrompt},
	{ID: 1480, Name: "TrayMenu", Category: "desktop", Summary: "Tray menu; cue Open.", Demo: demoDesktopTrayMenu},
	{ID: 1481, Name: "Spaces", Category: "desktop", Summary: "Workspace dots; cue Select.", Demo: demoDesktopSpaces},
	{ID: 1482, Name: "SnapLayouts", Category: "desktop", Summary: "Layout chooser; cue Select.", Demo: demoDesktopSnapLayouts},
	{ID: 1483, Name: "TaskManager", Category: "desktop", Summary: "Processes with CPU.", Demo: demoDesktopTaskManager},
	{ID: 1484, Name: "TerminalWindow", Category: "desktop", Summary: "Terminal in a window frame.", Demo: demoDesktopTerminalWindow},
	{ID: 1485, Name: "LockScreen", Category: "desktop", Summary: "Clock and unlock; cue Success.", Demo: demoDesktopLockScreen},
}

func init() { register(desktopEntries2...) }

func demoDesktopClockItem(func(string)) {
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(2, 8)).
		Style(s.Width(480), s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(kit.Radius(1))).
		Children(func() {
			ui.Text("Glaze").Style(s.FontSize(kit.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1))
			desktop.BatteryItem(0.82, desktop.BatteryItemOptions{})
			desktop.ClockItem(desktop.ClockItemOptions{})
		})
}

func demoDesktopInspectorPane(log func(string)) {
	row := func(label, value string) desktop.InspectorRow {
		return desktop.InspectorRow{ID: label, Label: label, Value: value}
	}
	desk(320, func() {
		desktop.InspectorPane([]desktop.InspectorSection{
			{ID: "booking", Title: "Booking", Rows: []desktop.InspectorRow{row("Kiln", "Kiln 2"), row("Cone", "6"), row("Shelves", "2 of 6")}},
			{ID: "firing", Title: "Firing", Rows: []desktop.InspectorRow{row("Start", "Fri 08:00"), row("Peak", "2232°F"), row("Hold", "10 min")}},
			{ID: "member", Title: "Member", Rows: []desktop.InspectorRow{row("Name", "Maya Chen"), row("Plan", "Studio")}},
		}).OnChange(func() { log("section toggled") })
	})
}

func demoDesktopUnifiedToolbar(log func(string)) {
	query := ui.NewSignal("")
	desk(520, func() {
		desktop.UnifiedToolbar("Kiln calendar", query, func() { log("back") }, func() { log("forward") },
			desktop.UnifiedToolbarOptions{Subtitle: func() string { return "Week of Oct 26" }}).
			OnChange(func() { log(fmt.Sprintf("query %d runes", utf8.RuneCountInString(query.Peek()))) })
	})
}

func demoDesktopSourceList(log func(string)) {
	current := ui.NewSignal("Today")
	item := func(name, icon string, count int) desktop.SourceItem {
		return desktop.SourceItem{ID: name, Name: name, Icon: icon, Count: count}
	}
	desk(320, func() {
		desktop.SourceList([]desktop.SourceGroup{
			{ID: "library", Title: "Library", Items: []desktop.SourceItem{item("All bookings", "calendar", 24), item("Today", "sun", 3), item("Waitlist", "clock", 5)}},
			{ID: "kilns", Title: "Kilns", Items: []desktop.SourceItem{item("Kiln 1", "flame", 0), item("Kiln 2", "flame", 2), item("Raku pit", "flame", 0)}},
		}, current).OnChange(func() { log("source " + current.Peek()) })
	})
}

func demoDesktopPreferences(log func(string)) {
	tabs := []desktop.PrefTab{{ID: "general", Name: "General", Icon: "settings-2"}, {ID: "accounts", Name: "Accounts", Icon: "user"},
		{ID: "notifications", Name: "Notifications", Icon: "bell"}, {ID: "kilns", Name: "Kilns", Icon: "flame"}}
	panes := map[string][2]string{"general": {"Language", "English"}, "accounts": {"Studio", "Riverbend Clay Co."},
		"notifications": {"Email digests", "Daily at 7:00"}, "kilns": {"Default cone", "6"}}
	picked := ui.NewSignal(tabs[0].ID)
	desk(480, func() {
		desktop.Preferences(tabs, picked, func(tab string) {
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				ui.Text(panes[tab][0]).Style(s.FontSize(kit.Rem(0.84)), s.TextColor(s.Palette.TextMuted), s.Grow(1))
				ui.Text(panes[tab][1]).Style(s.FontSize(kit.Rem(0.84)), s.FontWeight(s.Bold))
			})
		}).OnChange(func() {
			at := slices.IndexFunc(tabs, func(t desktop.PrefTab) bool { return t.ID == picked.Peek() })
			log(fmt.Sprintf("pane %d", at))
		})
	})
}

func demoDesktopAbout(func(string)) {
	desk(360, func() {
		desktop.About("Glaze", desktop.AboutOptions{Icon: "flame", Version: "3.2.0 (412)",
			Credits: "Made in Portland by the Glaze team.", Copyright: "© 2026 Glaze Studio Software"})
	})
}

func demoDesktopProgressWindow(log func(string)) {
	done := ui.NewSignal(12)
	desk(420, func() {
		desktop.ProgressWindow("Exporting firing logs", func() float64 { return float64(done.Get()) }, 40, func() { log("closed") },
			desktop.ProgressWindowOptions{Detail: func() string { return "Kiln 2 · October 2026" }})
		button.Outline("Export 4 more", func() {
			done.Set(min(40, done.Peek()+4))
			log(fmt.Sprintf("done %d", done.Peek()))
		}).Disabled(func() bool { return done.Get() >= 40 })
	}).Style(s.Gap(12))
}

func demoDesktopUpdatePrompt(log func(string)) {
	desk(420, func() {
		desktop.UpdatePrompt("Glaze", "3.3.0", []string{
			"Waitlists fill a seat when someone cancels.", "Kiln calendar loads twice as fast.", "Shelf maps print on one page.",
		}, func() { log("install") }, func() { log("later") }, desktop.UpdatePromptOptions{Icon: "flame"})
	})
}

func demoDesktopPermissionPrompt(log func(string)) {
	access := ui.NewSignal(desktop.Undecided)
	desk(380, func() {
		desktop.PermissionPrompt("Glaze", "camera", access, desktop.PermissionPromptOptions{Icon: "camera",
			Text: "Scan shelf tags to log which piece sits where."}).OnChange(func() { log(fmt.Sprintf("access %d", access.Peek())) })
	})
}

func demoDesktopTrayMenu(log func(string)) {
	chosen := ui.NewSignal("")
	item := func(label, icon, shortcut string) desktop.TrayItem {
		return desktop.TrayItem{ID: label, Label: label, Icon: icon, Shortcut: shortcut}
	}
	desk(360, func() {
		desktop.TrayMenu([]desktop.TrayItem{item("Open Glaze", "flame", ""), item("Today's firings", "calendar", "⌘T"),
			item("Pause sync", "pause", ""), item("Quit Glaze", "power", "⌘Q")},
			chosen, desktop.TrayMenuOptions{Label: "Glaze", Icon: "flame"}).OnChange(logChoice(log, chosen))
	}).Style(s.Height(260))
}

func demoDesktopSpaces(log func(string)) {
	names := []string{"Studio", "Bookkeeping", "Personal"}
	current := ui.NewSignal(names[0])
	desk(360, func() {
		desktop.Spaces(names, current).OnChange(func() { log(fmt.Sprintf("space %d", slices.Index(names, current.Peek()))) })
	}).Style(s.Align(s.Start))
}

func demoDesktopSnapLayouts(log func(string)) {
	picked := ui.NewSignal(desktop.Snap{Layout: -1})
	desk(360, func() {
		desktop.SnapLayouts(picked, desktop.SnapLayoutsOptions{}).
			OnChange(func() { log(fmt.Sprintf("snap %d %d", picked.Peek().Layout, picked.Peek().Zone)) })
	}).Style(s.Align(s.Start))
}

func demoDesktopTaskManager(func(string)) {
	desk(480, func() {
		desktop.TaskManager([]desktop.Process{
			{ID: "glaze", Name: "Glaze", Icon: "flame", CPU: 18.4, Memory: 412 << 20},
			{ID: "sync", Name: "Kiln sync", Icon: "refresh-cw", CPU: 4.2, Memory: 96 << 20},
			{ID: "browser", Name: "Browser", Icon: "globe", CPU: 31.0, Memory: 1310 << 20},
			{ID: "photos", Name: "Photos", Icon: "image", CPU: 2.1, Memory: 640 << 20},
			{ID: "mail", Name: "Mail", Icon: "mail", CPU: 0.8, Memory: 220 << 20},
		}, desktop.TaskManagerOptions{})
	})
}

func demoDesktopTerminalWindow(func(string)) {
	desk(480, func() {
		desktop.TerminalWindow("glaze-cli — zsh", []string{
			"$ glaze login", "Signed in as maya@riverbend.studio",
			"$ glaze book kiln-2 --cone 6", "Booked kiln 2: 2 shelves, Fri Oct 30 at 08:00",
		}, desktop.TerminalWindowOptions{})
	})
}

func demoDesktopLockScreen(log func(string)) {
	password, unlocked := ui.NewSignal(""), ui.NewSignal(false)
	tries, before := 0, 0
	check := func(typed string) bool {
		tries++
		return typed == "glaze"
	}
	desk(420, func() {
		desktop.LockScreen("Maya Chen", password, check, unlocked, desktop.LockScreenOptions{}).OnChange(func() {
			switch {
			case unlocked.Peek():
				log("unlocked")
			case tries != before:
				before = tries
				log(fmt.Sprintf("attempt %d refused", tries))
			default:
				log(fmt.Sprintf("password %d runes", utf8.RuneCountInString(password.Peek())))
			}
		})
	})
}
