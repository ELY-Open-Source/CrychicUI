package learn

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FillBlankOptions word the gap, the check and the verdicts.
type FillBlankOptions struct{ Gap, Check, Right, Wrong string }

// sentence is the words around a gap and its answer.
type sentence struct{ before, after, answer string }

// FillBlank checks a typed missing word; cues Success, Error.
func FillBlank[B, A, W ui.StringValue](before B, after A, answer W, text *ui.Signal[string], checked *ui.Signal[bool], o FillBlankOptions) ui.Element {
	head, tail, word := str(before), str(after), str(answer)
	now := ui.NewMemo(func() sentence {
		v := sentence{head(), tail(), word()}
		if text == nil || checked == nil || blank(v.answer) || blank(v.before+v.after) {
			panic(fmt.Sprintf("learn: FillBlank %q needs an answer, words around it and a text", v.answer))
		}
		return v
	})
	now.Peek()
	def(&o.Gap, "Missing word")
	def(&o.Check, "Check")
	def(&o.Right, "Correct")
	def(&o.Wrong, "The answer is %s")
	root := card(stackBase).Role(ui.RoleGroup)
	return root.Children(func() {
		good := func() bool {
			return strings.EqualFold(strings.TrimSpace(text.Get()), strings.TrimSpace(now.Get().answer))
		}
		empty := func() bool { return blank(text.Get()) }
		ink := func() s.Color {
			switch {
			case !checked.Get():
				return s.Palette.Accent
			case good():
				return s.Palette.Success
			}
			return s.Palette.Danger
		}
		var in, send ui.Element
		check := func() {
			if checked.Peek() || empty() {
				return
			}
			if send.Focused() {
				in.Focus() // Check turns off under the focus
			}
			right, cue := good(), sound.Error
			if right {
				cue = sound.Success
			}
			checked.Set(true)
			root.SetChanged()
			sound.Play(cue)
			kit.Log("FillBlank", "checked", "right", right, "runes", utf8.RuneCountInString(text.Peek()))
		}
		ui.Box().BaseStyle(across, s.Gap(4)).Style(filled, s.Wrap(true)).Children(func() {
			words(func() string { return now.Get().before })
			in = gap(text, o.Gap, ink, checked, check)
			in.OnChange(func() {
				checked.Set(false)
				root.SetChanged()
			})
			words(func() string { return now.Get().after })
		})
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Show(checked, func() {
				note := ui.Box().BaseStyle(across, s.Gap(6)).Style(flexible, s.TextColor(ink))
				kit.Arrive(note, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
					glyph(either(good, "circle-check", "circle-x"), 16)
					ui.Text(func() string {
						if good() {
							return o.Right
						}
						return fmt.Sprintf(o.Wrong, now.Get().answer)
					}).Style(rem(0.82), bold, flexible)
				})
			}, func() { ui.Box().Style(s.Grow(1)) })
			send = kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(8, 20)).Style(accentLook, kept)).Label(o.Check).
				Disabled(func() bool { return checked.Get() || empty() }).OnClick(check)
			send.Children(func() { ui.Text(o.Check).Style(rem(0.82), bold, kept) })
		})
	})
}

// words lays out each word of text in the row.
func words(text func() string) {
	split := ui.NewMemoFunc(func() []string { return strings.Fields(text()) }, nil)
	ui.For(func() []int {
		all := make([]int, len(split.Get()))
		for i := range all {
			all[i] = i
		}
		return all
	}, func(i int) int { return i }, func(i int) {
		ui.Text(func() string {
			if all := split.Get(); i < len(all) {
				return all[i]
			}
			return ""
		}).Style(rem(0.95), kept)
	})
}

// gap is the underlined field for the missing word.
func gap(text *ui.Signal[string], label string, ink func() s.Color, checked *ui.Signal[bool], submit func()) (in ui.Element) {
	under := kit.Space(0.5)
	box := ui.Box().BaseStyle(s.Width(120), s.Padding(4, 8)).Style(eased, s.Radius(kit.Radius(1)),
		s.Background(inked(checked.Get, faint(ink, 0.1), s.Palette.SurfaceHover.Alpha(0.6))),
		s.Dynamic(func() s.Attr {
			line := s.Palette.Border
			if checked.Get() {
				line = ink()
			}
			return s.Of(s.BorderWidth(0, 0, under(), 0), s.BorderColor(line), s.FocusWithin(s.BorderColor(ink())))
		}))
	box.Children(func() {
		in = ui.TextInputBase(text).Placeholder("…").OnSubmit(submit).Label(label).
			Style(rem(0.95), filled, s.MinWidth(0), s.TextColor(inked(checked.Get, ink, s.Palette.Text)))
	})
	return in
}
