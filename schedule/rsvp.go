package schedule

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RSVPResponse is one RSVP choice.
type RSVPResponse uint8

const (
	RSVPNone RSVPResponse = iota
	Yes
	Maybe
	No
)

// RSVPOptions are the RSVP labels.
type RSVPOptions struct{ Prompt, Yes, Maybe, No string }

var rsvpBase = s.Of(across, s.Gap(8), s.Wrap(true))

// RSVP selects yes, maybe, or no; cue Select.
func RSVP(response *ui.Signal[RSVPResponse], o RSVPOptions) ui.Element {
	if response == nil {
		panic("schedule: RSVP needs a valid response")
	}
	now := ui.NewMemo(func() RSVPResponse {
		v := response.Get()
		if v > No {
			panic("schedule: RSVP needs a valid response")
		}
		return v
	})
	def(&o.Prompt, "Going?")
	def(&o.Yes, "Yes")
	def(&o.Maybe, "Maybe")
	def(&o.No, "No")
	root := ui.Box().BaseStyle(rsvpBase).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Text(o.Prompt).Style(rem(0.85), bold, s.Grow(1), kept)
		for _, item := range []struct {
			value       RSVPResponse
			name, glyph string
			ink         s.Color
		}{{Yes, o.Yes, "check", s.Palette.Success}, {Maybe, o.Maybe, "circle-help", s.Palette.Warning}, {No, o.No, "x", s.Palette.Danger}} {
			on := func() bool { return now.Get() == item.value }
			pill(item.name, on, item.ink, func() {
				ui.DynamicOn(on, func(bool) { kit.Arrive(glyph(item.glyph, 14), kit.From{Scale: 0.5, Fade: 1}, 0) })
				ui.Text(item.name).Style(bold, kept)
			}).OnClick(func() {
				if response.Peek() == item.value {
					return
				}
				response.Set(item.value)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("RSVP", "selected", "response", item.value)
			})
		}
	})
}
