package schedule

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConflictsOptions word the list; Clear shows when none overlap.
type ConflictsOptions struct{ Title, Format, One, Clear, With string }

var clashBase = s.Of(abreast, s.Gap(12), s.Padding(8))

// clashes is events by start and whom each overlaps first.
type clashes struct {
	list  []Event
	count int
	with  map[string]string
}

// Conflicts flags overlapping events.
func Conflicts[V ui.ListValue[Event]](events V, o ConflictsOptions) ui.Element {
	read := kit.List[Event](events)
	if read == nil {
		panic("schedule: Conflicts needs events")
	}
	now := ui.NewMemoFunc(func() clashes {
		all := read()
		if len(all) == 0 {
			panic("schedule: Conflicts needs events")
		}
		validEvents("Conflicts", all)
		return clashing(byStart(all))
	}, nil)
	def(&o.Title, "Conflicts")
	def(&o.Format, "%d conflicts")
	def(&o.One, "1 conflict")
	def(&o.Clear, "No conflicts")
	def(&o.With, "Overlaps %s")
	return card().Children(func() {
		kit.CardHead("triangle-alert", o.Title, func() {
			kit.Chip(func() string {
				switch n := now.Get().count; n {
				case 0:
					return o.Clear
				case 1:
					return o.One
				default:
					return fmt.Sprintf(o.Format, n)
				}
			}, pick(func() bool { return now.Get().count > 0 }, s.Palette.Danger, s.Palette.Success))
		})
		ui.Column().BaseStyle(s.Gap(6), s.Padding(8)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(func() []Event { return now.Get().list }, eventID, func(id string, e func() Event) {
				arrive(clashRow(e, func() string { return now.Get().with[id] }, o.With))
			})
		})
	})
}

func clashing(list []Event) clashes {
	out := clashes{list: list, with: map[string]string{}}
	for i, a := range list {
		for _, b := range list[i+1:] {
			if a.Start.Before(b.End) && b.Start.Before(a.End) {
				out.count++
				if out.with[a.ID] == "" {
					out.with[a.ID] = b.Title
				}
				if out.with[b.ID] == "" {
					out.with[b.ID] = a.Title
				}
			}
		}
	}
	return out
}

func clashRow(e func() Event, with func() string, format string) ui.Element {
	clash := func() bool { return with() != "" }
	row := ui.Box().BaseStyle(clashBase).Style(filled, s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.When(clash, s.BorderColor(s.Palette.Danger), s.Background(s.Palette.Danger.Alpha(0.06))))
	return row.Children(func() {
		ui.Box().BaseStyle(s.Width(3)).Style(kept, round, s.Background(tintOf(e)))
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			ui.Text(func() string { return e().Title }).Style(rem(0.85), bold, oneLine)
			meta("clock", func() string { return eventText(e(), zone(e())) })
			ui.Show(clash, func() {
				ui.Row().Style(filled, s.Gap(kit.Space(1)), s.TextColor(s.Palette.Danger)).Children(func() {
					glyph("triangle-alert", 12)
					ui.Text(func() string { return fmt.Sprintf(format, with()) }).Style(rem(0.7), bold, restLine)
				})
			})
		})
	})
}
