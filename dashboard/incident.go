package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IncidentEvent is one timeline entry, oldest first.
type IncidentEvent struct {
	ID, Stage, Text, Time string
}

// IncidentOptions word the card; Meta sits under the title.
type IncidentOptions struct {
	Timeline, Ongoing, Fixed string
	// Meta follows; nil or empty shows none.
	Meta func() string
	// Resolved follows; nil is ongoing.
	Resolved func() bool
}

var (
	incidentBase = s.Of(across, s.Gap(12), s.Padding(12))
	momentBase   = s.Of(across, s.Gap(12))
)

// Incident shows an incident, its status and timeline.
func Incident[V ui.ListValue[IncidentEvent]](title string, events V, o IncidentOptions) ui.Element {
	list := listed(items[IncidentEvent](events), func(e IncidentEvent) string { return e.ID }, fmt.Sprintf("dashboard: Incident %q", title), func(all []IncidentEvent) {
		if title == "" || len(all) == 0 {
			panic(fmt.Sprintf("dashboard: Incident %q needs a title and events", title))
		}
		for _, e := range all {
			if e.Text == "" || e.Time == "" {
				panic(fmt.Sprintf("dashboard: Incident %q event needs text and a time", title))
			}
		}
	})
	def(&o.Timeline, "Timeline")
	def(&o.Ongoing, "Ongoing")
	def(&o.Fixed, "Resolved")
	resolved, meta := optional(o.Resolved), optional(o.Meta)
	ink := either(resolved, s.Palette.Success, s.Palette.Danger)
	return card().Children(func() {
		ui.Box().BaseStyle(incidentBase).Style(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			tile(either(resolved, "circle-check", "siren"), ink)
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(title).Style(bold, filled)
				kit.Muted(meta).Style(rem(0.75), fullLine).Hidden(func() bool { return meta() == "" })
			})
			kit.Chip(either(resolved, o.Fixed, o.Ongoing), ink)
		})
		stack(s.Padding(12)).Children(func() {
			kit.Muted(o.Timeline).BaseStyle(s.Padding(0, 0, 8, 0)).Style(rem(0.7), bold)
			arrive := kit.Stagger()
			list.each(func(_ string, event func() IncidentEvent, place func() int) {
				arrive(ui.Box().BaseStyle(momentBase).Style(filled)).Children(func() {
					rail(func() bool { return place() == list.last() }, ink)
					ui.Column().BaseStyle(s.Gap(2), s.Padding(0, 0, 12, 0)).Style(flexible).Children(func() {
						ui.Text(func() string { return event().Stage }).Style(rem(0.85), bold, fullLine).
							Hidden(func() bool { return event().Stage == "" })
						ui.Text(func() string { return event().Text }).Style(rem(0.8), muted, filled)
					})
					kit.Muted(func() string { return event().Time }).Style(rem(0.75), kept)
				})
			})
		})
	})
}

// rail is an event's dot, ringed at the last.
func rail(last func() bool, ink func() s.Color) {
	at := ui.NewMemo(last)
	dot := ui.NewMemo(func() s.Color {
		if at.Get() {
			return ink()
		}
		return s.Palette.TextMuted
	})
	el := ui.Box().BaseStyle(s.Width(16)).Style(kept, s.Height(s.Fill))
	el.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u := r.W / 4
		x, y, d := r.X+r.W/2, r.Y+2.5*u, 2.5*u
		if at.Peek() {
			disc(p, x, y, 2*d, dot.Peek().Alpha(0.18))
		} else {
			p.Fill(ui.Rect{X: x - 0.5, Y: r.Y + u + d, W: 1, H: r.H - d}, s.Palette.Border, 0)
		}
		disc(p, x, y, d, dot.Peek())
	}))
	repaint(el, at.Get)
	repaint(el, dot.Get)
}
