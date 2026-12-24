package agent

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnswerActionsOptions name the actions.
type AnswerActionsOptions struct {
	Copy, Retry, Like, Dislike string
	// OnCopy runs once the text is on the clipboard.
	OnCopy func()
	// OnRetry runs as the user asks for another answer.
	OnRetry func()
}

var voting = s.Of(muted, s.Checked(s.TextColor(s.Palette.Accent)))

// AnswerActions are copy, retry, like and dislike.
func AnswerActions[T ui.StringValue](text T, voted *ui.Signal[int], o AnswerActionsOptions) ui.Element {
	const bad = "agent: AnswerActions needs text and a vote from -1 to 1"
	if kit.IsNil(text) || voted == nil {
		panic(bad)
	}
	answer := filledText(str(text), bad)
	ui.Effect(func() {
		answer.Get()
		if v := voted.Get(); v < -1 || v > 1 {
			panic(bad)
		}
	})
	def(&o.Copy, "Copy")
	def(&o.Retry, "Retry")
	def(&o.Like, "Like")
	def(&o.Dislike, "Dislike")
	root := ui.Row().BaseStyle(across, s.Gap(2)).Style(hugged).Role(ui.RoleGroup)
	thumb := func(name, mark, event string, v int) {
		b := round(name, mark).Style(voting).Checked(func() bool { return voted.Get() == v })
		b.OnClick(func() {
			vote(voted, v)
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("AnswerActions", event, "vote", voted.Peek())
		})
	}
	return root.Children(func() {
		button.CopyButton(o.Copy, answer, button.CopyButtonOptions{OnCopy: o.OnCopy})
		kit.OnClick(round(o.Retry, "rotate-cw"), sound.Pop, func() {
			kit.Log("AnswerActions", "retry")
			if o.OnRetry != nil {
				o.OnRetry()
			}
		})
		thumb(o.Like, "thumbs-up", "like", 1)
		thumb(o.Dislike, "thumbs-down", "dislike", -1)
	})
}
