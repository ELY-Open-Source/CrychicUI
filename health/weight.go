package health

import (
	"fmt"
	"math"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WeightPoint is a labelled weigh-in.
type WeightPoint struct {
	Label string
	Value float64
}

// WeightOptions word the card.
type WeightOptions struct {
	Title, Unit, Change, Target string
	// Goal follows; nil or 0 draws no goal line.
	Goal func() float64
}

// weighIns is a weight line and its goal.
type weighIns struct {
	line        series
	first, last WeightPoint
	goal        float64
}

// delta is the change in tenths.
func (w weighIns) delta() float64 { return math.Round((w.last.Value-w.first.Value)*10) / 10 }

// ink tells whether the change nears the goal.
func (w weighIns) ink() s.Color {
	switch {
	case w.goal == 0 || w.delta() == 0:
		return s.Palette.TextMuted
	case math.Abs(w.last.Value-w.goal) < math.Abs(w.first.Value-w.goal):
		return s.Palette.Success
	}
	return s.Palette.Warning
}

// Weight draws a weight trend with its change and goal.
func Weight[V ui.ListValue[WeightPoint]](points V, o WeightOptions) ui.Element {
	def(&o.Title, "Weight")
	read := kit.List[WeightPoint](points)
	now := ui.NewMemoFunc(func() (w weighIns) {
		var all []WeightPoint
		if read != nil {
			all = read()
		}
		if o.Goal != nil {
			w.goal = o.Goal()
		}
		if len(all) < 2 || len(all) > 120 || !(w.goal == 0 || w.goal > 0 && w.goal < 1000) {
			panic(fmt.Sprintf("health: Weight %q needs 2 to 120 points and a goal of 0 to 1000", o.Title))
		}
		w.first, w.last, w.line.guide = all[0], all[len(all)-1], math.NaN()
		lo, hi := math.Inf(1), math.Inf(-1)
		for i, p := range all {
			if strings.TrimSpace(p.Label) == "" || !(p.Value > 0 && p.Value < 1000) {
				panic(fmt.Sprintf("health: Weight %q point %d needs a label and a value of 0 to 1000", o.Title, i))
			}
			w.line.values = append(w.line.values, p.Value)
			lo, hi = min(lo, p.Value), max(hi, p.Value)
		}
		if w.goal > 0 {
			w.line.guide, lo, hi = w.goal, min(lo, w.goal), max(hi, w.goal)
		}
		pad := max(0.5, (hi-lo)*0.15)
		w.line.lo, w.line.hi = lo-pad, hi+pad
		return w
	}, nil)
	def(&o.Unit, "kg")
	def(&o.Change, "%+.1f %s")
	def(&o.Target, "Goal %.1f %s")
	end := func(label func() string) {
		kit.Muted(label).BaseStyle(s.MaxWidth(96)).Style(rem(0.66), kept, s.SingleLine(true))
	}
	return card(stackBase).Role(ui.RoleGroup).Children(func() {
		ui.Box().BaseStyle(headBase).Style(filled).Children(func() {
			kit.Arrive(tile("scale", always(s.Palette.Accent), 11), kit.From{Scale: 0.6, Fade: 1}, 0)
			ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.72), fullLine)
				ui.Box().BaseStyle(across, s.Align(s.End), s.Gap(6)).Children(func() {
					kit.Numeric(func() string { return fmt.Sprintf("%.1f", now.Get().last.Value) }).Style(rem(1.6), bold, kept)
					kit.Muted(o.Unit).Style(rem(0.78), kept)
				})
			})
			kit.Chip(func() string { return fmt.Sprintf(o.Change, now.Get().delta(), o.Unit) }, func() s.Color { return now.Get().ink() })
		})
		trend(o.Title, func() series { return now.Get().line }, s.Palette.Accent, 24)
		ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			end(func() string { return now.Get().first.Label })
			ui.Box().Style(s.Grow(1))
			ui.Show(func() bool { return now.Get().goal > 0 }, func() {
				kit.Muted(func() string { return fmt.Sprintf(o.Target, now.Get().goal, o.Unit) }).
					Style(rem(0.66), bold, kept, s.SingleLine(true))
				ui.Box().Style(s.Grow(1))
			})
			end(func() string { return now.Get().last.Label })
		})
	})
}
