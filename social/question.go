package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuestionData is one question; Tags are optional.
type QuestionData struct {
	ID, Title, Body string
	Votes, Answers  int
	Tags            []string
}

// QuestionOptions word the vote buttons; Answer, Answers take the count.
type QuestionOptions struct{ Answer, Answers, Up, Down string }

// Question shows a question with votes and answers; cue Tick.
func Question(question *ui.Signal[QuestionData], vote *ui.Signal[int], o QuestionOptions) ui.Element {
	if question == nil {
		panic("social: Question needs a question")
	}
	now := datum(question.Get, func(q QuestionData) {
		if q.ID == "" || q.Title == "" || q.Body == "" || q.Answers < 0 {
			panic(fmt.Sprintf("social: Question %q needs id, body and answers", q.Title))
		}
		unique("Question", q.Tags)
	})
	ballot(vote, fmt.Sprintf("social: Question %q needs a vote of -1, 0 or 1", now.Peek().Title))
	def(&o.Answer, "%s answer")
	def(&o.Answers, "%s answers")
	number := numbers()
	answers := func() int { return now.Get().Answers }
	format := pick(func() bool { return answers() == 1 }, o.Answer, o.Answers)
	root := card(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12), s.Padding(12))
	return root.Children(func() {
		arrows(func() int { return now.Get().Votes }, func(votes int) {
			next := question.Peek()
			next.Votes = votes
			question.Set(next)
		}, vote, VoteArrowsOptions{Up: o.Up, Down: o.Down}).OnChange(func() { root.SetChanged() })
		ui.Column().BaseStyle(s.Gap(6)).Style(flexible).Children(func() {
			ui.Text(func() string { return now.Get().Title }).Style(size(0.95), bold, filled)
			kit.Muted(func() string { return now.Get().Body }).Style(size(0.82), filled)
			ui.Box().BaseStyle(across, s.Gap(6), s.Wrap(true), s.Padding(2, 0, 0, 0)).Style(filled).Children(func() {
				ink := hue(func() bool { return answers() > 0 }, s.Palette.Success, s.Palette.TextMuted)
				ui.Box().BaseStyle(across, s.Gap(4), s.Padding(2, 8)).
					Style(round, s.TextColor(ink), s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() {
					glyph("message-square", 12)
					kit.Numeric(func() string { return fmt.Sprintf(format(), number(answers())) }).Style(size(0.72), bold, kept)
				})
				ui.For(func() []string { return now.Get().Tags }, func(tag string) string { return tag },
					func(tag string) { kit.Chip(tag, s.Palette.Accent) })
			})
		})
	})
}
