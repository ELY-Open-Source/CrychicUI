package project

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BurndownPoint is one remaining and ideal pair.
type BurndownPoint struct {
	ID, Day   string
	Remaining float64
	Ideal     float64
}

// BurndownOptions word the chart; Left takes the remaining points.
type BurndownOptions struct{ Title, Left, Actual, Ideal string }

// burn is checked points and the top of their chart.
type burn struct {
	points []BurndownPoint
	most   float64
}

func (b burn) last() BurndownPoint { return b.points[len(b.points)-1] }

func (b burn) ink() s.Color {
	if b.last().Remaining > b.last().Ideal {
		return s.Palette.Warning
	}
	return s.Palette.Accent
}

// Burndown shows remaining against the ideal line.
func Burndown[V ui.ListValue[BurndownPoint]](points V, o BurndownOptions) ui.Element {
	const bad = "project: Burndown needs points"
	read := kit.List[BurndownPoint](points)
	if read == nil {
		panic(bad)
	}
	def(&o.Title, "Burndown")
	def(&o.Left, "%s pts left")
	def(&o.Actual, "Remaining")
	def(&o.Ideal, "Ideal")
	now := ui.NewMemoFunc(func() burn {
		b := burn{points: read()}
		if len(b.points) < 2 {
			panic(bad)
		}
		for _, point := range b.points {
			if point.Day == "" || point.Remaining < 0 || point.Ideal < 0 || !finite(point.Remaining) || !finite(point.Ideal) {
				panic(fmt.Sprintf("project: Burndown %q has an invalid point %q", o.Title, point.Day))
			}
			b.most = max(b.most, point.Remaining, point.Ideal)
		}
		kit.Unique(b.points, func(point BurndownPoint) string { return point.ID }, fmt.Sprintf("project: Burndown %q", o.Title))
		if b.most == 0 {
			b.most = 1
		}
		return b
	}, nil)
	ink := func() s.Color { return now.Get().ink() }
	return card().Children(func() {
		kit.CardHead("trending-down", o.Title, func() {
			kit.Chip(func() string {
				return fmt.Sprintf(o.Left, strconv.FormatFloat(now.Get().last().Remaining, 'f', -1, 64))
			}, ink)
		})
		ui.Column().BaseStyle(s.Gap(6), s.Padding(12)).Style(filled).Children(func() {
			burnPlot(now, o.Title)
			ui.DynamicOn(func() int { return len(now.Get().points) }, func(n int) {
				dayLabels(n, func(i int) string {
					if all := now.Get().points; i < len(all) {
						return all[i].Day
					}
					return ""
				})
			})
			ui.Box().BaseStyle(across, s.Gap(12)).Children(func() {
				legend(o.Actual, ink)
				legend(o.Ideal, always(s.Palette.TextMuted.Alpha(0.45)))
			})
		})
	})
}

// burnPlot draws both lines, the remaining one from the left.
func burnPlot(now *ui.Memo[burn], label string) {
	chart := ui.Box().BaseStyle(s.Height(144)).Style(filled).Role(ui.RoleImage).Label(label)
	draw := ui.Keyframes([]ui.Keyframe{{}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	ui.Effect(func() {
		now.Get()
		draw.Get()
		chart.Repaint()
	})
	chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		b, k, u := now.Peek(), draw.Peek(), r.H/36
		ink := b.ink()
		for i := range 5 {
			y := r.Y + r.H*float32(i)/4
			p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border.Alpha(0.6))
		}
		at := func(i int, v float64) (float32, float32) {
			return r.X + r.W*(float32(i)+0.5)/float32(len(b.points)), r.Y + r.H*(1-float32(v/b.most))
		}
		var actual, ideal, area ui.Path
		for i, point := range b.points {
			xa, ya := at(i, point.Remaining)
			_, yi := at(i, point.Ideal)
			if i == 0 {
				actual.MoveTo(xa, ya)
				ideal.MoveTo(xa, yi)
				area.MoveTo(xa, r.Y+r.H).LineTo(xa, ya)
			} else {
				actual.LineTo(xa, ya)
				ideal.LineTo(xa, yi)
				area.LineTo(xa, ya)
			}
		}
		end, _ := at(len(b.points)-1, 0)
		area.LineTo(end, r.Y+r.H).Close()
		p.StrokePath(&ideal, 1.5, s.Palette.TextMuted.Alpha(0.45))
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * k, H: r.H}, 0, func() { p.FillPath(&area, ink.Alpha(0.12)) })
		p.StrokePath(actual.Trim(0, k), 2, ink)
		for i, point := range b.points {
			x, y := at(i, point.Remaining)
			if x > r.X+r.W*k+1 {
				break
			}
			ring, dot := 0.75*u, 0.5*u
			p.Fill(ui.Rect{X: x - ring, Y: y - ring, W: 2 * ring, H: 2 * ring}, s.Palette.Background, ring)
			p.Fill(ui.Rect{X: x - dot, Y: y - dot, W: 2 * dot, H: 2 * dot}, ink, dot)
		}
	}))
}

// dayLabels own spans around their points and truncate inside.
func dayLabels(n int, day func(i int) string) {
	stride, last := (n+5)/6, n-1
	var shown []int
	for i := range n {
		if i == 0 || i == last || (i%stride == 0 && i <= last-stride) {
			shown = append(shown, i)
		}
	}
	ui.Box().BaseStyle(across).Style(filled).Children(func() {
		at := 0.0
		for k, i := range shown {
			mid := float64(i) + 0.5
			from, to, justify := 0.0, float64(n), s.Center
			switch k {
			case 0:
				to, justify = (mid+float64(shown[1])+0.5)/2, s.Start
			case len(shown) - 1:
				from, justify = (mid+float64(shown[k-1])+0.5)/2, s.End
			default:
				half := float64(min(i-shown[k-1], shown[k+1]-i)) / 2
				from, to = mid-half, mid+half
			}
			if from > at {
				ui.Box().Style(s.Grow(float32(from-at)), s.Basis(0))
			}
			ui.Box().BaseStyle(across, s.Justify(justify)).Style(s.Grow(float32(to-from)), s.Basis(0), s.MinWidth(0)).Children(func() {
				kit.Muted(func() string { return day(i) }).Style(rem(0.6), s.MinWidth(0), s.SingleLine(true))
			})
			at = to
		}
	})
}

// legend is a colored swatch and its name.
func legend(name string, ink func() s.Color) {
	ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
		ui.Box().BaseStyle(s.Width(12), s.Height(4)).Style(s.Radius(999), s.Background(ink))
		kit.Muted(name).Style(rem(0.7), kept)
	})
}
