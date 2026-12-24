package form

import (
	"fmt"
	"maps"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Answer is one choice of a survey question.
type Answer struct{ ID, Text string }

// Question is one survey question and its choices.
type Question struct {
	ID, Text string
	Options  []Answer
}

// SurveyOptions tune a Survey.
type SurveyOptions struct {
	// Progress formats "%d of %d"; Back and Done are copy.
	Progress, Back, Done string
	// OnBack runs as the user returns to a question.
	OnBack func()
}

// Survey asks one question at a time; answers maps IDs.
func Survey(questions []Question, answers *ui.Signal[map[string]string], o SurveyOptions) ui.Element {
	const bad = "form: Survey needs questions and one answer slot each"
	if len(questions) == 0 || answers == nil {
		panic(bad)
	}
	kit.Unique(questions, func(q Question) string { return q.ID }, "form: Survey")
	for i, q := range questions {
		if q.Text == "" || len(q.Options) == 0 {
			panic(fmt.Sprintf("form: Survey question %d is malformed", i))
		}
		kit.Unique(q.Options, func(a Answer) string { return a.ID }, fmt.Sprintf("form: Survey question %d", i))
	}
	ui.Effect(func() {
		for id, chosen := range answers.Get() {
			i := slices.IndexFunc(questions, func(q Question) bool { return q.ID == id })
			if i < 0 {
				panic(bad)
			}
			if !slices.ContainsFunc(questions[i].Options, func(a Answer) bool { return a.ID == chosen }) {
				panic(fmt.Sprintf("form: Survey question %d is malformed", i))
			}
		}
	})
	def(&o.Progress, "%d of %d")
	def(&o.Back, "Back")
	def(&o.Done, "Thanks for your answers.")
	root, at := stack(s.Gap(12)), ui.NewSignal(0)
	return root.Children(func() {
		ui.Show(func() bool { return at.Get() == len(questions) }, func() {
			kit.Arrive(ui.Text(o.Done).Style(s.FontWeight(600)), kit.From{Y: 8, Fade: 1}, 0)
		}, func() {
			ui.Box().BaseStyle(across).Style(filled).Children(func() {
				number := func() int { return min(at.Get()+1, len(questions)) }
				kit.Muted(func() string { return fmt.Sprintf(o.Progress, number(), len(questions)) }).Style(share)
				ui.Show(func() bool { return at.Get() > 0 }, func() {
					button.Ghost(o.Back, func() {
						at.Set(at.Peek() - 1)
						kit.Log("Survey", "back", "question", at.Peek())
						if o.OnBack != nil {
							o.OnBack()
						}
					})
				})
			})
			kit.Slide(func() int { return min(at.Get(), len(questions)-1) }, func(i int) {
				q := questions[i]
				stack(s.Gap(8)).Children(func() {
					ui.Text(q.Text).Style(s.FontWeight(600))
					for j, a := range q.Options {
						answer(a.Text, func() bool { return answers.Get()[q.ID] == a.ID }, func() {
							at.Set(i + 1)
							kit.Log("Survey", "answer", "question", i, "option", j)
							if now, ok := answers.Peek()[q.ID]; ok && now == a.ID {
								return
							}
							next := maps.Clone(answers.Peek())
							if next == nil {
								next = map[string]string{}
							}
							next[q.ID] = a.ID
							answers.Set(next)
							root.SetChanged()
						})
					}
				})
			}).Style(filled)
		})
	})
}

var answerLook = s.Of(filled, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Hover(s.Background(s.Palette.Surface)), s.Checked(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.08))))

// answer is a survey option row tinted when chosen.
func answer(label string, on func() bool, fn func()) {
	b := press(label, centered, s.Padding(10, 12)).Style(answerLook).Checked(on)
	kit.OnClick(b, sound.Select, fn).Children(func() { ui.Text(label) })
}
