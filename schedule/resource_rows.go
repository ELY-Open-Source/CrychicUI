package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Resource is one room and its events.
type Resource struct {
	ID, Name string
	Events   []Event
}

// ResourceRowsOptions set the title and hour window (default 8-20).
type ResourceRowsOptions struct {
	Title    string
	From, To int
}

var (
	roomsBase = s.Of(s.Gap(6), s.Padding(8, 12, 12, 12))
	roomBase  = s.Of(across, s.Gap(8))
	nameBase  = s.Of(across, s.Gap(6), s.Width(88))
)

// ResourceRows shows rooms as rows on a time axis.
func ResourceRows[V ui.ListValue[Resource]](resources V, o ResourceRowsOptions) ui.Element {
	read := kit.List[Resource](resources)
	if read == nil {
		panic("schedule: ResourceRows needs resources")
	}
	if o.From == 0 && o.To == 0 {
		o.From, o.To = 8, 20
	}
	if o.From < 0 || o.To > 24 || o.From >= o.To {
		panic(fmt.Sprintf("schedule: ResourceRows window %d-%d is invalid", o.From, o.To))
	}
	def(&o.Title, "Rooms")
	id := func(r Resource) string { return r.ID }
	all := ui.NewMemoFunc(func() []Resource {
		list := read()
		if len(list) == 0 {
			panic("schedule: ResourceRows needs resources")
		}
		for _, resource := range list {
			if resource.Name == "" {
				panic("schedule: ResourceRows room must not be empty")
			}
			validEvents("ResourceRows", resource.Events)
		}
		kit.Unique(list, id, fmt.Sprintf("schedule: ResourceRows %q", o.Title))
		return list
	}, nil)
	return card().Children(func() {
		kit.CardHead("door-open", o.Title, nil)
		ui.Column().BaseStyle(roomsBase).Style(filled).Children(func() {
			ui.Row().Style(filled, s.Gap(kit.Space(2))).Children(func() {
				ui.Box().BaseStyle(s.Width(88)).Style(kept)
				ui.Row().Style(flexible).Children(func() {
					for h := o.From; h < o.To; h++ {
						ui.Box().Style(share).Children(func() { kit.Muted(fmt.Sprintf("%02d", h)).Style(rem(0.6)) })
					}
				})
			})
			arrive := kit.Stagger()
			rows(all.Get, id, func(_ string, room func() Resource) {
				arrive(ui.Box().BaseStyle(roomBase).Style(filled)).Children(func() {
					ui.Box().BaseStyle(nameBase).Style(kept, s.TextColor(s.Palette.TextMuted)).Children(func() {
						glyph("door-closed", 14)
						ui.Text(func() string { return room().Name }).Style(rem(0.8), bold, restLine, s.TextColor(s.Palette.Text))
					})
					roomTrack(func() []Event { return room().Events }, o.From, o.To)
				})
			})
		})
	})
}

// roomTrack lays a room's events between two hours.
func roomTrack(events func() []Event, from, to int) {
	n := float32(to - from)
	track := ui.Box().BaseStyle(s.Height(40)).Style(flexible, s.Radius(kit.Space(1)), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover.Alpha(0.5)))
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		for h := 1; h < to-from; h++ {
			x := r.X + r.W*float32(h)/n
			p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.Border.Alpha(0.7))
		}
	})
	size := track.Size()
	bounds := func(e Event) (lo, hi float32) {
		day := time.Date(e.Start.Year(), e.Start.Month(), e.Start.Day(), 0, 0, 0, 0, zone(e))
		at := func(v time.Time) float32 { return max(0, min(1, (hours(v, day)-float32(from))/n)) }
		return at(e.Start), at(e.End)
	}
	track.Children(func() {
		rows(func() []Event {
			var shown []Event
			for _, e := range events() {
				if lo, hi := bounds(e); hi > lo {
					shown = append(shown, e)
				}
			}
			return shown
		}, eventID, func(_ string, e func() Event) {
			b := ui.Column().Style(overlaid, s.Top(kit.Space(1)), s.Bottom(kit.Space(1)), s.Left(func() float32 {
				lo, _ := bounds(e())
				return size.Get().Width*lo + 1
			}), s.Width(func() float32 {
				lo, hi := bounds(e())
				return max(size.Get().Width*(hi-lo)-2, 0)
			}))
			eventBox(b, e, func() *time.Location { return zone(e()) })
		})
	})
}
