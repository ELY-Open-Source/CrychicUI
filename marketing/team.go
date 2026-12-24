package marketing

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Member is one person; nil Photo shows initials.
type Member struct {
	ID, Name, Role string
	Photo          *ui.Bitmap
}

// TeamOptions word the grid; zero Columns is three.
type TeamOptions struct {
	Title, Text string
	Columns     int
}

// Team lays people out in a grid of lifting cards.
func Team(members []Member, o TeamOptions) ui.Element {
	if o.Columns == 0 {
		o.Columns = 3
	}
	if len(members) == 0 || o.Columns < 1 || o.Columns > 4 {
		panic(fmt.Sprintf("marketing: Team %q needs members and 1 to 4 columns", o.Title))
	}
	distinct("Team", o.Title, members, func(m Member) string { return m.Name }, func(m Member) string { return m.ID })
	edge := mixed(s.Palette.Border, s.Palette.Accent, 0.5)
	return section(16).Children(func() {
		heading(always(o.Title), o.Text)
		ui.Box().BaseStyle(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Gap(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for _, m := range members {
				arrive(ui.Column().Style(s.MinWidth(0))).Children(func() {
					face := ui.Column().BaseStyle(s.Gap(6), s.Align(s.Center), s.Padding(16, 8)).
						Style(filled, edged, s.Radius(kit.Radius(1.5)), s.Dynamic(func() s.Attr { return s.Hover(s.BorderColor(edge())) }))
					kit.Lift(face).Children(func() {
						avatar(always(m.Name), always(m.Photo), 16)
						say(m.Name, 0.84, bold, midText)
						if m.Role != "" {
							mute(m.Role, 0.72, midText)
						}
					})
				})
			}
		})
	})
}
