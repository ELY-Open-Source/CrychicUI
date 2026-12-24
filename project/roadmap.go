package project

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RoadmapItem is one initiative of a quarter.
type RoadmapItem struct{ ID, Title string }

// Quarter is one roadmap quarter and initiatives.
type Quarter struct {
	ID, Label string
	Items     []RoadmapItem
}

// RoadmapOptions mark the quarter whose ID is Current with Now.
type RoadmapOptions struct {
	Current func() string
	Now     string
}

// Roadmap shows quarters with initiatives.
func Roadmap[V ui.ListValue[Quarter]](quarters V, o RoadmapOptions) ui.Element {
	const bad = "project: Roadmap needs quarters"
	read := kit.List[Quarter](quarters)
	if read == nil {
		panic(bad)
	}
	id, itemID := func(q Quarter) string { return q.ID }, func(item RoadmapItem) string { return item.ID }
	all := ui.NewMemoFunc(func() []Quarter {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		labels := make([]string, len(all))
		for i, q := range all {
			if len(q.Items) == 0 {
				panic(fmt.Sprintf("project: Roadmap quarter %q needs initiatives", q.Label))
			}
			titles := make([]string, len(q.Items))
			for j, item := range q.Items {
				titles[j] = item.Title
			}
			unique("Roadmap", titles)
			kit.Unique(q.Items, itemID, "project: Roadmap "+fmt.Sprintf("%q", q.Label))
			labels[i] = q.Label
		}
		unique("Roadmap", labels)
		kit.Unique(all, id, "project: Roadmap")
		return all
	}, nil)
	def(&o.Now, "Now")
	root := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Style(filled).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		arrive := kit.Stagger()
		rows(all.Get, id, func(k string, quarter func() Quarter) {
			now := func() bool { return o.Current != nil && o.Current() == k }
			ui.Column().BaseStyle(s.Gap(6), s.Padding(8)).Style(flexible, s.Basis(0), s.Radius(kit.Radius(1)), eased,
				s.Background(s.Palette.SurfaceHover.Alpha(0.5)), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(0)),
				s.When(now, s.Background(s.Palette.Accent.Alpha(0.08)), s.BorderColor(s.Palette.Accent.Alpha(0.4)))).Children(func() {
				ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
					ui.Text(func() string { return quarter().Label }).Style(rem(0.85), bold, restLine, eased, s.TextColor(s.Palette.Text),
						s.When(now, s.TextColor(s.Palette.Accent)))
					kit.Chip(func() string {
						if now() {
							return o.Now
						}
						return fmt.Sprint(len(quarter().Items))
					}, func() s.Color {
						if now() {
							return s.Palette.Accent
						}
						return s.Palette.TextMuted
					})
				})
				ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
					rows(func() []RoadmapItem { return quarter().Items }, itemID, func(_ string, item func() RoadmapItem) {
						title := func() string { return item().Title }
						arrive(kit.Lift(kit.Card().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(8), s.Padding(8)).Style(filled))).
							Children(func() {
								ui.Box().BaseStyle(s.Width(3)).Style(kept, s.Radius(999), s.Background(func() s.Color { return labelInk(title()) }))
								ui.Text(title).Style(rem(0.75), bold, flexible)
							})
					})
				})
			})
		})
	})
}
