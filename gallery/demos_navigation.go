package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/navigation"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var navigationEntries = []Entry{
	{556, "Navbar", "navigation", "Brand, links and actions.", demoNavbar},
	{557, "TopBar", "navigation", "Title with back and actions.", demoTopBar},
	{558, "SideNav", "navigation", "A column of destinations.", demoSideNav},
	{559, "CollapsibleNav", "navigation", "A side nav folding to icons.", demoCollapsibleNav},
	{560, "NavRail", "navigation", "Icons with labels under them.", demoNavRail},
	{561, "BottomTabs", "navigation", "Mobile tabs; the active bounces.", demoBottomTabs},
	{562, "UnderlineTabs", "navigation", "Tabs whose underline slides.", demoUnderlineTabs},
	{563, "PillTabs", "navigation", "Tabs whose pill slides.", demoPillTabs},
	{564, "VerticalTabs", "navigation", "Tabs in a column.", demoVerticalTabs},
	{565, "ClosableTabs", "navigation", "Tabs you close and add.", demoClosableTabs},
	{566, "ScrollTabs", "navigation", "Overflowing tabs with arrows.", demoScrollTabs},
	{567, "Crumbs", "navigation", "A path whose middle folds.", demoCrumbs},
	{568, "Pagination", "navigation", "Pages with gaps.", demoPagination},
	{569, "Pager", "navigation", "Page x of y.", demoPager},
	{570, "LoadMore", "navigation", "Items and a button for more.", demoLoadMore},
	{571, "InfiniteList", "navigation", "A list asking for more at its end.", demoInfiniteList},
	{572, "Steps", "navigation", "Numbered steps joined by lines.", demoSteps},
	{573, "TOC", "navigation", "Headings that follow the scroll.", demoTOC},
	{574, "AnchorNav", "navigation", "Links scrolling to sections.", demoAnchorNav},
	{575, "MegaMenu", "navigation", "A wide panel of grouped links.", demoMegaMenu},
	{576, "MenuStrip", "navigation", "A bar of menus.", demoMenuStrip},
	{577, "NavDropdown", "navigation", "A link with a submenu.", demoNavDropdown},
	{578, "Commander", "navigation", "A searchable command list.", demoCommander},
	{579, "NavTree", "navigation", "Nested links that expand.", demoNavTree},
	{580, "FileNav", "navigation", "A folder tree with file icons.", demoFileNav},
	{581, "AccordionNav", "navigation", "Groups opening one at a time.", demoAccordionNav},
	{582, "Drilldown", "navigation", "Menus sliding into submenus.", demoDrilldown},
	{583, "BackLink", "navigation", "An arrow and a label.", demoBackLink},
}

func init() { register(navigationEntries...) }

var (
	navDests = []navigation.NavItem{{ID: "home", Label: "Home", Icon: "house"}, {ID: "search", Label: "Search", Icon: "search"},
		{ID: "inbox", Label: "Inbox", Icon: "inbox"}, {ID: "settings", Label: "Settings", Icon: "settings"}}
	navGroups = []navigation.LinkGroup{{ID: "product", Title: "Product", Links: []string{"Features", "Pricing", "Changelog"}},
		{ID: "company", Title: "Company", Links: []string{"About", "Careers", "Press"}}, {ID: "help", Title: "Help", Links: []string{"Docs", "Support"}}}
	navSite = []navigation.Node{{Label: "Getting started", Children: []navigation.Node{{Label: "Install"}, {Label: "First app"}}},
		{Label: "Guides", Children: []navigation.Node{{Label: "Layout"}, {Label: "Motion", Children: []navigation.Node{{Label: "Springs"}}}}},
		{Label: "Changelog"}}
	navFiles = []navigation.Node{{Label: "src", Children: []navigation.Node{{Label: "main.go"}, {Label: "app.go"}}},
		{Label: "docs", Children: []navigation.Node{{Label: "README.md"}, {Label: "logo.svg"}}}, {Label: "LICENSE"}}
)

// navWide builds a demo in a column w wide.
func navWide(w float32, content func()) { ui.Column().Style(s.Width(w)).Children(content) }

// navLabel is the label of the item with id.
func navLabel(list []navigation.NavItem, id string) string {
	return list[slices.IndexFunc(list, func(n navigation.NavItem) bool { return n.ID == id })].Label
}

// navGroupAt is the place of group id, or -1.
func navGroupAt(id string) int {
	return slices.IndexFunc(navGroups, func(g navigation.LinkGroup) bool { return g.ID == id })
}

// navLinkAt is the place of a picked link.
func navLinkAt(group, link string) [2]int {
	g := navGroupAt(group)
	return [2]int{g, slices.Index(navGroups[g].Links, link)}
}

