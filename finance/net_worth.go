package finance

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NetPoint is one net-worth point in time.
type NetPoint struct {
	ID, Label     string
	Assets, Debts float64
}

// NetWorthOptions word the card.
type NetWorthOptions struct{ Value, Assets, Debts string }

// worth is each net value and how it moved.
type worth struct {
	values                       []float64
	lo, hi, first, last, percent float64
	latest                       NetPoint
}

// NetWorth charts assets minus debts over time.
func NetWorth[V ui.ListValue[NetPoint]](points V, currency string, o NetWorthOptions) ui.Element {
	def(&o.Value, "Net worth")
	list := listed(points, func(p NetPoint) string { return p.ID }, fmt.Sprintf("finance: NetWorth %q", o.Value), func(all []NetPoint) {
		if len(all) < 2 || currency == "" {
			panic("finance: NetWorth needs two points and a currency")
		}
		for _, p := range all {
			if p.Label == "" || p.Assets < 0 || p.Debts < 0 || !finite(p.Assets) || !finite(p.Debts) {
				panic(fmt.Sprintf("finance: NetWorth point %q needs assets and debts of zero or more", p.Label))
			}
		}
	})
	now := checked(func() worth {
		var w worth
		for _, p := range list.all.Get() {
			w.values = append(w.values, p.Assets-p.Debts)
			w.latest = p
		}
		w.lo, w.hi = slices.Min(w.values), slices.Max(w.values)
		if !finite(w.hi - w.lo) {
			panic("finance: NetWorth range overflows")
		}
		w.first, w.last = w.values[0], w.values[len(w.values)-1]
		if w.first != 0 {
			w.percent = 100 * ((w.last - w.first) / math.Abs(w.first))
		}
		if !finite(w.percent) {
			panic("finance: NetWorth change overflows")
		}
		return w
	})
	def(&o.Assets, "Assets")
	def(&o.Debts, "Debts")
	return card(8, stackBase).Children(func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8)).Style(filled).Children(func() {
			stack(2, func() {
				word(o.Value, 0.8).Style(muted)
				money(func() float64 { return now.Get().last }, currency, 1.8).Style(bold)
			})
			ui.Show(func() bool { return now.Get().first != 0 }, func() {
				changePill(func() float64 { return now.Get().percent })
			})
		})
		worthChart(now).Label(o.Value)
		worthAxis(list)
		ui.Row().BaseStyle(across, s.Gap(16), s.PaddingTop(10)).Style(filled, above).Children(func() {
			part := func(name string, ink s.Color, value func() float64) {
				ui.Row().BaseStyle(across, s.Gap(8)).Style(s.Grow(1), s.Basis(0)).Children(func() {
					dot(ink, 10)
					stack(0, func() {
						word(name, 0.75).Style(muted)
						money(value, currency, 0.85).Style(bold)
					})
				})
			}
			part(o.Assets, s.Palette.Success, func() float64 { return now.Get().latest.Assets })
			part(o.Debts, s.Palette.Danger, func() float64 { return now.Get().latest.Debts })
		})
	})
}

// worthAxis names the points, only the ends of many.
func worthAxis(list roster[NetPoint]) {
	row(0, func() {
		list.each(func(_ string, point func() NetPoint, at func() int) {
			line(func() string { return point().Label }, 0.7).Style(muted, share, s.TextAlign(func() s.Alignment {
				switch at() {
				case list.count() - 1:
					return s.End
				case 0:
					return s.Start
				}
				return s.Center
			})).Hidden(func() bool { return list.count() > 7 && at() != 0 && at() != list.count()-1 })
		})
	})
}

func worthChart(now *ui.Memo[worth]) ui.Element {
	chart := ui.Box().BaseStyle(s.Height(128)).Style(filled).Role(ui.RoleImage)
	draw := drawIn(900 * time.Millisecond)
	repaint(chart, now.Get)
	repaint(chart, draw.Get)
	return chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w, k, u := now.Peek(), draw.Peek(), r.H/32
		ink := s.Palette.Accent
		if w.last != w.first {
			ink = changeInk(w.last - w.first)
		}
		for g := range 4 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*float32(g)/3, W: r.W, H: 1}, s.Palette.Border.Alpha(0.6), 0)
		}
		pad := 1.5 * u
		in := ui.Rect{X: r.X + pad, Y: r.Y + pad, W: r.W - 2*pad, H: r.H - 2*pad}
		line, area, x, y := trace(in, r.Y+r.H, w.values, w.lo, w.hi)
		p.FillPath(area, ink.Alpha(0.12*k))
		p.StrokePath(line.Trim(0, k), u/2, ink)
		if k >= 1 {
			d := 2.5 * u
			p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, ink, 999)
		}
	}))
}

// trace lays values out in r, the area reaching floor.
func trace(r ui.Rect, floor float32, values []float64, lo, hi float64) (line, area *ui.Path, x, y float32) {
	line, area = new(ui.Path), new(ui.Path)
	area.MoveTo(r.X, floor)
	for i, v := range values {
		x, y = r.X+r.W*float32(i)/float32(len(values)-1), r.Y+r.H/2
		if hi > lo {
			y = r.Y + r.H*(1-float32((v-lo)/(hi-lo)))
		}
		if i == 0 {
			line.MoveTo(x, y)
		} else {
			line.LineTo(x, y)
		}
		area.LineTo(x, y)
	}
	area.LineTo(x, floor).Close()
	return line, area, x, y
}
