package gallery

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/data"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dataEntries2 = []Entry{
	{684, "EmptyTable", "data", "An empty table with an action.", demoEmptyTable},
	{685, "LoadingTable", "data", "Sheen rows while loading.", demoLoadingTable},
	{686, "StatList", "data", "Label and value rows; values roll.", demoStatList},
	{687, "RankList", "data", "Ranked rows with growing bars.", demoRankList},
	{688, "TimelineList", "data", "Dated rows on a line.", demoTimelineList},
	{689, "LogList", "data", "Leveled lines that follow the end.", demoLogList},
	{690, "Feed", "data", "Cards arriving at the top.", demoFeed},
	{691, "MasterDetail", "data", "A list beside its detail.", demoMasterDetail},
	{692, "Kanban", "data", "Cards dragged between lanes.", demoKanban},
	{693, "AccordionList", "data", "One detail open at a time.", demoAccordionList},
	{694, "TagCloud", "data", "Words sized by weight.", demoTagCloud},
	{695, "DataCards", "data", "Records as cards in a grid.", demoDataCards},
	{696, "RecordView", "data", "One record in sections.", demoRecordView},
	{697, "AuditTrail", "data", "Who changed what, and when.", demoAuditTrail},
	{698, "VersionList", "data", "Versions to restore.", demoVersionList},
	{699, "CSVPreview", "data", "Parsed CSV with a header switch.", demoCSVPreview},
	{700, "ColumnMapper", "data", "Source columns mapped to fields.", demoColumnMapper},
	{701, "ExportMenu", "data", "Formats that copy the data.", demoExportMenu},
	{702, "TableToolbar", "data", "Search, filters, columns, density.", demoTableToolbar},
	{703, "DensitySwitch", "data", "Compact, default or roomy rows.", demoDensitySwitch},
	{704, "PinnedTable", "data", "A first column fixed while scrolling.", demoPinnedTable},
	{705, "TotalsRow", "data", "A footer of rolling sums.", demoTotalsRow},
	{706, "HeatTable", "data", "Cells tinted by value.", demoHeatTable},
	{707, "Matrix", "data", "Checks by row and column.", demoMatrix},
	{708, "Paginated", "data", "A table paged with cross-fades.", demoPaginated},
	{709, "DiffList", "data", "Added, removed and changed items.", demoDiffList},
	{710, "Inventory", "data", "Stock bars colored by level.", demoInventory},
}

func init() { register(dataEntries2...) }

func demoEmptyTable(log func(string)) {
	dataWide(520, 0, func() {
		data.EmptyTable("People", dataCols, "No people yet.", "Add person", func() { log("add person") }, data.EmptyTableOptions{Icon: "users"})
	})
}

func demoLoadingTable(func(string)) {
	dataWide(520, 0, func() { data.LoadingTable("People", dataCols, 4) })
}

func demoStatList(log func(string)) {
	visits := ui.NewSignal(int64(1280))
	dataWide(420, 12, func() {
		data.StatList("Today", func() []data.Stat {
			return []data.Stat{{ID: "visits", Label: "Visits", Value: visits.Get()}, {ID: "orders", Label: "Orders", Value: 42, Unit: "paid"}}
		})
		button.Outline("Add a visit", func() {
			visits.Set(visits.Peek() + 1)
			log(fmt.Sprintf("visits %d", visits.Peek()))
		})
	})
}

func demoRankList(func(string)) {
	dataWide(560, 0, func() {
		data.RankList("Top pages", []data.Ranked{{ID: "pricing", Label: "/pricing", Value: 4210}, {ID: "docs", Label: "/docs", Value: 3120},
			{ID: "blog", Label: "/blog", Value: 1800}, {ID: "about", Label: "/about", Value: 640}}, data.RankListOptions{})
	})
}

func demoTimelineList(func(string)) {
	dataWide(520, 0, func() {
		data.TimelineList("History", []data.Moment{{ID: "1", Date: "Mar 2", Title: "Founded", Text: "Two people in a garage."},
			{ID: "2", Date: "Jun 9", Title: "First release", Text: "Version 1.0 ships."}, {ID: "3", Date: "Oct 21", Title: "Ten thousand users"}})
	})
}

func demoLogList(log func(string)) {
	lines := ui.NewSignalFunc([]data.LogLine{{ID: "0", Level: data.LevelInfo, Time: "09:00:01", Text: "server started"},
		{ID: "1", Level: data.LevelDebug, Time: "09:00:02", Text: "cache warm"}}, nil)
	dataWide(560, 12, func() {
		data.LogList("Server log", lines, data.LogListOptions{Height: 220})
		button.Outline("Add a line", func() {
			n := len(lines.Peek())
			lines.Set(append(slices.Clone(lines.Peek()), data.LogLine{ID: fmt.Sprint(n), Level: data.Level(n % 4), Time: fmt.Sprintf("09:00:%02d", n+1), Text: fmt.Sprintf("event %d", n)}))
			log(fmt.Sprintf("%d lines", n+1))
		})
	})
}

