package schedule

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stop is one itinerary stop; Icon names a Lucide glyph.
type Stop struct {
	ID, Time, Title, Place, Icon string
}

// TripDay is one itinerary day and stops.
type TripDay struct {
	ID, Label, Date string
	Stops           []Stop
}

var (
	stopBase = s.Of(abreast, s.Gap(12))
	whenBase = s.Of(s.Width(44), s.Padding(8, 0, 0, 0))
	railBase = s.Of(s.Align(s.Center), s.Width(32))
	planBase = s.Of(s.Gap(2), s.Padding(4, 0, 12, 0))
)

// Itinerary shows trip days with stops on a rail.
func Itinerary[V ui.ListValue[TripDay]](days V) ui.Element {
	read := kit.List[TripDay](days)
	if read == nil {
		panic("schedule: Itinerary needs days")
	}
	dayID, stopID := func(d TripDay) string { return d.ID }, func(p Stop) string { return p.ID }
	all := ui.NewMemoFunc(func() []TripDay {
		list := read()
		if len(list) == 0 {
			panic("schedule: Itinerary needs days")
		}
		for _, day := range list {
			if day.Label == "" || len(day.Stops) == 0 {
				panic(fmt.Sprintf("schedule: Itinerary day %q needs stops", day.Label))
			}
			for _, stop := range day.Stops {
				if stop.Title == "" || stop.Icon == "" {
					panic(fmt.Sprintf("schedule: Itinerary day %q has a stop without title or icon", day.Label))
				}
				icon.Must(stop.Icon)
			}
			kit.Unique(day.Stops, stopID, fmt.Sprintf("schedule: Itinerary %q", day.Label))
		}
		kit.Unique(list, dayID, "schedule: Itinerary")
		return list
	}, nil)
	return ui.Column().BaseStyle(s.Gap(12)).Style(filled).Role(ui.RoleGroup).Children(func() {
		arrive := kit.Stagger()
		rows(all.Get, dayID, func(_ string, day func() TripDay) {
			ui.Column().BaseStyle(s.Gap(4)).Style(filled).Children(func() {
				ui.Row().Style(s.Gap(kit.Space(2))).Children(func() {
					kit.Chip(func() string { return day().Label }, s.Palette.Accent)
					ui.Show(func() bool { return day().Date != "" }, func() {
						kit.Muted(func() string { return day().Date }).Style(rem(0.75), kept)
					})
				})
				rows(func() []Stop { return day().Stops }, stopID, func(id string, stop func() Stop) {
					arrive(stopRow(stop, func() bool {
						stops := day().Stops
						return slices.IndexFunc(stops, func(p Stop) bool { return p.ID == id }) == len(stops)-1
					}))
				})
			})
		})
	})
}

// stopRow is a stop; the last ends the rail.
func stopRow(stop func() Stop, last func() bool) ui.Element {
	return ui.Box().BaseStyle(stopBase).Style(filled).Children(func() {
		kit.Numeric(func() string { return stop().Time }).BaseStyle(whenBase).Style(rem(0.75), bold, kept)
		end := ui.NewMemo(last)
		rail := ui.Column().BaseStyle(railBase).Style(kept)
		ui.Effect(func() {
			end.Get()
			rail.Repaint()
		})
		rail.Draw(func(p *ui.Painter, r ui.Rect) {
			if !end.Peek() {
				x := r.X + r.W/2
				p.Line(x, r.Y+r.W, x, r.Y+r.H, 1, s.Palette.Border)
			}
		})
		rail.Children(func() { tile(func() string { return stop().Icon }, always(s.Palette.Accent)) })
		ui.Column().BaseStyle(planBase).Style(flexible).Children(func() {
			ui.Text(func() string { return stop().Title }).Style(rem(0.85), bold, oneLine)
			ui.Show(func() bool { return stop().Place != "" }, func() { meta("map-pin", func() string { return stop().Place }) })
		})
	})
}
