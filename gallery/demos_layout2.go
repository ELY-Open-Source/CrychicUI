package gallery

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var layoutEntries2 = []Entry{
	{26, "Collapse", "layout", "Content whose height springs open and closed.", demoCollapse},
	{27, "Reveal", "layout", "Content rising in as it scrolls into view.", demoReveal},
	{28, "Divider", "layout", "Hairline, labeled or not, growing from center.", demoDivider},
	{29, "VDivider", "layout", "Vertical hairline growing from center.", demoVDivider},
	{30, "Gutter", "layout", "Room of n theme units; its size transitions.", demoGutter},
	{31, "Bar", "layout", "Row of start, center and end slots.", demoBar},
	{32, "PageHeader", "layout", "Title, subtitle and actions; the title slides in.", demoPageHeader},
	{33, "PageFooter", "layout", "Muted footer row that fades in.", demoPageFooter},
	{34, "Pane", "layout", "Titled pane that folds; its chevron turns.", demoPane},
	{35, "Dock", "layout", "Panel sliding in from an edge.", demoDock},
	{36, "Rail", "layout", "Icon column with a sliding indicator.", demoRail},
	{37, "Tiles", "layout", "Square tiles that lift on hover.", demoTiles},
	{38, "Showcase", "layout", "Centered stage; content scales in.", demoShowcase},
	{39, "Ratio", "layout", "Row split by weights that spring.", demoRatio},
	{40, "Responsive", "layout", "Row when wide, column when narrow.", demoResponsive},
	{41, "Breakpoint", "layout", "Slot for the window's size class.", demoBreakpoint},
	{42, "Stage", "layout", "Fixed-size content scaled to fit.", demoStage},
	{43, "Corner", "layout", "Content at a corner; it pops in.", demoCorner},
	{44, "Float", "layout", "Content at an offset that springs.", demoFloat},
	{45, "Shelf", "layout", "Titled sideways row with a see-all link.", demoShelf},
	{46, "Island", "layout", "Floating pill that morphs to its content.", demoIsland},
	{47, "Board", "layout", "Sideways columns that slide into place.", demoBoard},
	{48, "Ladder", "layout", "Rows alternating either side of a line.", demoLadder},
	{49, "Grouped", "layout", "Rows in one bordered group.", demoGrouped},
	{50, "Sheet", "layout", "Centered paper page that rises in.", demoSheet},
}

func init() { register(layoutEntries2...) }

func demoCollapse(log func(string)) {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(open, "Details").OnChange(func() { log(fmt.Sprintf("open: %v", open.Peek())) })
		layout.Collapse(open, func() { tile("Shipping in two days", 80) })
	})
}

func demoReveal(log func(string)) {
	ui.ScrollView().Style(s.Height(220)).Children(func() {
		ui.Column().Style(s.Gap(12), s.Padding(4)).Children(func() {
			for i := range 12 {
				layout.Reveal(func() { tile(fmt.Sprintf("Story %d", i+1), 60) })
			}
		})
	})
}

func demoDivider(log func(string)) {
	ui.Column().Style(s.Gap(16)).Children(func() {
		ui.Text("Sign in with email")
		layout.Divider(layout.DividerOptions{Label: func() string { return "or" }})
		ui.Text("Continue with a passkey")
		layout.Divider(layout.DividerOptions{})
	})
}

func demoVDivider(log func(string)) {
	ui.Row().Style(s.Height(32), s.Gap(12)).Children(func() {
		ui.Text("Edit")
		layout.VDivider()
		ui.Text("View")
		layout.VDivider()
		ui.Text("Help")
	})
}

func demoGutter(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("units", 4, log)
		ui.Row().Children(func() {
			tile("Left", 60)
			layout.Gutter(func() float64 { return float64(n.Get()) })
			tile("Right", 60)
		})
	})
}

func demoBar(log func(string)) {
	layout.Bar(func() { ui.Text("Back") }, func() { ui.Text("Inbox").Style(s.FontWeight(s.Bold)) }, func() {
		ui.Button("Edit").OnClick(func() { log("edit") })
	})
}

func demoPageHeader(log func(string)) {
	layout.PageHeader("Projects", layout.PageHeaderOptions{
		Subtitle: func() string { return "Everything your team is working on." },
		Actions: func() {
			ui.Button("New project").OnClick(func() { log("new project") })
		},
	})
}

func demoPageFooter(log func(string)) {
	layout.PageFooter(func() {
		ui.Text("© 2026 Crychic")
		ui.Text("Privacy")
		ui.Text("Terms")
	})
}

func demoPane(log func(string)) {
	open := ui.NewSignal(true)
	ui.Box().Children(func() {
		layout.Pane("Properties", open, func() {
			ui.Text("Width 320")
			ui.Text("Height 180")
		}).OnChange(func() { log(fmt.Sprintf("open: %v", open.Peek())) })
	})
}

func demoDock(log func(string)) {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(open, "Inspector").OnChange(func() { log(fmt.Sprintf("open: %v", open.Peek())) })
		ui.Box().Style(s.Height(220), s.Overflow(s.Clip)).Children(func() {
			tile("Canvas", 220)
			layout.Dock(func() layout.DockSide { return layout.DockRight }, open, func() { ui.Text("Inspector").Style(s.FontWeight(s.Bold)) })
		})
	})
}

