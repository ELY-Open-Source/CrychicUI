package learn

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Choice is one possible answer.
type Choice struct{ ID, Text string }

// Question is a quiz question; Answer is a choice's ID.
type Question struct {
	ID, Text string
	Choices  []Choice
	Answer   string
	Explain  string
}

func choiceID(c Choice) string { return c.ID }

// choice is the text of the choice id.
func (q Question) choice(id string) string {
	if i := q.at(id); i >= 0 {
		return q.Choices[i].Text
	}
	return ""
}

// at is where the choice id stands, -1 for none.
func (q Question) at(id string) int {
	return slices.IndexFunc(q.Choices, func(c Choice) bool { return c.ID == id })
}

func validQuestion(component string, q Question) {
	if blank(q.Text) || len(q.Choices) < 2 || len(q.Choices) > 6 || q.at(q.Answer) < 0 {
		panic(fmt.Sprintf("learn: %s %q needs 2 to 6 choices and an answer among them", component, q.Text))
	}
	unique(component, column(q.Choices, func(c Choice) string { return c.Text }))
	unique(component, column(q.Choices, choiceID))
}

// QuizOptions word the check button and verdicts.
type QuizOptions struct{ Check, Right, Wrong string }

var (
	choiceBase = s.Of(across, s.Gap(10), s.Padding(10, 12))
	choiceLook = s.Of(filled, s.BorderWidth(1))
	checkBase  = s.Of(centered, s.Padding(10, 0))
)

// Quiz picks a choice, then checks it; cues Success, Error.
func Quiz(question func() Question, picked *ui.Signal[string], checked *ui.Signal[bool], o QuizOptions) ui.Element {
	now := ui.NewMemoFunc(func() (q Question) {
		if question != nil {
			q = question()
		}
		validQuestion("Quiz", q)
		if picked == nil || checked == nil || picked.Get() != "" && q.at(picked.Get()) < 0 || checked.Get() && picked.Get() == "" {
			panic(fmt.Sprintf("learn: Quiz %q needs a pick in range, and one before checking", q.Text))
		}
		return q
	}, nil)
	now.Peek()
	def(&o.Check, "Check")
	def(&o.Right, "Correct")
	def(&o.Wrong, "Not quite")
	good := func() bool { return picked.Get() == now.Get().Answer }
	root := card(stackBase).Role(ui.RoleGroup)
	return root.Children(func() {
		text := func() string { return now.Get().Text }
		ui.Text(text).Style(bold, filled)
		choices := listed("learn: Quiz", func() []Choice { return now.Get().Choices }, choiceID, func([]Choice) {})
		ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleRadioGroup).Label(text).Children(func() {
			arrive := kit.Stagger()
			choices.each(func(id string, choice func() Choice, at func() int) {
				on := func() bool { return picked.Get() == id }
				right := func() bool { return checked.Get() && id == now.Get().Answer }
				wrong := func() bool { return checked.Get() && on() && id != now.Get().Answer }
				b := quizChoice(choice, at, on, right, wrong).Disabled(checked)
				arrive(b.OnClick(func() {
					if checked.Peek() || picked.Peek() == id {
						return
					}
					picked.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Quiz", "picked", "choice", at())
				}))
			})
		})
		ui.Show(checked, func() { verdict(good, o.Right, o.Wrong, func() string { return now.Get().Explain }) })
		b := kit.Press(ui.ButtonBase().BaseStyle(checkBase).Style(accentLook, filled)).Label(o.Check).
			Disabled(func() bool { return picked.Get() == "" || checked.Get() })
		b.Children(func() { ui.Text(o.Check).Style(rem(0.85), bold, kept) })
		b.OnClick(func() {
			if picked.Peek() == "" || checked.Peek() {
				return
			}
			right, cue := good(), sound.Error
			if right {
				cue = sound.Success
			}
			checked.Set(true)
			root.SetChanged()
			sound.Play(cue)
			kit.Log("Quiz", "checked", "right", right)
		})
	})
}

// quizChoice is a lettered choice, marked once checked.
func quizChoice(choice func() Choice, at func() int, on, right, wrong func() bool) ui.Element {
	lit := func() bool { return on() || right() }
	ink := func() s.Color {
		switch {
		case right():
			return s.Palette.Success
		case wrong():
			return s.Palette.Danger
		}
		return s.Palette.Accent
	}
	text := func() string { return choice().Text }
	b := kit.Press(ui.ButtonBase().BaseStyle(choiceBase).Style(choiceLook, s.Radius(kit.Radius(1)),
		fill(s.Palette.Background, s.Palette.SurfaceHover, lit, faint(ink, 0.1)),
		s.BorderColor(inked(lit, ink, s.Palette.Border)))).Role(ui.RoleRadio).Label(text).Checked(on)
	return b.Children(func() {
		disc(6).Style(eased, s.Background(inked(lit, ink, s.Palette.SurfaceHover)),
			s.TextColor(either(lit, s.Palette.AccentText, s.Palette.TextMuted))).Children(func() {
			ui.DynamicOn(func() string {
				switch {
				case right():
					return "check"
				case wrong():
					return "x"
				}
				return ""
			}, func(mark string) {
				if mark != "" {
					kit.Arrive(glyph(mark, 14), kit.From{Scale: 0.4, Fade: 1}, 0)
					return
				}
				ui.Text(func() string { return string(rune('A' + at())) }).Style(rem(0.72), bold, kept)
			})
		})
		ui.Text(text).Style(rem(0.85), flexible)
	})
}
