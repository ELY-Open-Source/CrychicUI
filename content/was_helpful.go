package content

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Helpful is a page vote.
type Helpful int

// Votes.
const (
	Unrated Helpful = iota
	Helped
	NotHelped
)

// WasHelpfulOptions word the question and answers.
type WasHelpfulOptions struct{ Question, Yes, No, Thanks string }

var voteBase = s.Of(across, s.Gap(6), s.Padding(6, 12))

// WasHelpful asks yes or no about a page; cue Pop.
func WasHelpful(vote *ui.Signal[Helpful], o WasHelpfulOptions) ui.Element {
	def(&o.Question, "Was this page helpful?")
	def(&o.Yes, "Yes")
	def(&o.No, "No")
	def(&o.Thanks, "Thanks for the feedback.")
	bad := fmt.Sprintf("content: WasHelpful %q needs a known vote", o.Question)
	if vote == nil {
		panic(bad)
	}
	ui.Effect(func() {
		if v := vote.Get(); v < Unrated || v > NotHelped {
			panic(bad)
		}
	})
	c := ui.Current()
	root := card(s.Gap(8), s.Padding(16)).Role(ui.RoleGroup)
	return root.Children(func() {
		row := ui.Box().BaseStyle(across, wraps, s.Gap(12)).Style(filled)
		seen := row.Size()
		// Labels get the line less pill padding and icon.
		room := s.MaxWidth(func() float32 {
			t, w := c.Theme(), seen.Get().Width
			if w == 0 {
				return t.Space(30)
			}
			return max(t.Space(6), w-t.Space(10))
		})
		answer := func(v Helpful, text, mark string, ink s.Color) {
			voteButton(text, mark, ink, room, func() bool { return vote.Get() == v }, func() {
				if vote.Peek() == v {
					return
				}
				vote.Set(v)
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("WasHelpful", "vote", "value", int(v))
			})
		}
		row.Children(func() {
			say(o.Question, 0.88, bold, flexible, s.Basis(kit.Space(40)))
			whole := s.MaxWidth(func() float32 { return max(seen.Get().Width, c.Theme().Space(30)) })
			ui.Box().BaseStyle(across, wraps, s.Gap(8)).Style(s.MinWidth(0), whole).Children(func() {
				answer(Helped, o.Yes, "thumbs-up", s.Palette.Success)
				answer(NotHelped, o.No, "thumbs-down", s.Palette.Danger)
			})
		})
		ui.Show(func() bool { return vote.Get() != Unrated }, func() { kit.Arrive(mute(o.Thanks, 0.78, filled), noted, 0) })
	})
}

// voteButton is a pill that takes ink while on.
func voteButton(text, mark string, ink s.Color, room s.Attr, on func() bool, pick func()) {
	lit := s.Of(s.BorderWidth(1), s.BorderColor(ink), s.Background(ink.Alpha(0.14)))
	b := kit.Press(ui.ButtonBase().BaseStyle(voteBase).Style(pill, either(on, lit, quietLook)).Label(text).Checked(on))
	b.OnClick(pick).Children(func() {
		ui.Show(on, func() {
			kit.Arrive(glyph(mark, 14).Style(s.TextColor(ink)), kit.From{Scale: 0.5, Fade: 1}, 0)
		}, func() { glyph(mark, 14).Style(muted) })
		say(text, 0.8, bold, kept, line, room, s.When(on, s.TextColor(ink)))
	})
}
