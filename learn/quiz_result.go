package learn

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuizResultOptions word the result; Pass is the passing share.
type QuizResultOptions struct {
	Title, Score, Passed, Failed, Answer, Chose, Skipped string
	Pass                                                 float64
}

var (
	resultHead = s.Of(across, s.Gap(16), s.Padding(16))
	reviewBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10), s.Padding(10))
	reviewLook = s.Of(filled, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
)

// reviewed is a question with the choice picked, if any.
type reviewed struct {
	Question
	pick string
}

func (r reviewed) good() bool { return r.pick == r.Answer }

// QuizResult shows a score ring and each answer reviewed.
func QuizResult[Q ui.ListValue[Question], P ui.ListValue[string]](qs Q, picks P, o QuizResultOptions) ui.Element {
	def(&o.Title, "Quiz results")
	bad := fmt.Sprintf("learn: QuizResult %q needs questions, a pick each and a pass share in 0..1", o.Title)
	readQs, readPicks := kit.List[Question](qs), kit.List[string](picks)
	if readQs == nil || readPicks == nil || !(o.Pass >= 0 && o.Pass <= 1) {
		panic(bad)
	}
	all := listed(fmt.Sprintf("learn: QuizResult %q", o.Title), func() []reviewed {
		questions, chosen := readQs(), readPicks()
		if len(questions) == 0 || len(chosen) != len(questions) {
			panic(bad)
		}
		rows := make([]reviewed, len(questions))
		for i, q := range questions {
			rows[i] = reviewed{q, chosen[i]}
		}
		return rows
	}, func(r reviewed) string { return r.ID }, func(rows []reviewed) {
		for _, r := range rows {
			validQuestion("QuizResult", r.Question)
			if r.pick != "" && r.at(r.pick) < 0 {
				panic(fmt.Sprintf("learn: QuizResult %q pick %s is out of range", r.Text, r.pick))
			}
		}
		unique("QuizResult", column(rows, func(r reviewed) string { return r.Text }))
	})
	def(&o.Score, "%d of %d correct")
	def(&o.Passed, "Passed")
	def(&o.Failed, "Keep practicing")
	def(&o.Answer, "Answer: %s")
	def(&o.Chose, "You chose %s")
	def(&o.Skipped, "Skipped")
	if o.Pass == 0 {
		o.Pass = 0.7
	}
	score := func() (right, total int) {
		for _, r := range all.all.Get() {
			if r.good() {
				right++
			}
		}
		return right, len(all.all.Get())
	}
	share := func() float64 {
		right, total := score()
		return float64(right) / float64(total)
	}
	pass := func() bool { return share() >= o.Pass }
	ink := either(pass, s.Palette.Success, s.Palette.Warning)
	return card().Role(ui.RoleGroup).Label(o.Title).Children(func() {
		ui.Box().BaseStyle(resultHead).Style(filled).Children(func() {
			dial(24, share, ink, func() {
				ui.Text(func() string { return fmt.Sprintf("%d%%", percent(score())) }).Style(rem(1.2), bold, kept)
			}).Label(o.Title)
			ui.Column().BaseStyle(s.Gap(6)).Style(flexible).Children(func() {
				ui.Text(o.Title).Style(bold, fullLine)
				kit.Muted(func() string {
					right, total := score()
					return fmt.Sprintf(o.Score, right, total)
				}).Style(rem(0.8), fullLine)
				ui.Row().Children(func() {
					kit.Arrive(kit.Chip(either(pass, o.Passed, o.Failed), ink), popping, 500*time.Millisecond)
				})
			})
		})
		ui.Column().BaseStyle(s.Gap(4), s.Padding(0, 12, 12, 12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			all.each(func(_ string, row func() reviewed, _ func() int) {
				arrive(ui.Box().BaseStyle(reviewBase).Style(reviewLook, s.Radius(kit.Radius(1)))).
					Children(func() { reviewRow(row, o) })
			})
		})
	})
}

// reviewRow is a question and how it went.
func reviewRow(row func() reviewed, o QuizResultOptions) {
	good := func() bool { return row().good() }
	glyph(either(good, "circle-check", "circle-x"), 18).
		Style(s.AlignSelf(s.Start), s.TextColor(either(good, s.Palette.Success, s.Palette.Danger)))
	ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
		ui.Text(func() string { return row().Text }).Style(rem(0.82), bold, filled)
		ui.Show(good, func() {}, func() {
			ui.Text(func() string {
				if row().pick == "" {
					return o.Skipped
				}
				return fmt.Sprintf(o.Chose, row().choice(row().pick))
			}).Style(rem(0.74), filled, s.TextColor(s.Palette.Danger))
			ui.Text(func() string { return fmt.Sprintf(o.Answer, row().choice(row().Answer)) }).
				Style(rem(0.74), bold, filled, s.TextColor(s.Palette.Success))
		})
	})
}
