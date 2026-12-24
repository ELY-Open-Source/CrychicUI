package gallery

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/navigation"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var navigationEntries2 = []Entry{
	{584, "SkipLink", "navigation", "Shows on focus; jumps to content.", demoSkipLink},
	{585, "PagerDots", "navigation", "Dots for pages; the active widens.", demoPagerDots},
	{586, "PageIndicator", "navigation", "3 / 10 with arrows.", demoPageIndicator},
	{587, "ToTop", "navigation", "Appears past a scroll; scrolls up.", demoToTop},
	{588, "SectionSwitch", "navigation", "Segments over sliding sections.", demoSectionSwitch},
	{589, "WizardNav", "navigation", "Back, step dots, next.", demoWizardNav},
	{590, "IconToolbar", "navigation", "Grouped icon buttons.", demoIconToolbar},
	{591, "DockBar", "navigation", "A dock that magnifies by pointer.", demoDockBar},
	{592, "AppSwitcher", "navigation", "A grid of apps in a popover.", demoAppSwitcher},
	{593, "WorkspaceSwitcher", "navigation", "Workspaces with avatars.", demoWorkspaceSwitcher},
	{594, "AccountNav", "navigation", "An avatar opening a menu.", demoAccountNav},
	{595, "LanguageMenu", "navigation", "Languages with a check.", demoLanguageMenu},
	{596, "QuickLinks", "navigation", "Icon tiles that lift.", demoQuickLinks},
	{597, "FooterNav", "navigation", "Columns of links under titles.", demoFooterNav},
	{598, "Sitemap", "navigation", "A nested page list.", demoSitemap},
	{599, "FilterBar", "navigation", "Chips and a clear-all.", demoFilterBar},
	{600, "SortMenu", "navigation", "Sort key and direction.", demoSortMenu},
	{601, "ViewSwitch", "navigation", "List, grid, board.", demoViewSwitch},
	{602, "ZoomControl", "navigation", "Minus, percent, plus, fit.", demoZoomControl},
	{603, "RecentNav", "navigation", "Back and forward with recent pages.", demoRecentNav},
	{604, "KeyHints", "navigation", "Shortcut hints for the view.", demoKeyHints},
	{605, "RelatedNav", "navigation", "Related links after content.", demoRelatedNav},
	{606, "FloatingNav", "navigation", "A pill nav appearing on scroll.", demoFloatingNav},
	{607, "StepperNav", "navigation", "Vertical steps with details.", demoStepperNav},
	{608, "TabBarBadges", "navigation", "Tabs with rolling counts.", demoTabBarBadges},
	{609, "SegmentNav", "navigation", "Segments switching routes.", demoSegmentNav},
	{610, "RouterTabs", "navigation", "Tabs bound to a router.", demoRouterTabs},
}

func init() { register(navigationEntries2...) }

var (
	navApps = []navigation.NavItem{{ID: "mail", Label: "Mail", Icon: "mail"}, {ID: "calendar", Label: "Calendar", Icon: "calendar"},
		{ID: "files", Label: "Files", Icon: "folder"}, {ID: "notes", Label: "Notes", Icon: "notebook-pen"},
		{ID: "music", Label: "Music", Icon: "music"}, {ID: "photos", Label: "Photos", Icon: "image"}}
	navMail = []navigation.Page{{Name: "Inbox", Path: "/inbox"}, {Name: "Sent", Path: "/sent"}, {Name: "Drafts", Path: "/drafts"}}
)

// navLines fills a demo scroll.
func navLines() {
	for i := range 30 {
		ui.Text(fmt.Sprintf("Line %d of the story", i+1))
	}
}

// mailPages builds the demo routers' pages.
func mailPages(rt *ui.Route) {
	for _, p := range navMail {
		if rt.Match(p.Path) {
			rt.Title(p.Name)
			ui.Text(p.Name + " page").Style(s.Padding(16))
		}
	}
}

// opens logs a menu's open state and its pick.
func opens(log func(string), open *ui.Signal[bool], pick func() int) func() {
	return func() { log(fmt.Sprintf("open %v, picked %v", open.Peek(), pick())) }
}

// navAmong is the place of what at holds.
func navAmong(list []string, at *ui.Signal[string]) func() int {
	return func() int { return slices.Index(list, at.Peek()) }
}

func demoSkipLink(log func(string)) {
	var main ui.Element
	ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
		navigation.SkipLink("Skip to content", func() ui.Element { return main },
			navigation.SkipLinkOptions{OnSkip: func() { log("jumped to content") }})
		kit.Muted("Press Tab to show the link.")
		main = ui.Column().Focusable().Label("Content").Style(s.Padding(12)).Children(func() { ui.Text("Main content") })
	})
}

