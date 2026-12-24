package project

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sprint is one sprint's completed points.
type Sprint struct {
	ID, Name string
	Points   int
}

// VelocityOptions word the chart; Average takes the mean.
type VelocityOptions struct{ Title, Average string }

// pace is checked sprints, their mean and their best.
type pace struct {
	sprints []Sprint
	mean    float64
	most    int
}

func (p pace) at(id string) int {
	return slices.IndexFunc(p.sprints, func(sp Sprint) bool { return sp.ID == id })
}

// Velocity shows points per sprint bars against their average.
func Velocity[V ui.ListValue[Sprint]](sprints V, o VelocityOptions) ui.Element {
	const bad = "project: Velocity needs sprints"
	read := kit.List[Sprint](sprints)
	if read == nil {
		panic(bad)
	}
	def(&o.Title, "Velocity")
	def(&o.Average, "Avg %.0f pts")
	id := func(sp Sprint) string { return sp.ID }
	now := ui.NewMemoFunc(func() pace {
		p, sum := pace{sprints: read(), most: 1}, 0.0
		if len(p.sprints) == 0 {
			panic(bad)
		}
		for _, sp := range p.sprints {
			if sp.Name == "" || sp.Points < 0 {
				panic(fmt.Sprintf("project: Velocity %q has an invalid sprint %q", o.Title, sp.Name))
			}
			p.most = max(p.most, sp.Points)
			sum += float64(sp.Points)
		}
		kit.Unique(p.sprints, id, fmt.Sprintf("project: Velocity %q", o.Title))
		p.mean = sum / float64(len(p.sprints))
		return p
	}, nil)
	return card().Children(func() {
		kit.CardHead("chart-column", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Average, now.Get().mean) }, s.Palette.Accent)
		})
		wells := map[string]ui.Element{}
		chart := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8), s.Padding(12)).Style(filled)
		ui.Effect(func() {
			now.Get()
			chart.Repaint()
		})
		chart.DrawOver(func(p *ui.Painter, r ui.Rect) {
			v := now.Peek()
			well, around := wells[v.sprints[0].ID].LayoutBounds(), chart.LayoutBounds()
			// The well is 30 spaces high, padded by 3.
			dash := well.H / 30
			from, to := r.X+3*dash, r.X+r.W-3*dash
			y := r.Y + well.Y - around.Y + well.H*(1-float32(v.mean)/float32(v.most))
			for x := from; x < to; x += 2 * dash {
				p.Line(x, y, min(x+dash, to), y, 1, s.Palette.TextMuted.Alpha(0.6))
			}
		})
		chart.Children(func() {
			made := 0
			rows(func() []Sprint { return now.Get().sprints }, id, func(k string, sprint func() Sprint) {
				delay := time.Duration(made) * 50 * time.Millisecond
				made++
				ui.Column().BaseStyle(s.Align(s.Center), s.Gap(4)).Style(flexible, s.Basis(0)).Children(func() {
					kit.Numeric(func() string { return fmt.Sprint(sprint().Points) }).BaseStyle(s.Height(16)).Style(rem(0.7), bold)
					wells[k] = velocityBar(func() float32 { return float32(sprint().Points) / float32(now.Get().most) }, func() bool {
						v := now.Get()
						return v.at(k) == len(v.sprints)-1
					}, delay)
					ui.OnCleanup(func() { delete(wells, k) })
					kit.Muted(func() string { return sprint().Name }).Style(rem(0.65), s.SingleLine(true), s.MinWidth(0))
				})
			})
		})
	})
}

// velocityBar rises to its share; the latest is solid.
func velocityBar(share func() float32, latest func() bool, delay time.Duration) ui.Element {
	well := ui.Box().BaseStyle(s.Height(120), s.MaxWidth(40)).Style(filled)
	rise := ui.Keyframes([]ui.Keyframe{{}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Delay: delay})
	at := ui.AnimateTo(share, ui.Smooth)
	ui.Effect(func() {
		rise.Get()
		at.Get()
		latest()
		well.Repaint()
	})
	return well.Draw(func(p *ui.Painter, r ui.Rect) {
		h, ink := r.H*at.Peek()*rise.Peek(), s.Palette.Accent.Alpha(0.45)
		if ui.Untrack(latest) {
			ink = s.Palette.Accent
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ink, r.H/30)
	})
}
