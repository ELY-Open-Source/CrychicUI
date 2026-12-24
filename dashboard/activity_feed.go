package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Activity is one event; Actor shows an avatar, else Icon.
type Activity struct {
	ID, Actor, Text, Time, Icon string
}

// ActivityFeedOptions word the card.
type ActivityFeedOptions struct{ Title, Empty string }

var eventBase = s.Of(across, s.Gap(12), s.Padding(8, 0))

// ActivityFeed lists recent events; new rows slide in.
func ActivityFeed[V ui.ListValue[Activity]](events V, o ActivityFeedOptions) ui.Element {
	def(&o.Title, "Activity")
	def(&o.Empty, "No activity yet")
	if kit.IsNil(events) {
		panic(fmt.Sprintf("dashboard: ActivityFeed %q requires non-nil events", o.Title))
	}
	id := func(e Activity) string { return e.ID }
	list := listed(items[Activity](events), id, fmt.Sprintf("dashboard: ActivityFeed %q", o.Title), func(all []Activity) {
		for _, e := range all {
			if e.Text == "" || e.Time == "" {
				panic(fmt.Sprintf("dashboard: ActivityFeed event %q needs text and a time", e.ID))
			}
		}
		unique("ActivityFeed", column(all, id))
	})
	return card().Children(func() {
		kit.CardHead("activity", o.Title, nil)
		stack(s.Padding(4, 12, 8, 12)).Children(func() {
			ui.Show(list.empty, func() { empty("inbox", o.Empty, 20) })
			arrive := kit.Stagger()
			list.each(func(_ string, event func() Activity, place func() int) {
				row := ui.Box().BaseStyle(eventBase).Style(filled, ruled(func() bool { return place() < list.last() }))
				arrive(row).Children(func() { eventRow(event, place) })
			})
		})
	})
}

// ruled is a hairline below a row, clear while off.
func ruled(on func() bool) s.Attr {
	return s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(either(on, s.Palette.Border, s.Palette.Border.Alpha(0))))
}

// eventRow is an event's picture, words and time.
func eventRow(event func() Activity, place func() int) {
	ui.DynamicOn(func() string { return event().Actor }, func(actor string) {
		if actor != "" {
			display.Avatar(actor, nil)
			return
		}
		tile(func() string {
			if mark := event().Icon; mark != "" {
				return mark
			}
			return "zap"
		}, paletteOf(place))
	})
	ui.Spans(func() []ui.Span {
		e := event()
		if e.Actor == "" {
			return []ui.Span{{Text: e.Text}}
		}
		return []ui.Span{{Text: e.Actor + " ", Style: bold}, {Text: e.Text}}
	}).Style(rem(0.85), flexible)
	kit.Muted(func() string { return event().Time }).Style(rem(0.75), kept)
}
