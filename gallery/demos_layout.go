package gallery

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var layoutEntries = []Entry{
	{1, "Stack", "layout", "Column gapped in theme units; its size animates.", demoStack},
	{2, "Inline", "layout", "Wrapping row; its size animates.", demoInline},
	{3, "Layers", "layout", "Layers on one box, each fading in.", demoLayers},
	{4, "Centered", "layout", "Centers content, which scales in.", demoCentered},
	{5, "Container", "layout", "Centered page column with a max width.", demoContainer},
	{6, "Section", "layout", "Muted heading, growing divider, body.", demoSection},
	{7, "Panel", "layout", "Bordered surface; its size animates.", demoPanel},
	{8, "Card", "layout", "Card surface that lifts on hover.", demoCard},
	{9, "Inset", "layout", "Recessed surface following the theme.", demoInset},
	{10, "Well", "layout", "Sunken box; content fades in.", demoWell},
	{11, "SplitPane", "layout", "Two resizable panes side by side.", demoSplitPane},
	{12, "SplitStack", "layout", "Two resizable panes stacked.", demoSplitStack},
	{13, "SidebarLayout", "layout", "Side column that springs open and closed.", demoSidebarLayout},
	{14, "HolyGrail", "layout", "Header, nav, main, aside and footer.", demoHolyGrail},
	{15, "AppFrame", "layout", "Top bar, content and status bar.", demoAppFrame},
	{16, "Masonry", "layout", "Items in the shortest of n columns.", demoMasonry},
	{17, "AutoGrid", "layout", "As many columns as a minimum width allows.", demoAutoGrid},
	{18, "Bento", "layout", "Grid of spanning tiles that lift.", demoBento},
	{19, "Cluster", "layout", "Wrapping items aligned start, center or end.", demoCluster},
	{20, "Columns", "layout", "Equal columns whose widths animate.", demoColumns},
	{21, "AspectBox", "layout", "Box held at a ratio.", demoAspectBox},
	{22, "Frame", "layout", "Clips content to the theme radius.", demoFrame},
	{23, "ScrollArea", "layout", "Scroll view with fading edge shadows.", demoScrollArea},
	{24, "Scroller", "layout", "Sideways scroll with paging arrows.", demoScroller},
	{25, "StickyHeader", "layout", "Header over a scroll; shadow once scrolled.", demoStickyHeader},
}

func init() { register(layoutEntries...) }

// layoutItem is a layout demo's item.
type layoutItem struct{ ID, Text string }

func layoutItemID(it layoutItem) string { return it.ID }

// upTo numbers a demo's items from 1; a number stays.
func upTo(n func() int) func() []int {
	return func() []int {
		all := make([]int, n())
		for i := range all {
			all[i] = i + 1
		}
		return all
	}
}

func sameNumber(i int) int { return i }

func demoStack(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("rows", 3, log)
		layout.Stack(2, func() {
			ui.For(upTo(n.Get), sameNumber, func(i int) { ui.Text(fmt.Sprintf("Row %d", i)) })
		})
	})
}

func demoInline(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("tags", 6, log)
		layout.Inline(2, func() {
			ui.For(upTo(n.Get), sameNumber, func(i int) { ui.Badge(fmt.Sprintf("Tag %d", i)) })
		})
	})
}

func demoLayers(log func(string)) {
	layers := []string{"backdrop", "caption"}
	layout.Layers(layers, func(id string) string { return id }, func(id string) {
		if id == "backdrop" {
			ui.Box().Style(s.Size(240, 120), s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface))
			return
		}
		ui.Text("Caption over the backdrop").Style(s.Padding(16))
	})
}

func demoCentered(log func(string)) {
	ui.Box().Style(s.Height(160)).Children(func() {
		layout.Centered(func() { ui.Text("In the middle").Style(s.FontWeight(s.Bold)) })
	})
}

func demoContainer(log func(string)) {
	wide := ui.NewSignal(false)
	narrow, broad := kit.Rem(20), kit.Rem(40)
	ui.Column().Children(func() {
		ui.Toggle(wide, "Wide").OnChange(func() { log(fmt.Sprintf("wide: %v", wide.Peek())) })
		layout.Container(layout.ContainerOptions{MaxWidth: func() float32 {
			if wide.Get() {
				return broad()
			}
			return narrow()
		}}, func() {
			ui.Text("Content keeps to the container's width, centered on the page.")
		}).Style(s.Background(s.Palette.Surface))
	})
}

func demoSection(log func(string)) {
	layout.Section("Notifications", func() {
		ui.Text("Choose what reaches you.")
		kit.Muted("The divider grows in as the section appears.")
	})
}

func demoPanel(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("lines", 1, log)
		layout.Panel(func() {
			ui.For(upTo(n.Get), sameNumber, func(i int) { ui.Text(fmt.Sprintf("Line %d", i)) })
		})
	})
}

func demoCard(log func(string)) {
	layout.Card(func() {
		ui.Text("Hover me").Style(s.FontWeight(s.Bold))
		kit.Muted("The card lifts 2 DIP.")
	}).Style(s.Width(220))
}

func demoInset(log func(string)) {
	layout.Inset(func() {
		ui.Text("Grouped settings")
		kit.Muted("Switch the theme to watch the surface ease over.")
	})
}

func demoWell(log func(string)) {
	layout.Well(func() { ui.Text("Sunken content") })
}

