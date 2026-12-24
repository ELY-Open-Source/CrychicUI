package project

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TeamWeek is one person's weekly loads; 1 is full capacity.
type TeamWeek struct {
	ID, Person string
	Loads      []float64
}

// TeamLoadOptions word the card; Weeks names each column.
type TeamLoadOptions struct {
	Title, Week string
	Weeks       []string
}

var (
	smooth   = ui.Animate(&ui.Transition{Animation: ui.Smooth})
	loadBase = s.Of(centered, s.MinWidth(48))
)

// TeamLoad shows weeks by person shaded.
func TeamLoad[V ui.ListValue[TeamWeek]](weeks V, o TeamLoadOptions) ui.Element {
	def(&o.Title, "Team load")
	def(&o.Week, "W%d")
	bad := fmt.Sprintf("project: TeamLoad %q needs people and 1 to 8 weeks", o.Title)
	read := kit.List[TeamWeek](weeks)
	if read == nil {
		panic(bad)
	}
	id := func(week TeamWeek) string { return week.ID }
	now := ui.NewMemoFunc(func() []TeamWeek {
		all := read()
		if len(all) == 0 || len(all[0].Loads) == 0 || len(all[0].Loads) > 8 {
			panic(bad)
		}
		n := len(all[0].Loads)
		if o.Weeks != nil && len(o.Weeks) != n {
			panic(fmt.Sprintf("project: TeamLoad %q has %d week names for %d weeks", o.Title, len(o.Weeks), n))
		}
		names := make([]string, len(all))
		for i, week := range all {
			if len(week.Loads) != n {
				panic(fmt.Sprintf("project: TeamLoad %q gives %q %d weeks, not %d", o.Title, week.Person, len(week.Loads), n))
			}
			for _, load := range week.Loads {
				if load < 0 || load > 2 || !finite(load) {
					panic(fmt.Sprintf("project: TeamLoad %q has load %v for %q", o.Title, load, week.Person))
				}
			}
			names[i] = week.Person
		}
		unique("TeamLoad", names)
		kit.Unique(all, id, fmt.Sprintf("project: TeamLoad %q", o.Title))
		return all
	}, nil)
	count := func() int { return len(now.Get()[0].Loads) }
	c := ui.Current()
	return card().Children(func() {
		kit.CardHead("users", o.Title, nil)
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled, s.Radius(kit.Radius(1))).
			Label(o.Title).Focusable().FocusRingOffset(-2)
		view.Children(func() {
			wide := func() float32 { return max(view.Size().Get().Width, c.Theme().Space(float32(32+13*count()))) }
			ui.Column().BaseStyle(s.Gap(4), s.Padding(12)).Style(s.Width(wide), kept).Children(func() {
				ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(4)).Style(filled).Children(func() {
					ui.Box().BaseStyle(s.Width(104)).Style(kept)
					places(count, func(i int) {
						ui.Box().BaseStyle(loadBase, s.Direction(s.Horizontal)).Style(s.Grow(1), s.Basis(0)).Children(func() {
							name := fmt.Sprintf(o.Week, i+1)
							if o.Weeks != nil {
								name = o.Weeks[i]
							}
							kit.Muted(name).Style(rem(0.65), bold, s.MinWidth(0), s.SingleLine(true))
						})
					})
				})
				arrive := kit.Stagger()
				rows(now.Get, id, func(_ string, week func() TeamWeek) {
					arrive(ui.Box().BaseStyle(across, s.Gap(4)).Style(filled)).Children(func() {
						person := func() string { return week().Person }
						ui.Box().BaseStyle(across, s.Width(104), s.Gap(6)).Style(kept).Children(func() {
							face(person, 6, 0.5)
							ui.Text(person).Style(rem(0.75), restLine)
						})
						places(func() int { return len(week().Loads) }, func(i int) {
							last := 0.0
							loadCell(func() float64 {
								if loads := week().Loads; i < len(loads) {
									last = loads[i]
								}
								return last
							})
						})
					})
				})
			})
		})
	})
}

// loadCell is a week's load, red and darker past capacity.
func loadCell(load func() float64) {
	ui.Box().BaseStyle(loadBase, s.Height(32)).Style(s.Grow(1), s.Basis(0), s.Radius(kit.Space(1)), smooth,
		s.Background(func() s.Color {
			v := float32(load())
			if v > 1 {
				return s.Palette.Danger.Alpha(0.3 + 0.2*(v-1))
			}
			return s.Palette.Accent.Alpha(0.08 + 0.42*v)
		})).Children(func() {
		kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", math.Round(load()*100)) }).
			Style(rem(0.62), bold, s.MinWidth(0), s.SingleLine(true))
	})
}