func demoPagerDots(log func(string)) {
	page := ui.NewSignal(0)
	navigation.PagerDots("Slides", page, 5, navigation.PagerDotsOptions{}).
		OnChange(func() { log(fmt.Sprintf("page %d", page.Peek()+1)) })
}

func demoPageIndicator(log func(string)) {
	page := ui.NewSignal(2)
	navigation.PageIndicator("Results", page, 10, navigation.PageIndicatorOptions{}).
		OnChange(func() { log(fmt.Sprintf("page %d", page.Peek()+1)) })
}

func demoToTop(log func(string)) {
	st := ui.NewScrollState()
	ui.Column().Style(s.Width(320), s.Gap(8)).Children(func() {
		ui.ScrollView().Style(s.Height(200)).TrackScroll(st).Label("Story").Children(navLines)
		ui.Row().Style(s.Width(s.Fill), s.Height(48), s.Justify(s.End)).Children(func() {
			navigation.ToTop("Back to top", st, navigation.ToTopOptions{After: 120, OnTop: func() { log("scrolled up") }})
		})
	})
}

func demoSectionSwitch(log func(string)) {
	active := ui.NewSignal("Day")
	navWide(360, func() {
		navigation.SectionSwitch("Range", []string{"Day", "Week", "Month"}, active, func(name string) {
			ui.Text(name + " view").Style(s.Padding(12))
		}).OnChange(func() { log(active.Peek()) })
	})
}

func demoWizardNav(log func(string)) {
	step := ui.NewSignal(0)
	navWide(420, func() {
		navigation.WizardNav("Setup", step, 4, navigation.WizardNavOptions{OnFinish: func() { log("finished") }}).
			OnChange(func() { log(fmt.Sprintf("step %d", step.Peek()+1)) })
	})
}

func demoIconToolbar(log func(string)) {
	groups := [][]navigation.NavItem{{{ID: "bold", Label: "Bold", Icon: "bold"}, {ID: "italic", Label: "Italic", Icon: "italic"},
		{ID: "underline", Label: "Underline", Icon: "underline"}},
		{{ID: "link", Label: "Link", Icon: "link"}, {ID: "image", Label: "Image", Icon: "image"}}}
	navigation.IconToolbar("Format", groups, func(id string) { log(navLabel(slices.Concat(groups...), id)) })
}

func demoDockBar(log func(string)) {
	opened := ui.NewSignal("")
	navWide(420, func() {
		navigation.DockBar("Dock", navApps, opened).OnChange(func() { log(navLabel(navApps, opened.Peek())) })
	})
}

func demoAppSwitcher(log func(string)) {
	app, open := ui.NewSignal(""), ui.NewSignal(false)
	navigation.AppSwitcher("Apps", navApps, app, open).OnChange(opens(log, open, func() int {
		return slices.IndexFunc(navApps, func(a navigation.NavItem) bool { return a.ID == app.Peek() })
	}))
}

func demoWorkspaceSwitcher(log func(string)) {
	spaces := []string{"Acme Labs", "Globex", "Initech"}
	space, open := ui.NewSignal(spaces[0]), ui.NewSignal(false)
	navigation.WorkspaceSwitcher("Workspace", spaces, space, open).OnChange(opens(log, open, navAmong(spaces, space)))
}

func demoAccountNav(log func(string)) {
	items := []string{"Profile", "Settings", "Sign out"}
	item, open := ui.NewSignal(""), ui.NewSignal(false)
	navigation.AccountNav("Ada Lovelace", nil, items, item.Set, open).OnChange(opens(log, open, navAmong(items, item)))
}

func demoLanguageMenu(log func(string)) {
	langs := []string{"English", "Deutsch", "Français", "Español"}
	lang, open := ui.NewSignal(langs[0]), ui.NewSignal(false)
	navigation.LanguageMenu("Language", langs, lang, open).OnChange(opens(log, open, navAmong(langs, lang)))
}

func demoQuickLinks(log func(string)) {
	navWide(420, func() {
		navigation.QuickLinks("Shortcuts", navApps, func(id string) { log(navLabel(navApps, id)) })
	})
}

func demoFooterNav(log func(string)) {
	navWide(560, func() {
		navigation.FooterNav("Footer", navGroups, func(_, link string) { log(link) })
	})
}

func demoSitemap(log func(string)) {
	picked := ui.NewSignal("")
	navigation.Sitemap("Pages", navSite, picked).OnChange(func() { log(picked.Peek()) })
}

func demoFilterBar(log func(string)) {
	sel := ui.NewSignalFunc([]string(nil), slices.Equal)
	navWide(480, func() {
		navigation.FilterBar("Status", []string{"Open", "In review", "Closed"}, sel, navigation.FilterBarOptions{}).
			OnChange(func() { log(fmt.Sprintf("filters %v", sel.Peek())) })
	})
}

