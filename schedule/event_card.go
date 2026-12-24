package schedule

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EventCardOptions format the event's date.
type EventCardOptions struct{ DateFormat string }

var eventCardBase = s.Of(abreast, s.Gap(12), s.Padding(12))

// EventCard shows title, time, place, and a color bar.
func EventCard(event func() Event, o EventCardOptions) ui.Element {
	e := followEvent("EventCard", event).Get
	def(&o.DateFormat, "Mon, Jan 2")
	root := kit.Card().BaseStyle(eventCardBase).Style(filled).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{X: -8, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(s.Width(4)).Style(kept, round, s.Background(tintOf(e)))
		ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
			ui.Text(func() string { return e().Title }).Style(bold, oneLine)
			meta("clock", func() string { return dated(e(), o.DateFormat) })
			place(e)
		})
	})
}

// dated is the event's date and hours.
func dated(e Event, format string) string {
	return e.Start.Format(format) + " · " + eventText(e, zone(e))
}

func zone(e Event) *time.Location { return e.Start.Location() }