func demoFeed(log func(string)) {
	posts := ui.NewSignalFunc([]data.Post{{ID: "1", Title: "Welcome", Text: "Your feed starts here."}}, nil)
	dataWide(480, 12, func() {
		button.Outline("New post", func() {
			n := len(posts.Peek()) + 1
			posts.Set(append([]data.Post{{ID: fmt.Sprint(n), Title: fmt.Sprintf("Post %d", n), Text: "Fresh from the server."}}, posts.Peek()...))
			log(fmt.Sprintf("%d posts", n))
		})
		data.Feed("News", posts)
	})
}

func demoMasterDetail(log func(string)) {
	chosen := ui.NewSignal("")
	names := []string{dataPeople[0][0], dataPeople[1][0], dataPeople[2][0]}
	dataWide(620, 0, func() {
		data.MasterDetail("People", names, chosen, func(name string) {
			ui.Text(name).Style(s.FontWeight(s.Bold))
			ui.Text(dataPeople[personAt(name)][1])
		}, data.MasterDetailOptions{}).OnChange(func() { log(fmt.Sprintf("chose %d", slices.Index(names, chosen.Peek()))) })
	})
}

func demoKanban(log func(string)) {
	lanes := ui.NewSignalFunc([]data.Lane{{ID: "todo", Title: "To do", Cards: []string{"Write brief", "Sketch logo"}},
		{ID: "doing", Title: "Doing", Cards: []string{"Build site"}}, {ID: "done", Title: "Done", Cards: []string{"Kickoff"}}}, nil)
	dataWide(760, 0, func() {
		data.Kanban("Launch", lanes).OnChange(func() {
			var counts []int
			for _, l := range lanes.Peek() {
				counts = append(counts, len(l.Cards))
			}
			log(fmt.Sprintf("lanes %v", counts))
		})
	})
}

func demoAccordionList(log func(string)) {
	open, titles := ui.NewSignal(""), []string{"Shipping", "Returns", "Support"}
	answers := []string{"Orders ship in two days.", "Returns are free for thirty days.", "Write to help@example.com."}
	dataWide(480, 0, func() {
		data.AccordionList("FAQ", titles, open, func(title string) { ui.Text(answers[slices.Index(titles, title)]) }).OnChange(func() {
			log(fmt.Sprintf("open %d", slices.Index(titles, open.Peek())))
		})
	})
}

func demoTagCloud(log func(string)) {
	chosen := ui.NewSignal("")
	var tags []data.Tag
	for _, t := range []data.Tag{{Text: "go", Weight: 40}, {Text: "rust", Weight: 22}, {Text: "wasm", Weight: 30}, {Text: "ui", Weight: 35}, {Text: "audio", Weight: 9}, {Text: "motion", Weight: 18}, {Text: "tests", Weight: 12}} {
		tags = append(tags, data.Tag{ID: t.Text, Text: t.Text, Weight: t.Weight})
	}
	dataWide(480, 0, func() {
		data.TagCloud("Topics", tags, chosen).OnChange(func() { log("chose " + chosen.Peek()) })
	})
}

func demoDataCards(log func(string)) {
	chosen := ui.NewSignal("")
	var entries []data.Entry
	for _, p := range dataPeople[:3] {
		entries = append(entries, data.Entry{ID: p[0], Title: p[0], Fields: []data.Pair{{Key: "Role", Value: p[1]}, {Key: "Age", Value: p[2]}}})
	}
	dataWide(720, 0, func() {
		data.DataCards("People", entries, chosen).OnChange(func() { log(fmt.Sprintf("chose %d", personAt(chosen.Peek()))) })
	})
}

func demoRecordView(func(string)) {
	dataWide(480, 0, func() {
		data.RecordView("Order 1042", []data.Section{
			{ID: "buyer", Title: "Buyer", Fields: []data.Pair{{Key: "Name", Value: "Ada Lovelace"}, {Key: "Email", Value: "ada@example.com"}}},
			{ID: "payment", Title: "Payment", Fields: []data.Pair{{Key: "Card", Value: "•••• 4242"}, {Key: "Total", Value: "$84.00"}}},
		})
	})
}

func demoDensitySwitch(log func(string)) {
	c, d := ui.Current(), ui.NewSignal(data.DensityDefault)
	pad := func() float32 { return d.Get().Pad(c.Theme()) }
	dataWide(420, 12, func() {
		data.DensitySwitch("Rows", d, data.DensitySwitchOptions{}).OnChange(func() { log(fmt.Sprintf("density %d", d.Peek())) })
		ui.Column().Style(s.Width(s.Fill), s.Gap(1), s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
			Dividers(s.Rule{Width: 1, Color: s.Palette.Border}).Children(func() {
			for _, p := range dataPeople[:3] {
				ui.Row().Style(s.Width(s.Fill), ui.Animate(&ui.Transition{Animation: ui.Snappy}), s.PaddingX(12), s.PaddingY(pad)).
					Children(func() { ui.Text(p[0]) })
			}
		})
	})
}

func demoPaginated(log func(string)) {
	page := ui.NewSignal(0)
	rows := make([]int, 5*len(dataPeople))
	for i := range rows {
		rows[i] = i
	}
	dataWide(520, 0, func() {
		data.Paginated("People", dataCols, rows, func(i int) int { return i }, func(i, col int) { personCell(dataPeople[i%len(dataPeople)], col) },
			page, data.PaginatedOptions{Size: 5}).OnChange(func() { log(fmt.Sprintf("page %d", page.Peek()+1)) })
	})
}
