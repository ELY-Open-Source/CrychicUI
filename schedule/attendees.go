package schedule

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attendee is one attendee and response.
type Attendee struct {
	ID, Name string
	Response RSVPResponse
}

// AttendeesOptions word the list; Going takes a count.
type AttendeesOptions struct{ Title, Going, Yes, Maybe, No, Waiting string }

// Attendees shows avatars with responses.
func Attendees[V ui.ListValue[Attendee]](people V, o AttendeesOptions) ui.Element {
	read := kit.List[Attendee](people)
	if read == nil {
		panic("schedule: Attendees needs people")
	}
	def(&o.Title, "Attendees")
	def(&o.Going, "%d going")
	def(&o.Yes, "Going")
	def(&o.Maybe, "Maybe")
	def(&o.No, "Declined")
	def(&o.Waiting, "Awaiting")
	id := func(a Attendee) string { return a.ID }
	all := ui.NewMemoFunc(func() []Attendee {
		list := read()
		if len(list) == 0 {
			panic("schedule: Attendees needs people")
		}
		for _, person := range list {
			if person.Name == "" || person.Response > No {
				panic(fmt.Sprintf("schedule: Attendees has an invalid person %q", person.Name))
			}
		}
		kit.Unique(list, id, fmt.Sprintf("schedule: Attendees %q", o.Title))
		return list
	}, nil)
	going := func() (n int) {
		for _, person := range all.Get() {
			if person.Response == Yes {
				n++
			}
		}
		return n
	}
	marks := [...]string{RSVPNone: "clock", Yes: "circle-check", Maybe: "circle-help", No: "circle-x"}
	texts := [...]string{RSVPNone: o.Waiting, Yes: o.Yes, Maybe: o.Maybe, No: o.No}
	colors := [...]s.Color{RSVPNone: s.Palette.TextMuted, Yes: s.Palette.Success, Maybe: s.Palette.Warning, No: s.Palette.Danger}
	return card().Children(func() {
		kit.CardHead("users", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Going, going()) }, s.Palette.Success)
		})
		ui.Column().BaseStyle(s.Padding(4, 0)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(all.Get, id, func(_ string, person func() Attendee) {
				name := func() string { return person().Name }
				arrive(ui.Box().BaseStyle(rowBase).Style(filled, hovering)).Children(func() {
					face(name)
					ui.Text(name).Style(rem(0.85), bold, restLine)
					badge(func() s.Color { return colors[person().Response] }, func() {
						glyph(func() string { return marks[person().Response] }, 12)
						ui.Text(func() string { return texts[person().Response] }).Style(rem(0.7), bold, kept)
					})
				})
			})
		})
	})
}

// face is a row's avatar.
func face(name func() string) {
	display.Avatar(name, nil).Style(s.Size(kit.Space(8)), kept, s.AlignSelf(s.Center))
}