func demoSplitPane(log func(string)) {
	size := ui.NewSignal[float32](180)
	ui.Box().Style(s.Height(200)).Children(func() {
		layout.SplitPane(size, func() { tile("Files", 200) }, func() { tile("Editor", 200) }).
			OnChange(func() { log(fmt.Sprintf("width: %.0f", size.Peek())) })
	})
}

func demoSplitStack(log func(string)) {
	size := ui.NewSignal[float32](120)
	ui.Box().Style(s.Height(240)).Children(func() {
		layout.SplitStack(size, func() { tile("Editor", 240) }, func() { tile("Console", 240) }).
			OnChange(func() { log(fmt.Sprintf("height: %.0f", size.Peek())) })
	})
}

func demoSidebarLayout(log func(string)) {
	open := ui.NewSignal(true)
	ui.Box().Style(s.Height(220)).Children(func() {
		layout.SidebarLayout(open, func() {
			ui.Text("Inbox")
			ui.Text("Drafts")
		}, func() { ui.Text("Message list").Style(s.Padding(12)) }).
			OnChange(func() { log(fmt.Sprintf("open: %v", open.Peek())) })
	})
}

func demoHolyGrail(log func(string)) {
	aside := ui.NewSignal(true)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(aside, "Aside").OnChange(func() { log(fmt.Sprintf("aside: %v", aside.Peek())) })
		ui.Box().Style(s.Height(220)).Children(func() {
			layout.HolyGrail(func() layout.HolyGrailSlots {
				slots := layout.HolyGrailSlots{
					Header: func() { ui.Text("Header") }, Nav: func() { ui.Text("Nav") },
					Main: func() { ui.Text("Main") }, Footer: func() { ui.Text("Footer") },
				}
				if aside.Get() {
					slots.Aside = func() { ui.Text("Aside") }
				}
				return slots
			})
		})
	})
}

func demoAppFrame(log func(string)) {
	ui.Box().Style(s.Height(200), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
		layout.AppFrame(func() { ui.Text("Project").Style(s.FontWeight(s.Bold)) },
			func() { ui.Text("Content").Style(s.Padding(12)) },
			func() { kit.Muted("Ready") })
	})
}

func demoMasonry(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("items", 7, log)
		layout.Masonry(func() int { return 3 }, upTo(n.Get), sameNumber, func(i int) {
			tile(fmt.Sprintf("Item %d", i), float32(40+(i-1)%3*30))
		})
	})
}

func demoAutoGrid(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("cells", 8, log)
		layout.AutoGrid(120, upTo(n.Get), sameNumber, func(i int) { tile(fmt.Sprintf("Cell %d", i), 48) })
	})
}

func demoBento(log func(string)) {
	cell := func(text string) func() { return func() { ui.Text(text).Style(s.FontWeight(s.Bold)) } }
	layout.Bento(3, []layout.BentoTile{
		{ID: "analytics", Cols: 2, Content: cell("Analytics")}, {ID: "team", Rows: 2, Content: cell("Team")},
		{ID: "inbox", Content: cell("Inbox")}, {ID: "billing", Content: cell("Billing")},
	})
}

func demoCluster(log func(string)) {
	align := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Segmented(align, "Start", "Center", "End").OnChange(func() {
			log("align: " + []string{"start", "center", "end"}[align.Peek()])
		})
		layout.Cluster(func() s.Alignment {
			return []s.Alignment{s.Start, s.Center, s.End}[align.Get()]
		}, []layoutItem{
			{"design", "Design"}, {"code", "Code"}, {"review", "Review"}, {"ship", "Ship"}, {"measure", "Measure"},
		}, layoutItemID, func(it layoutItem) { ui.Badge(it.Text) })
	})
}

func demoColumns(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("columns", 3, log)
		shown := func() int { return max(n.Get(), 1) }
		layout.Columns(upTo(shown), sameNumber, func(i int) { tile(fmt.Sprintf("Column %d", i), 60) })
	})
}

func demoAspectBox(log func(string)) {
	wide := ui.NewSignal(true)
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		ui.Toggle(wide, "16:9").OnChange(func() { log(fmt.Sprintf("16:9: %v", wide.Peek())) })
		layout.AspectBox(func() float64 {
			if wide.Get() {
				return 16.0 / 9
			}
			return 1
		}, func() { tile("Video", 400) })
	})
}

func demoFrame(log func(string)) {
	layout.Frame(func() { ui.Box().Style(s.Size(240, 120), s.Background(s.Palette.Accent)) })
}

func demoScrollArea(log func(string)) {
	layout.ScrollArea(func() {
		for i := range 30 {
			ui.Text(fmt.Sprintf("Entry %d", i+1)).Style(s.Padding(4, 8))
		}
	}).Style(s.Height(180))
}

func demoScroller(log func(string)) {
	layout.Scroller(layout.ScrollerOptions{
		OnBack:    func() { log("back") },
		OnForward: func() { log("forward") },
	}, func() {
		for i := range 14 {
			ui.Column().Style(s.Size(110, 70)).Children(func() { tile(fmt.Sprintf("Card %d", i+1), 70) })
		}
	})
}

func demoStickyHeader(log func(string)) {
	layout.StickyHeader(func() { ui.Text("Contacts").Style(s.FontWeight(s.Bold)) }, func() {
		for i := range 30 {
			ui.Text(fmt.Sprintf("Person %d", i+1)).Style(s.Padding(4, 12))
		}
	}).Style(s.Height(200))
}
