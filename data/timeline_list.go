package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Moment is a dated title and text.
type Moment struct{ ID, Date, Title, Text string }

// TimelineList lays dated rows on a line; they stagger in.
func TimelineList[V ui.ListValue[Moment]](label string, moments V) ui.Element {
	name := who("TimelineList", label)
	bad := name + " needs moments"
	if label == "" {
		panic(bad)
	}
	f := some(name, bad, moments, func(m Moment) string { return m.ID }, func(all []Moment) {
		for _, m := range all {
			if m.Date == "" || m.Title == "" {
				panic(name + " moments need a date and title")
			}
		}
	})
	return ui.Column().Style(filled).Role(ui.RoleList).Label(label).Children(func() {
		f.rows(func(m Moment) {
			place := f.place(m.ID)
			row := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12)).Style(filled).Role(ui.RoleListItem)
			kit.Arrive(row, kit.From{X: -12, Fade: 1}, f.after(m.ID, 60*time.Millisecond)).Children(func() {
				kit.Muted(m.Date).BaseStyle(s.Padding(2, 0, 0, 0), s.Width(96)).Style(kept, s.TextAlign(s.End))
				ui.Column().BaseStyle(s.Width(12), s.Align(s.Center)).Style(kept).Children(func() {
					ui.Box().BaseStyle(s.Size(12, 12), s.Margin(4, 0, 0, 0)).Style(kept, s.Radius(999), s.Background(s.Palette.Accent))
					ui.Show(func() bool { return place() < len(f.all())-1 }, func() {
						ui.Box().Style(s.Width(1), s.Grow(1), s.Background(s.Palette.Border))
					})
				})
				ui.Column().BaseStyle(stackBase, s.Padding(0, 0, 16, 0)).Style(rest).Children(func() {
					ui.Text(m.Title).Style(bold)
					if m.Text != "" {
						kit.Muted(m.Text)
					}
				})
			})
		})
	})
}
