package mail

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ParticipantsOptions word the card and the speaking mark.
type ParticipantsOptions struct{ Title, Speaking, Muted string }

var ringBase = s.Of(middle, s.Size(36))

// Participants lists call participants with mute marks.
func Participants[V ui.ListValue[Participant]](participants V, o ParticipantsOptions) ui.Element {
	def(&o.Title, "In this call")
	def(&o.Speaking, "Speaking")
	def(&o.Muted, "Muted")
	want, read := fmt.Sprintf("mail: Participants %q needs people", o.Title), kit.List[Participant](participants)
	if read == nil {
		panic(want)
	}
	list := listed(read, participantID, func(all []Participant) {
		if len(all) == 0 {
			panic(want)
		}
		for _, p := range all {
			if p.Name == "" {
				panic(fmt.Sprintf("mail: Participants person %q needs a name", p.ID))
			}
		}
		unique("Participants", column(all, participantID))
	})
	return card().Children(func() {
		kit.CardHead("users", o.Title, func() { kit.Chip(list.count, s.Palette.TextMuted) })
		ui.Column().BaseStyle(s.Gap(2), s.Padding(6)).Style(filled).Role(ui.RoleList).Children(func() {
			stagger := kit.Stagger()
			list.each(func(_ string, p func() Participant) {
				line := bar(s.Gap(10), s.Padding(6, 8)).Style(filled, eased, s.Radius(kit.Radius(1)), s.Background(s.Palette.Background),
					s.When(func() bool { return p().Speaking }, s.Background(s.Palette.Accent.Alpha(0.08))))
				stagger(line).Children(func() { participantFace(p, o) })
			})
		})
	})
}

// participantFace is a ringed avatar, name, state and microphone.
func participantFace(p func() Participant, o ParticipantsOptions) {
	name, speaking := func() string { return p().Name }, func() bool { return p().Speaking }
	ui.Box().BaseStyle(ringBase).Style(kept, pill, eased, s.BorderWidth(kit.Space(0.5)), s.BorderColor(speakerInk(p))).
		Children(func() { avatar(name, 7) })
	ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
		text(name, 0.85, line)
		text(pick(speaking, o.Speaking, o.Muted), 0.7, s.TextColor(pick(speaking, s.Palette.Accent, s.Palette.TextMuted))).
			Hidden(func() bool { return !p().Speaking && !p().Muted })
	})
	look := func() (string, s.Color) {
		switch v := p(); {
		case v.Muted:
			return "mic-off", s.Palette.Danger
		case v.Speaking:
			return "audio-lines", s.Palette.Accent
		}
		return "mic", s.Palette.TextMuted
	}
	ui.Icon(func() *ui.SVG {
		mark, _ := look()
		return icon.Must(mark)
	}).Style(s.Size(16), kept, s.TextColor(func() s.Color {
		_, ink := look()
		return ink
	}))
}

// speakerInk is a speaker's ring, clear while silent.
func speakerInk(p func() Participant) func() s.Color {
	return func() s.Color { return s.Palette.Accent.Alpha(unit(p().Speaking)) }
}
