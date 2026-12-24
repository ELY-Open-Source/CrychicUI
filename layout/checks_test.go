package layout

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRejectsBadNumbers(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	signal := func(v float32) *ui.Signal[float32] { return ui.NewSignal(v) }
	most := func(v float32) ContainerOptions { return ContainerOptions{MaxWidth: func() float32 { return v }} }
	empty, one := []string{}, []string{"a"}
	const (
		stack      = "layout: Stack gap must be finite and non-negative"
		inline     = "layout: Inline gap must be finite and non-negative"
		container  = "layout: Container MaxWidth must be finite and non-negative"
		aspect     = "layout: AspectBox ratio must be finite and positive"
		grid       = "layout: AutoGrid minWidth must be finite and positive"
		gutter     = "layout: Gutter n must be finite and non-negative"
		tiles      = "layout: Tiles size must be finite and positive"
		ratio      = "layout: Ratio weights must be finite and non-negative"
		responsive = "layout: Responsive minWidth must be finite and positive"
		stage      = "layout: Stage size must be finite and positive"
		float      = "layout: Float offset must be finite"
	)
	for _, tc := range []struct {
		want string
		view func()
	}{
		{stack, func() { Stack(-1, none) }},
		{stack, func() { Stack(nan, none) }},
		{inline, func() { Inline(inf, none) }},
		{container, func() { Container(most(nan), none) }},
		{container, func() { Container(most(inf), none) }},
		{aspect, func() { AspectBox(nan, none) }},
		{aspect, func() { AspectBox(inf, none) }},
		{grid, func() { AutoGrid(nan, empty, same[string], label) }},
		{grid, func() { AutoGrid(inf, empty, same[string], label) }},
		{badSize, func() { SplitPane(signal(nan), none, none) }},
		{badSize, func() { SplitPane(signal(-1), none, none) }},
		{"layout: SplitStack needs a finite, non-negative size", func() { SplitStack(signal(inf), none, none) }},
		{"layout: SplitStack needs a finite, non-negative size", func() { SplitStack(signal(-1), none, none) }},
		{gutter, func() { Gutter(-1) }},
		{gutter, func() { Gutter(nan) }},
		{tiles, func() { Tiles(0, empty, same[string], label) }},
		{tiles, func() { Tiles(inf, empty, same[string], label) }},
		{"layout: Ratio needs one weight per item", func() { Ratio([]float32{1}, empty, same[string], label) }},
		{ratio, func() { Ratio([]float32{-1}, one, same[string], label) }},
		{ratio, func() { Ratio([]float32{nan}, one, same[string], label) }},
		{"layout: Ratio weights sum to zero", func() { Ratio([]float32{0}, one, same[string], label) }},
		{responsive, func() { Responsive(0, empty, same[string], label) }},
		{responsive, func() { Responsive(inf, empty, same[string], label) }},
		{stage, func() { Stage(0, 10, none) }},
		{stage, func() { Stage(10, nan, none) }},
		{float, func() { Float(nan, 0, none) }},
		{float, func() { Float(0, inf, none) }},
	} {
		rejects(t, tc.want, tc.view)
	}
}

func TestLayoutValidation(t *testing.T) {
	items := []RailItem{{ID: "home", Icon: "house", Label: "Home"}}
	const rail = "layout: Rail needs items and an active index in range"
	rejects(t, "layout: Pane needs open", func() { Pane("Pane", nil, none) })
	rejects(t, "layout: SidebarLayout needs open", func() { SidebarLayout(nil, none, none) })
	rejects(t, rail, func() { Rail(nil, ui.NewSignal("home")) })
	rejects(t, rail, func() { Rail(items, nil) })
	rejects(t, rail, func() { Rail(items, ui.NewSignal("gone")) })
	rejects(t, "layout: Dock side out of range", func() { Dock(func() DockSide { return 9 }, true, none) })
	rejects(t, "layout: Corner spot out of range", func() { Corner(CornerSpot(9), none) })
}