func demoRail(log func(string)) {
	active := ui.NewSignal("home")
	items := []layout.RailItem{
		{ID: "home", Icon: "house", Label: "Home"}, {ID: "search", Icon: "search", Label: "Search"},
		{ID: "alerts", Icon: "bell", Label: "Alerts"}, {ID: "settings", Icon: "settings", Label: "Settings"},
	}
	ui.Box().Children(func() {
		layout.Rail(items, active).OnChange(func() {
			i := slices.IndexFunc(items, func(it layout.RailItem) bool { return it.ID == active.Peek() })
			log("active: " + items[i].Label)
		})
	})
}

func demoTiles(log func(string)) {
	layout.Tiles(96, upTo(func() int { return 8 }), sameNumber, func(i int) { ui.Text(fmt.Sprintf("App %d", i)) })
}

func demoShowcase(log func(string)) {
	layout.Showcase(func() {
		ui.Button("Featured").OnClick(func() { log("featured") })
	})
}

func demoRatio(log func(string)) {
	wide := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(wide, "Wide main").OnChange(func() { log(fmt.Sprintf("wide main: %v", wide.Peek())) })
		layout.Ratio(func() []float32 {
			if wide.Get() {
				return []float32{1, 3, 1}
			}
			return []float32{1, 1, 1}
		}, []layoutItem{{"nav", "Nav"}, {"main", "Main"}, {"aside", "Aside"}}, layoutItemID, func(it layoutItem) { tile(it.Text, 60) })
	})
}

func demoResponsive(log func(string)) {
	narrow := ui.NewSignal(false)
	width := ui.AnimateTo(func() float32 {
		if narrow.Get() {
			return 260
		}
		return 520
	}, ui.Snappy)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(narrow, "Narrow").OnChange(func() { log(fmt.Sprintf("narrow: %v", narrow.Peek())) })
		ui.Box().Style(s.Width(width.Get)).Children(func() {
			layout.Responsive(400, []layoutItem{{"one", "One"}, {"two", "Two"}, {"three", "Three"}}, layoutItemID,
				func(it layoutItem) { tile(it.Text, 50) })
		})
	})
}

func demoBreakpoint(log func(string)) {
	layout.Breakpoint(func() { tile("Compact window", 60) }, func() { tile("Regular window", 60) },
		func() { tile("Wide window", 60) })
}

func demoStage(log func(string)) {
	ui.Box().Style(s.Height(200)).Children(func() {
		layout.Stage(320, 240, func() { tile("320 × 240 slide", 240) })
	})
}

func demoCorner(log func(string)) {
	ui.Box().Style(s.Height(160)).Children(func() {
		tile("Photo", 160)
		layout.Corner(layout.CornerTopRight, func() { ui.Text("New").Style(s.FontWeight(s.Bold)) })
		layout.Corner(layout.CornerBottomLeft, func() { ui.Text("4 MB") })
	})
}

func demoFloat(log func(string)) {
	spot := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Move").OnClick(func() {
			spot.Set((spot.Peek() + 1) % 3)
			log(fmt.Sprintf("spot: %d", spot.Peek()))
		})
		ui.Box().Style(s.Height(140)).Children(func() {
			tile("Map", 140)
			layout.Float(func() float64 { return float64(40 + spot.Get()*120) }, func() float64 { return float64(20 + spot.Get()*30) },
				func() { ui.Text("Pin").Style(s.FontWeight(s.Bold)) })
		})
	})
}

func demoShelf(log func(string)) {
	layout.Shelf("Recently played", layout.ShelfOptions{OnAction: func() { log("see all") }}, func() {
		for i := range 10 {
			ui.Column().Style(s.Width(120)).Children(func() { tile(fmt.Sprintf("Album %d", i+1), 120) })
		}
	})
}

func demoIsland(log func(string)) {
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		n := counter("items", 1, log)
		layout.Island(func() {
			ui.For(upTo(n.Get), sameNumber, func(i int) { ui.Text(fmt.Sprintf("Task %d", i)) })
		})
	})
}

func demoBoard(log func(string)) {
	columns := []layoutItem{{"backlog", "Backlog"}, {"doing", "Doing"}, {"review", "Review"}, {"done", "Done"}}
	layout.Board(columns, layoutItemID, func(it layoutItem) {
		ui.Text(it.Text).Style(s.FontWeight(s.Bold))
		tile(it.Text+" card", 60)
	})
}

func demoLadder(log func(string)) {
	layout.Ladder([]layoutItem{
		{"founded", "2020 · Founded"}, {"first", "2021 · First release"},
		{"users", "2022 · Ten thousand users"}, {"second", "2023 · Version two"},
	}, layoutItemID, func(it layoutItem) { ui.Text(it.Text) })
}

func demoGrouped(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("rows", 3, log)
		layout.Grouped(upTo(n.Get), sameNumber, func(i int) { ui.Text(fmt.Sprintf("Setting %d", i)) })
	})
}

func demoSheet(log func(string)) {
	layout.Sheet(func() {
		ui.Text("Quarterly letter").Style(s.FontWeight(s.Bold))
		ui.Text("Dear shareholders, the quarter went well.")
	})
}
