package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Event is a titled span of time.
type Event struct {
	ID, Title  string
	Start, End time.Time
}

// AgendaOptions tune an Agenda.
type AgendaOptions struct {
	// Empty shows when there are no events.
	Empty string
}

// agendaRow is a day's title, or an event under it.
type agendaRow struct {
	day   time.Time
	event Event
}

// agendaKey tells rows apart by event ID or by day.
type agendaKey struct{ day, id string }

var (
	eventBase = s.Of(line, s.Justify(s.Center), s.Padding(8, 12))
	eventRow  = s.Of(line, s.Gap(12))
)

// Agenda lists events under their days; a click picks one.
func Agenda[V ui.ListValue[Event]](label string, events V, picked *ui.Signal[string], o AgendaOptions) ui.Element {
	const bad = "datetime: Agenda needs a label and a pick of -1 or an event index"
	read := kit.List[Event](events)
	if label == "" || picked == nil {
		panic(bad)
	}
	if read == nil {
		panic(fmt.Sprintf("datetime: Agenda %q requires non-nil events", label))
	}
	list := ui.NewMemoFunc(func() []Event {
		all := read()
		for i, e := range all {
			if e.Title == "" || e.End.Before(e.Start) || i > 0 && e.Start.Before(all[i-1].Start) {
				panic(fmt.Sprintf("datetime: Agenda event %d needs a title, an end after its start and sorted order", i))
			}
		}
		kit.Unique(all, func(e Event) string { return e.ID }, fmt.Sprintf("datetime: Agenda %q", label))
		return all
	}, nil)
	place := func(id string) int {
		return slices.IndexFunc(list.Get(), func(e Event) bool { return e.ID == id })
	}
	always(func() bool { return picked.Get() == "" || place(picked.Get()) >= 0 }, says(bad))
	def(&o.Empty, "Nothing scheduled")
	where := regional()
	root := ui.Column().BaseStyle(s.Gap(4)).Style(wide).Label(label)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		ui.Show(func() bool { return len(list.Get()) == 0 }, func() { kit.Muted(o.Empty) })
		ui.For(func() []agendaRow {
			var rows []agendaRow
			for i, e := range list.Get() {
				if i == 0 || !sameDay(e.Start, list.Get()[i-1].Start) {
					rows = append(rows, agendaRow{day: midnight(e.Start)})
				}
				rows = append(rows, agendaRow{event: e})
			}
			return rows
		}, func(r agendaRow) agendaKey {
			if r.day.IsZero() {
				return agendaKey{id: r.event.ID}
			}
			return agendaKey{day: r.day.Format(time.DateOnly)}
		}, func(row agendaRow) {
			if !row.day.IsZero() {
				ui.Text(func() string { return where().write(row.day, "yMMMEd") }).
					Style(kit.Enter, bold, s.FontSize(kit.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
				return
			}
			e := row.event
			b := kit.Press(ui.ButtonBase().Label(e.Title).BaseStyle(eventBase)).
				Checked(func() bool { return picked.Get() == e.ID }).
				Style(kit.Enter, wide, rigid, s.Radius(kit.Radius(1)), clear, hovered, s.Checked(band))
			b.Children(func() {
				ui.Row().BaseStyle(eventRow).Style(wide).Children(func() {
					ui.Box().BaseStyle(s.Size(4, 20)).Style(pill, s.Background(s.Palette.Accent))
					kit.Numeric(func() string { return where().write(e.Start, "jm") + " – " + where().write(e.End, "jm") }).
						Style(rigid, s.TextColor(s.Palette.TextMuted))
					ui.Text(e.Title)
				})
			})
			kit.OnClick(b, sound.Tap, func() {
				if picked.Peek() == e.ID {
					return
				}
				picked.Set(e.ID)
				root.SetChanged()
				kit.Log("Agenda", "picked", "index", ui.Untrack(func() int { return place(e.ID) }))
			})
		})
	})
}