func TestRejectsNil(t *testing.T) {
	var (
		title  func() string
		number func() float64
		flag   func() bool
		list   func() []string
	)
	on, rows := ui.NewSignal(true), []string{"a"}
	key, one, left := same[string], func() int { return 1 }, func() DockSide { return DockLeft }
	for _, tc := range []struct {
		part string
		view func()
	}{
		{"Stack requires non-nil gap", func() { Stack(number, none) }},
		{"Stack requires non-nil content", func() { Stack(1, nil) }},
		{"Inline requires non-nil gap", func() { Inline(number, none) }},
		{"Inline requires non-nil content", func() { Inline(1, nil) }},
		{"Layers requires non-nil layers", func() { Layers(list, key, label) }},
		{"Layers requires non-nil layer", func() { Layers(rows, key, nil) }},
		{"Centered requires non-nil content", func() { Centered(nil) }},
		{"Container requires non-nil content", func() { Container(ContainerOptions{}, nil) }},
		{"Section requires non-nil title", func() { Section(title, none) }},
		{`Section "Title" requires non-nil content`, func() { Section("Title", nil) }},
		{"Panel requires non-nil content", func() { Panel(nil) }},
		{"Card requires non-nil content", func() { Card(nil) }},
		{"Inset requires non-nil content", func() { Inset(nil) }},
		{"Well requires non-nil content", func() { Well(nil) }},
		{"Frame requires non-nil content", func() { Frame(nil) }},
		{"AspectBox requires non-nil ratio", func() { AspectBox(number, none) }},
		{"AspectBox requires non-nil content", func() { AspectBox(1, nil) }},
		{"AppFrame requires non-nil top", func() { AppFrame(nil, none, none) }},
		{"AppFrame requires non-nil content", func() { AppFrame(none, nil, none) }},
		{"AppFrame requires non-nil status", func() { AppFrame(none, none, nil) }},
		{"HolyGrail requires non-nil slots", func() { HolyGrail(nil) }},
		{"AutoGrid requires non-nil minWidth", func() { AutoGrid(number, rows, key, label) }},
		{"AutoGrid requires non-nil items", func() { AutoGrid(1, list, key, label) }},
		{"AutoGrid requires non-nil item", func() { AutoGrid(1, rows, key, nil) }},
		{"Bento requires non-nil tile content", func() { Bento(1, []BentoTile{{ID: "a"}}) }},
		{"Cluster requires non-nil align", func() { Cluster((func() s.Alignment)(nil), rows, key, label) }},
		{"Cluster requires non-nil items", func() { Cluster(s.Start, list, key, label) }},
		{"Cluster requires non-nil item", func() { Cluster(s.Start, rows, key, nil) }},
		{"Columns requires non-nil items", func() { Columns(list, key, label) }},
		{"Columns requires non-nil item", func() { Columns(rows, key, nil) }},
		{"Masonry requires non-nil columns", func() { Masonry(nil, rows, key, label) }},
		{"Masonry requires non-nil items", func() { Masonry(one, list, key, label) }},
		{"Masonry requires non-nil item", func() { Masonry(one, rows, key, nil) }},
		{"ScrollArea requires non-nil content", func() { ScrollArea(nil) }},
		{"Scroller requires non-nil content", func() { Scroller(ScrollerOptions{}, nil) }},
		{"StickyHeader requires non-nil header", func() { StickyHeader(nil, none) }},
		{"StickyHeader requires non-nil content", func() { StickyHeader(none, nil) }},
		{"Collapse requires non-nil open", func() { Collapse(flag, none) }},
		{"Collapse requires non-nil content", func() { Collapse(true, nil) }},
		{"Reveal requires non-nil content", func() { Reveal(nil) }},
		{"Gutter requires non-nil n", func() { Gutter(number) }},
		{"PageHeader requires non-nil title", func() { PageHeader(title, PageHeaderOptions{}) }},
		{"PageFooter requires non-nil content", func() { PageFooter(nil) }},
		{"Pane requires non-nil title", func() { Pane(title, on, none) }},
		{`Pane "Pane" requires non-nil content`, func() { Pane("Pane", on, nil) }},
		{"Dock requires non-nil side", func() { Dock(nil, true, none) }},
		{"Dock requires non-nil open", func() { Dock(left, flag, none) }},
		{"Dock requires non-nil content", func() { Dock(left, true, nil) }},
		{"Tiles requires non-nil items", func() { Tiles(1, list, key, label) }},
		{"Tiles requires non-nil item", func() { Tiles(1, rows, key, nil) }},
		{"Showcase requires non-nil content", func() { Showcase(nil) }},
		{"Ratio requires non-nil weights", func() { Ratio((func() []float32)(nil), rows, key, label) }},
		{"Ratio requires non-nil item", func() { Ratio([]float32{1}, rows, key, nil) }},
		{"Responsive requires non-nil minWidth", func() { Responsive(number, rows, key, label) }},
		{"Responsive requires non-nil items", func() { Responsive(1, list, key, label) }},
		{"Responsive requires non-nil item", func() { Responsive(1, rows, key, nil) }},
		{"Breakpoint requires non-nil compact", func() { Breakpoint(nil, none, none) }},
		{"Breakpoint requires non-nil regular", func() { Breakpoint(none, nil, none) }},
		{"Breakpoint requires non-nil wide", func() { Breakpoint(none, none, nil) }},
		{"Stage requires non-nil w", func() { Stage(number, 1, none) }},
		{"Stage requires non-nil h", func() { Stage(1, number, none) }},
		{"Stage requires non-nil content", func() { Stage(1, 1, nil) }},
		{"Corner requires non-nil content", func() { Corner(CornerTopLeft, nil) }},
		{"Float requires non-nil x", func() { Float(number, 0, none) }},
		{"Float requires non-nil y", func() { Float(0, number, none) }},
		{"Float requires non-nil content", func() { Float(0, 0, nil) }},
		{"Shelf requires non-nil title", func() { Shelf(title, ShelfOptions{}, none) }},
		{`Shelf "Shelf" requires non-nil content`, func() { Shelf("Shelf", ShelfOptions{}, nil) }},
		{"Island requires non-nil content", func() { Island(nil) }},
		{"Board requires non-nil columns", func() { Board(list, key, label) }},
		{"Board requires non-nil column", func() { Board(rows, key, nil) }},
		{"Ladder requires non-nil rows", func() { Ladder(list, key, label) }},
		{"Ladder requires non-nil row", func() { Ladder(rows, key, nil) }},
		{"Grouped requires non-nil rows", func() { Grouped(list, key, label) }},
		{"Grouped requires non-nil row", func() { Grouped(rows, key, nil) }},
		{"Sheet requires non-nil content", func() { Sheet(nil) }},
		{"SidebarLayout requires non-nil side", func() { SidebarLayout(on, nil, none) }},
		{"SidebarLayout requires non-nil main", func() { SidebarLayout(on, none, nil) }},
	} {
		rejects(t, "layout: "+tc.part, tc.view)
	}
}