// navOpened writes a tree's open folders for the log.
func navOpened(open *ui.Set[string]) map[string]bool {
	out := map[string]bool{}
	for _, k := range open.PeekKeys() {
		out[k] = true
	}
	return out
}

func demoNavbar(log func(string)) {
	active := ui.NewSignal("Home")
	navWide(560, func() {
		navigation.Navbar("Crychic", []string{"Home", "Docs", "Blog"}, active, func() {
			button.Solid("Sign up", func() { log("sign up") })
		}).OnChange(func() { log(active.Peek()) })
	})
}

func demoTopBar(log func(string)) {
	deep := ui.NewSignal(true)
	title := func() string {
		if deep.Get() {
			return "Message"
		}
		return "Inbox"
	}
	navWide(420, func() {
		navigation.TopBar(title, navigation.TopBarOptions{OnBack: func() {
			deep.Set(!deep.Peek())
			log("back")
		}}, nil)
	})
}

func demoSideNav(log func(string)) {
	active := ui.NewSignal("home")
	navigation.SideNav("Main", navDests, active).OnChange(func() { log(navLabel(navDests, active.Peek())) })
}

func demoCollapsibleNav(log func(string)) {
	active, open := ui.NewSignal("home"), ui.NewSignal(true)
	navigation.CollapsibleNav("Main", navDests, active, open, navigation.CollapsibleNavOptions{}).
		OnChange(func() { log(fmt.Sprintf("%s, open %v", navLabel(navDests, active.Peek()), open.Peek())) })
}

func demoNavRail(log func(string)) {
	active := ui.NewSignal("home")
	navigation.NavRail("Main", navDests, active).OnChange(func() { log(navLabel(navDests, active.Peek())) })
}

func demoBottomTabs(log func(string)) {
	active := ui.NewSignal("home")
	navWide(380, func() {
		navigation.BottomTabs("Main", navDests, active).OnChange(func() { log(navLabel(navDests, active.Peek())) })
	})
}

var navTabs = []string{"Overview", "Activity", "Settings"}

func demoUnderlineTabs(log func(string)) {
	active := ui.NewSignal("Overview")
	navigation.UnderlineTabs("Sections", navTabs, active).OnChange(func() { log(active.Peek()) })
}

func demoPillTabs(log func(string)) {
	active := ui.NewSignal("Overview")
	navigation.PillTabs("Sections", navTabs, active).OnChange(func() { log(active.Peek()) })
}

func demoVerticalTabs(log func(string)) {
	active := ui.NewSignal("Overview")
	navigation.VerticalTabs("Sections", navTabs, active).OnChange(func() { log(active.Peek()) })
}

func demoClosableTabs(log func(string)) {
	files := ui.NewSignalFunc([]navigation.Tab{{ID: "main", Name: "main.go"}, {ID: "app", Name: "app.go"}, {ID: "readme", Name: "README.md"}}, slices.Equal)
	active := ui.NewSignal("main")
	navigation.ClosableTabs("Files", files, active, navigation.ClosableTabsOptions{}).OnChange(func() {
		now := files.Peek()
		at := max(0, slices.IndexFunc(now, func(f navigation.Tab) bool { return f.ID == active.Peek() }))
		log(fmt.Sprintf("%d tabs, active %d", len(now), at))
	})
}

func demoScrollTabs(log func(string)) {
	active := ui.NewSignal("Month 1")
	var names []string
	for m := range 12 {
		names = append(names, fmt.Sprintf("Month %d", m+1))
	}
	navWide(380, func() {
		navigation.ScrollTabs("Months", names, active, navigation.ScrollTabsOptions{
			OnBack:  func() { log("scrolled back") },
			OnForth: func() { log("scrolled forward") },
		}).OnChange(func() { log(active.Peek()) })
	})
}

func demoCrumbs(log func(string)) {
	var path []navigation.Crumb
	for _, name := range []string{"Home", "Work", "Projects", "Crychic", "Docs", "Readme"} {
		path = append(path, navigation.Crumb{ID: name, Label: name})
	}
	navigation.Crumbs("Path", path, log, navigation.CrumbsOptions{})
}

func demoPagination(log func(string)) {
	page := ui.NewSignal(6)
	navigation.Pagination("Results", page, 20, navigation.PaginationOptions{}).
		OnChange(func() { log(fmt.Sprintf("page %d", page.Peek())) })
}

func demoPager(log func(string)) {
	page := ui.NewSignal(1)
	navigation.Pager("Results", page, 8, navigation.PagerOptions{}).
		OnChange(func() { log(fmt.Sprintf("page %d", page.Peek())) })
}

// navUpTo lists the numbers from 1 to n.
func navUpTo(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i + 1
	}
	return out
}

func navNumber(n int) int { return n }