func demoSortMenu(log func(string)) {
	keys := []string{"Name", "Date", "Size"}
	key, desc, open := ui.NewSignal(keys[0]), ui.NewSignal(false), ui.NewSignal(false)
	at := navAmong(keys, key)
	navigation.SortMenu("Sort", keys, key, desc, open, navigation.SortMenuOptions{}).
		OnChange(func() { log(fmt.Sprintf("open %v, key %d, descending %v", open.Peek(), at(), desc.Peek())) })
}

func demoViewSwitch(log func(string)) {
	view := ui.NewSignal("list")
	at := navAmong([]string{"list", "grid", "board"}, view)
	navigation.ViewSwitch("View", view, navigation.ViewSwitchOptions{}).OnChange(func() { log(fmt.Sprintf("view %d", at())) })
}

func demoZoomControl(log func(string)) {
	zoom := ui.NewSignal(1.0)
	navigation.ZoomControl("Zoom", zoom, navigation.ZoomControlOptions{}).
		OnChange(func() { log(fmt.Sprintf("zoom %.0f%%", zoom.Peek()*100)) })
}

func demoRecentNav(log func(string)) {
	r, open := ui.NewRouter("/inbox"), ui.NewSignal(false)
	ui.Column().Style(s.Width(420), s.Gap(8)).Children(func() {
		navigation.RecentNav("History", r, open, navigation.RecentNavOptions{}).
			OnChange(func() { log(fmt.Sprintf("open %v, at %s", open.Peek(), ui.Untrack(r.Path))) })
		ui.Row().Style(s.Gap(8)).Children(func() {
			for _, p := range navMail {
				button.Ghost("Open "+p.Name, func() {
					r.Push(p.Path)
					log("opened " + p.Path)
				})
			}
		})
		r.View(mailPages).Style(s.Height(60))
	})
}

func demoKeyHints(func(string)) {
	navigation.KeyHints("Shortcuts", []navigation.KeyHint{{Keys: []string{"Ctrl", "K"}, Label: "Search"},
		{Keys: []string{"J"}, Label: "Next"}, {Keys: []string{"K"}, Label: "Previous"}, {Keys: []string{"Esc"}, Label: "Close"}}).Style(s.Width(440))
}

func demoRelatedNav(log func(string)) {
	navigation.RelatedNav("Related", []string{"Install the CLI", "Your first window", "Deploy to the web"}, log)
}

func demoFloatingNav(log func(string)) {
	st, active := ui.NewScrollState(), ui.NewSignal("Intro")
	ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
		ui.Box().Style(s.Height(48), s.Width(s.Fill)).Children(func() {
			navigation.FloatingNav("Sections", []string{"Intro", "Usage", "API"}, active, st, navigation.FloatingNavOptions{After: 80}).
				OnChange(func() { log(active.Peek()) })
		})
		ui.ScrollView().Style(s.Height(200)).TrackScroll(st).Label("Story").Children(navLines)
	})
}

func demoStepperNav(log func(string)) {
	current := ui.NewSignal("Plan")
	steps := []navigation.Step{{ID: "Account", Title: "Account", Detail: "Name and email"}, {ID: "Plan", Title: "Plan", Detail: "Pick a plan"},
		{ID: "Payment", Title: "Payment", Detail: "Add a card"}, {ID: "Done", Title: "Done", Detail: "Start using it"}}
	navigation.StepperNav("Signup", steps, current).OnChange(func() { log(current.Peek()) })
}

func demoTabBarBadges(log func(string)) {
	active, counts := ui.NewSignal("All"), ui.NewSignalFunc([]int{4, 12, 0}, slices.Equal)
	ui.Column().Style(s.Gap(12)).Children(func() {
		navigation.TabBarBadges("Inbox", []string{"All", "Mentions", "Archived"}, counts, active).OnChange(func() { log(active.Peek()) })
		button.Ghost("New mention", func() {
			now := slices.Clone(counts.Peek())
			now[1]++
			counts.Set(now)
			log(fmt.Sprintf("mentions %d", now[1]))
		})
	})
}

func demoSegmentNav(log func(string)) {
	r := ui.NewRouter("/inbox")
	ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
		navigation.SegmentNav("Mail", r, navMail).OnChange(func() { log(ui.Untrack(r.Path)) })
		r.View(mailPages).Style(s.Height(60))
	})
}

func demoRouterTabs(log func(string)) {
	r := ui.NewRouter("/inbox")
	navWide(400, func() {
		navigation.RouterTabs("Mail", r, navMail, mailPages).OnChange(func() { log(ui.Untrack(r.Path)) })
	})
}
