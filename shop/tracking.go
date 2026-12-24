package shop

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TrackEvent is one carrier event; Done ones come first.
type TrackEvent struct {
	ID, Label, Location string
	Time                time.Time
	Done                bool
}

// TrackingOptions lay out event times.
type TrackingOptions struct{ Time string }

// Tracking shows carrier events on a rail, latest done ringed.
func Tracking[V ui.ListValue[TrackEvent]](events V, o TrackingOptions) ui.Element {
	const text = "shop: Tracking needs events"
	read := kit.List[TrackEvent](events)
	if read == nil {
		panic(text)
	}
	def(&o.Time, "Jan 2, 15:04")
	list := listed(read, func(e TrackEvent) string { return e.ID }, "shop: Tracking", func(all []TrackEvent) {
		if len(all) == 0 {
			panic(text)
		}
		for i, e := range all {
			if e.Label == "" || e.Location == "" || e.Done && i > 0 && !all[i-1].Done {
				panic(fmt.Sprintf("shop: Tracking event %q needs text, a location, and done events first", e.Label))
			}
		}
	})
	rail := func(at func() int) s.Attr {
		return s.Background(func() s.Color {
			all, i := list.all.Get(), at()
			switch {
			case i <= 0 || i >= len(all):
				return s.Palette.Border.Alpha(0)
			case all[i].Done:
				return s.Palette.Success
			}
			return s.Palette.Border
		})
	}
	return ui.Column().Style(filled).Role(ui.RoleGroup).Children(func() {
		stagger := kit.Stagger()
		list.each(func(id string, e func() TrackEvent) {
			at := list.place(id)
			after := func() int { return at() + 1 }
			on := func() bool {
				all, next := list.all.Get(), after()
				return e().Done && (next >= len(all) || !all[next].Done)
			}
			line := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12)).Style(filled)
			stagger(line).Children(func() {
				ui.Column().BaseStyle(s.Width(20), s.Align(s.Center)).Style(kept).Children(func() {
					ui.Box().BaseStyle(s.Size(2, 6)).Style(rail(at))
					trackDot(on, func() bool { return e().Done })
					ui.Box().BaseStyle(s.Width(2)).Style(s.Grow(1), rail(after))
				})
				trackEvent(e, on, o.Time)
			})
		})
	})
}

// trackDot is ringed while on, green once done, else hollow.
func trackDot(on, passed func() bool) {
	one := kit.Space(1)
	ui.Box().Style(kept, pill, s.Dynamic(func() s.Attr {
		switch {
		case on():
			return s.Of(s.Size(4*one()), s.Background(s.Palette.Accent), s.BorderWidth(one()), s.BorderColor(s.Palette.Accent.Alpha(0.25)))
		case passed():
			return s.Of(s.Size(3*one()), s.Background(s.Palette.Success))
		}
		return s.Of(s.Size(3*one()), s.Background(s.Palette.Background), edge)
	}))
}

func trackEvent(e func() TrackEvent, on func() bool, layout string) {
	ui.Column().BaseStyle(s.Gap(2), s.Padding(2, 0, 16, 0)).Style(rest).Children(func() {
		ui.Row().BaseStyle(topRow, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(func() string { return e().Label }).Style(size(0.85), rest, s.When(on, bold), s.When(func() bool { return !e().Done }, muted))
			kit.Muted(func() string { return e().Time.Format(layout) }).Style(size(0.75), kept)
		})
		ui.Row().BaseStyle(row, s.Gap(4)).Style(muted).Children(func() {
			glyph("map-pin", 12)
			ui.Text(func() string { return e().Location }).Style(size(0.75), kept)
		})
	})
}
