package learn

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Said is a true-or-false answer.
type Said int

const (
	Unsaid Said = iota
	SaidTrue
	SaidFalse
)

// TrueFalseOptions word the two buttons and verdicts.
type TrueFalseOptions struct {
	True, False, Right, Wrong string
	// Explain follows; nil or empty shows none.
	Explain func() string
}

var (
	sayBase = s.Of(centered, s.Height(64), s.Gap(4))
	sayLook = s.Of(flexible, s.Basis(0), s.BorderWidth(1))
)

// TrueFalse answers a statement once; cues Success, Error.
func TrueFalse[S ui.StringValue](statement S, truth func() bool, said *ui.Signal[Said], o TrueFalseOptions) ui.Element {
	read := str(statement)
	now := ui.NewMemo(func() string {
		text := read()
		if said == nil || truth == nil || blank(text) || said.Get() < Unsaid || said.Get() > SaidFalse {
			panic(fmt.Sprintf("learn: TrueFalse %q needs a statement and an answer state", text))
		}
		return text
	})
	now.Peek()
	def(&o.True, "True")
	def(&o.False, "False")
	def(&o.Right, "Correct")
	def(&o.Wrong, "Not quite")
	answer := either(truth, SaidTrue, SaidFalse)
	spoken := func() bool { return said.Get() != Unsaid }
	root := card(stackBase).Role(ui.RoleGroup)
	say := func(v Said) {
		if said.Peek() != Unsaid {
			return
		}
		right, cue := v == answer(), sound.Error
		if right {
			cue = sound.Success
		}
		said.Set(v)
		root.SetChanged()
		sound.Play(cue)
		kit.Log("TrueFalse", "answered", "right", right)
	}
	return root.Children(func() {
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Style(filled).Children(func() {
			tile("message-circle-question", s.Palette.Accent, 9)
			ui.Text(now).Style(rem(0.95), bold, flexible)
		})
		ui.Row().Style(filled, s.Gap(kit.Space(2))).Children(func() {
			for _, v := range []Said{SaidTrue, SaidFalse} {
				label, mark := o.True, "check"
				if v == SaidFalse {
					label, mark = o.False, "x"
				}
				on := func() bool { return said.Get() == v }
				right := func() bool { return spoken() && v == answer() }
				sayButton(label, mark, on, right).Disabled(spoken).OnClick(func() { say(v) })
			}
		})
		ui.Show(spoken, func() {
			verdict(func() bool { return said.Get() == answer() }, o.Right, o.Wrong, func() string {
				if o.Explain == nil {
					return ""
				}
				return o.Explain()
			})
		})
	})
}

// sayButton is one of the two answers.
func sayButton(label, mark string, on, right func() bool) ui.Element {
	c := ui.Current()
	lit := func() bool { return on() || right() }
	ink := either(right, s.Palette.Success, s.Palette.Danger)
	b := kit.Press(ui.ButtonBase().BaseStyle(sayBase).Style(sayLook, s.Radius(func() float32 { return c.Theme().Radius * 1.2 }),
		fill(s.Palette.SurfaceHover.Alpha(0.6), s.Palette.SurfaceHover, lit, faint(ink, 0.14)),
		s.BorderColor(inked(lit, ink, s.Palette.Border)), s.TextColor(inked(lit, ink, s.Palette.Text)))).
		Label(label).Checked(on)
	return b.Children(func() {
		popped(glyph(mark, 22), on, 1.2)
		ui.Text(label).BaseStyle(s.MaxWidth(120)).Style(rem(0.88), bold, s.SingleLine(true))
	})
}