func TestRejectsTwinAndNilKeys(t *testing.T) {
	twins := []string{"a", "a"}
	lists := map[string]func(key func(string) string){
		"Layers":     func(key func(string) string) { Layers(twins, key, label) },
		"AutoGrid":   func(key func(string) string) { AutoGrid(10, twins, key, label) },
		"Cluster":    func(key func(string) string) { Cluster(s.Start, twins, key, label) },
		"Columns":    func(key func(string) string) { Columns(twins, key, label) },
		"Masonry":    func(key func(string) string) { Masonry(func() int { return 1 }, twins, key, label) },
		"Tiles":      func(key func(string) string) { Tiles(10, twins, key, label) },
		"Ratio":      func(key func(string) string) { Ratio([]float32{1, 1}, twins, key, label) },
		"Responsive": func(key func(string) string) { Responsive(10, twins, key, label) },
		"Board":      func(key func(string) string) { Board(twins, key, label) },
		"Ladder":     func(key func(string) string) { Ladder(twins, key, label) },
		"Grouped":    func(key func(string) string) { Grouped(twins, key, label) },
	}
	for name, view := range lists {
		rejects(t, "layout: "+name+" duplicate key a (keys must be unique)", func() { view(same[string]) })
		rejects(t, "layout: "+name+" requires non-nil key", func() { view(nil) })
	}
	rejects(t, "layout: Bento duplicate key a (keys must be unique)", func() {
		Bento(2, []BentoTile{{ID: "a", Content: none}, {ID: "a", Content: none}})
	})
	rejects(t, "layout: Rail duplicate key a (keys must be unique)", func() {
		Rail([]RailItem{{ID: "a", Icon: "house", Label: "A"}, {ID: "a", Icon: "search", Label: "B"}}, ui.NewSignal("a"))
	})
}
