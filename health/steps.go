package health

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepsOptions word the card; Week and Days add bars.
type StepsOptions struct {
	Title, Of, Left, Done string
	// Week follows, a count per day; nil has no bars.
	Week func() []int
	// Days is read once.
	Days []string
}

// stepCount is today's steps, the goal and the week.
type stepCount struct {
	steps, goal, top int
	week             []int
}

// Steps shows a step count toward a daily goal.
func Steps[S, G ui.FloatValue](steps S, goal G, o StepsOptions) ui.Element {
	def(&o.Title, "Steps")
	count, target := whole(steps), whole(goal)
	now := ui.NewMemoFunc(func() stepCount {
		v := stepCount{steps: count(), goal: target()}
		if o.Week != nil {
			v.week = o.Week()
		}
		if v.steps < 0 || v.goal < 1 || len(v.week) != len(o.Days) || len(v.week) > 7 {
			panic(fmt.Sprintf("health: Steps %q needs steps of 0 or more, a goal and a label for each of up to 7 days", o.Title))
		}
		v.top = v.goal
		for _, n := range v.week {
			if n < 0 {
				panic(fmt.Sprintf("health: Steps %q has a day of %d steps", o.Title, n))
			}
			v.top = max(v.top, n)
		}
		return v
	}, nil)
	def(&o.Of, "of %s")
	def(&o.Left, "%s to go")
	def(&o.Done, "Goal reached")
	met := func() bool { return now.Get().steps >= now.Get().goal }
	ink := func() s.Color {
		if met() {
			return s.Palette.Success
		}
		return s.Palette.Accent
	}
	number := grouped()
	return card(stackBase).Role(ui.RoleGroup).Children(func() {
		ui.Box().BaseStyle(headBase).Style(filled).Children(func() {
			kit.Arrive(tile("footprints", ink, 11), kit.From{Scale: 0.6, Fade: 1}, 0)
			ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.72), fullLine)
				ui.Box().BaseStyle(across, s.Align(s.End), s.Gap(8)).Style(filled).Children(func() {
					kit.Numeric(func() string { return number(now.Get().steps) }).BaseStyle(s.MaxWidth(160)).
						Style(rem(1.6), bold, kept, s.SingleLine(true))
					kit.Muted(func() string { return fmt.Sprintf(o.Of, number(now.Get().goal)) }).Style(rem(0.78), restLine)
				})
			})
		})
		meter(o.Title, func() float64 { return float64(now.Get().steps) / float64(now.Get().goal) }, ui.AnimateColorTo(ink, ui.Snappy)).
			BaseStyle(s.Height(8))
		ui.Show(met, func() {
			kit.Arrive(kit.Chip(o.Done, s.Palette.Success), popping, 0)
		}, func() {
			kit.Muted(func() string { return fmt.Sprintf(o.Left, number(now.Get().goal-now.Get().steps)) }).Style(rem(0.78), fullLine)
		})
		if len(o.Days) == 0 {
			return
		}
		week := ui.Box().BaseStyle(across, s.Align(s.End), s.Height(96), s.Gap(6)).Style(filled)
		week.Children(func() {
			for i, day := range slices.Clone(o.Days) {
				ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center), s.Justify(s.End)).
					Style(flexible, s.Basis(0), s.Height(s.Fill)).Children(func() {
					stepBar(now, i, week).Label(day).Value(func() string { return number(now.Get().week[i]) })
					kit.Muted(day).Style(rem(0.62), fullLine, s.TextAlign(s.Center))
				})
			}
		})
	})
}

// stepBar draws day i, green where it met the goal.
func stepBar(now *ui.Memo[stepCount], i int, week ui.Element) ui.Element {
	bar := ui.Box().Style(filled, s.Grow(1), s.MinHeight(0)).Role(ui.RoleImage)
	grow := drawIn(600*time.Millisecond, time.Duration(i)*50*time.Millisecond)
	ui.Effect(func() {
		now.Get()
		grow.Get()
		bar.Repaint()
	})
	return bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		v, ink := now.Peek(), s.Palette.Accent.Alpha(0.35)
		if v.week[i] >= v.goal {
			ink = s.Palette.Success
		}
		h := r.H * float32(float64(v.week[i])/float64(v.top)) * grow.Peek()
		p.Fill(ui.Rect{X: r.X + r.W*0.2, Y: r.Y + r.H - h, W: r.W * 0.6, H: h}, ink, week.LayoutBounds().H/24)
	}))
}
