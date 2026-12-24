package devtools

import (
	"fmt"
	"hash/fnv"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Event is one app event; Detail is optional.
type Event struct {
	ID, Time, Name, Detail string
}

// ink is the same for the same name.
func (e Event) ink() s.Color {
	h := fnv.New32a()
	h.Write([]byte(e.Name))
	return [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[h.Sum32()%4]
}

// EventsOptions word the panel.
type EventsOptions struct{ Title, Filter, Empty string }

// Events is an event stream with a filter; cue Tick.
func Events[V ui.ListValue[Event]](events V, filter *ui.Signal[string], o EventsOptions) ui.Element {
	if filter == nil {
		panic("devtools: Events needs a filter")
	}
	read, id := listed[Event](events), func(e Event) string { return e.ID }
	now := checked(func() []Event {
		all := read()
		for _, e := range all {
			if e.Time == "" || e.Name == "" {
				panic(fmt.Sprintf("devtools: Events %q needs a time and name", e.ID))
			}
		}
		unique("Events", column(all, id))
		return all
	})
	def(&o.Title, "Events")
	def(&o.Filter, "Filter events")
	def(&o.Empty, "No matching events")
	shown := ui.NewMemoFunc(func() (out []Event) {
		for _, e := range now.Get() {
			if lo, _ := kit.IndexFold(e.Name, filter.Get()); filter.Get() == "" || lo >= 0 {
				out = append(out, e)
			}
		}
		return out
	}, nil)
	root := card(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("radio", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(shown.Get())) }, s.Palette.Accent)
		})
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(8, 12)).Style(underRule).Children(func() {
			glyph("filter", 14).Style(muted)
			in := ui.TextInputBase(filter).Placeholder(o.Filter)
			in.Label(o.Filter).Style(rem(0.8), flexible)
			in.OnChange(func() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Events", "filtered", "runes", utf8.RuneCountInString(filter.Peek()))
			})
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			ui.Show(func() bool { return len(shown.Get()) == 0 }, func() { empty("radio", o.Empty) })
			arrive := kit.Stagger()
			rows(shown.Get, id, func(_ string, e func() Event) {
				arrive(hoverRow(across, s.Gap(10), s.Padding(6, 8))).Children(func() {
					kit.Muted(func() string { return e().Time }).Style(mono, rem(0.7), kept)
					tag(func() string { return e().Name }, func() s.Color { return e().ink() }, 0.12, 0.72, 144)
					detail := func() string { return e().Detail }
					given(detail, func() { kit.Muted(detail).Style(mono, rem(0.72), restLine) })
				})
			})
		})
	})
}