func demoLoadMore(log func(string)) {
	shown := ui.NewSignal(4)
	navWide(360, func() {
		navigation.LoadMore("Posts", shown, navUpTo(14), navNumber, func(n int) { ui.Text(fmt.Sprintf("Post %d", n)) },
			navigation.LoadMoreOptions{Step: 4}).OnChange(func() { log(fmt.Sprintf("%d shown", shown.Peek())) })
	})
}

func demoInfiniteList(log func(string)) {
	stories := ui.NewSignalFunc(navUpTo(12), slices.Equal)
	navWide(360, func() {
		navigation.InfiniteList("Feed", stories, navNumber, nil, func(n int) { ui.Text(fmt.Sprintf("Story %d", n)) }, func() {
			stories.Set(navUpTo(len(stories.Peek()) + 8))
			log(fmt.Sprintf("%d stories", len(stories.Peek())))
		}, navigation.InfiniteListOptions{}).Style(s.Height(200))
	})
}

func demoSteps(log func(string)) {
	current := ui.NewSignal("Address")
	navWide(480, func() {
		navigation.Steps("Checkout", []string{"Cart", "Address", "Payment", "Review"}, current).
			OnChange(func() { log(current.Peek()) })
	})
}

var navHeads = []string{"Introduction", "Install", "Usage", "Notes"}

// navSection is demo body text for one heading.
func navSection(string) {
	ui.Text("Each section holds a few lines of text, long enough to scroll past as you read on.").Style(s.MaxWidth(320))
	ui.Box().Style(s.Height(120), s.NoShrink(true))
}

func demoTOC(log func(string)) {
	navigation.TOC("Guide", navHeads, navSection, navigation.TOCOptions{}).Style(s.Size(560, 220)).
		OnChange(func() { log("jumped") })
}

func demoAnchorNav(log func(string)) {
	navigation.AnchorNav("Guide", navHeads, navSection).Style(s.Size(480, 220)).OnChange(func() { log("jumped") })
}

func demoMegaMenu(log func(string)) {
	pick, open := [2]int{-1, -1}, ui.NewSignal(false)
	navigation.MegaMenu("Explore", navGroups, func(g, l string) { pick = navLinkAt(g, l) }, open).
		OnChange(func() { log(fmt.Sprintf("open %v, picked %v", open.Peek(), pick)) })
}

func demoMenuStrip(log func(string)) {
	pick, open := [2]int{-1, -1}, ui.NewSignal("")
	navigation.MenuStrip("Menu", navGroups, func(g, l string) { pick = navLinkAt(g, l) }, open).
		OnChange(func() { log(fmt.Sprintf("open menu %d, picked %v", navGroupAt(open.Peek()), pick)) })
}

func demoNavDropdown(log func(string)) {
	links := []string{"Guides", "API", "Examples"}
	pick, open := -1, ui.NewSignal(false)
	navigation.NavDropdown("Docs", links, func(l string) { pick = slices.Index(links, l) }, open).
		OnChange(func() { log(fmt.Sprintf("open %v, picked %d", open.Peek(), pick)) })
}

func demoCommander(log func(string)) {
	commands := []string{"Open file", "Save file", "Save all", "Close tab", "Toggle sidebar", "Go to line"}
	navigation.Commander("Commands", commands, log, navigation.CommanderOptions{})
}

func demoNavTree(log func(string)) {
	chosen, open := ui.NewSignal(""), ui.NewSet[string]()
	navigation.NavTree("Docs", navSite, chosen, open).
		OnChange(func() { log(fmt.Sprintf("open %v, chosen %q", navOpened(open), chosen.Peek())) })
}

func demoFileNav(log func(string)) {
	chosen, open := ui.NewSignal(""), ui.NewSet[string]()
	navigation.FileNav("Files", navFiles, chosen, open).
		OnChange(func() { log(fmt.Sprintf("open %v, chosen %q", navOpened(open), chosen.Peek())) })
}

func demoAccordionNav(log func(string)) {
	pick, open := [2]int{-1, -1}, ui.NewSignal("product")
	tell := func() { log(fmt.Sprintf("open group %d, picked %v", navGroupAt(open.Peek()), pick)) }
	navigation.AccordionNav("Help", navGroups, func(g, l string) {
		pick = navLinkAt(g, l)
		tell()
	}, open).OnChange(tell)
}

func demoDrilldown(log func(string)) {
	chosen, trail := "", ui.NewSignalFunc([]string(nil), slices.Equal)
	tell := func() { log(fmt.Sprintf("at %q, chosen %q", strings.Join(trail.Peek(), "/"), chosen)) }
	navigation.Drilldown("Menu", navSite, func(path string) {
		chosen = path
		tell()
	}, trail, navigation.DrilldownOptions{}).OnChange(tell)
}

func demoBackLink(log func(string)) {
	navigation.BackLink("All posts", func() { log("back") })
}
