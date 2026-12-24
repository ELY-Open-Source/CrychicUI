package finance

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CreditScoreOptions word the gauge; Note sits under the band.
type CreditScoreOptions struct{ Title, Note, Poor, Fair, Good, Excellent string }

// CreditScore shows a score on a banded, sweeping arc.
func CreditScore[V s.IntValue](score V, o CreditScoreOptions) ui.Element {
	read := whole(score)
	now := checked(func() int {
		v := read()
		if v < 300 || v > 850 {
			panic(fmt.Sprintf("finance: CreditScore %d must be 300–850", v))
		}
		return v
	})
	def(&o.Title, "Credit score")
	def(&o.Poor, "Poor")
	def(&o.Fair, "Fair")
	def(&o.Good, "Good")
	def(&o.Excellent, "Excellent")
	bands := []scoreBand{{300, s.Palette.Danger, o.Poor}, {550, s.Palette.Warning, o.Fair}, {650, s.Palette.Accent, o.Good}, {750, s.Palette.Success, o.Excellent}}
	band := func() scoreBand {
		in := bands[0]
		for _, b := range bands {
			if now.Get() >= b.from {
				in = b
			}
		}
		return in
	}
	ink := func() s.Color { return band().ink }
	return card(8).Children(func() {
		kit.CardHead("gauge", o.Title, nil)
		ui.Column().BaseStyle(s.Align(s.Center), s.Gap(4), s.Padding(16, 12, 12, 12)).Style(filled).Children(func() {
			scoreArc(now.Get, ink, bands).Label(o.Title).Children(func() {
				ui.Column().BaseStyle(s.Align(s.Center), s.Justify(s.End), s.Gap(2)).Style(filled, s.Height(s.Fill)).Children(func() {
					figure(func() string { return fmt.Sprint(now.Get()) }, 2.2).Style(bold)
					kit.Chip(func() string { return band().name }, ink)
				})
			})
			ui.Row().BaseStyle(across, s.Width(224)).Children(func() {
				ui.Text("300").Style(muted, rem(0.7), s.Grow(1))
				word("850", 0.7).Style(muted)
			})
			if o.Note != "" {
				word(o.Note, 0.75).Style(muted)
			}
		})
	})
}

// scoreBand is a range of scores, up to the next.
type scoreBand struct {
	from int
	ink  s.Color
	name string
}

func scoreArc(score func() int, ink func() s.Color, bands []scoreBand) ui.Element {
	at := func(v int) float32 { return float32(v-300) / 550 }
	arc := ui.Box().BaseStyle(s.Size(224, 120)).Role(ui.RoleMeter).Range(300, 850, func() float64 { return float64(score()) })
	sweep := ui.AnimateTo(func() float32 { return at(score()) }, ui.Smooth)
	tint := ui.AnimateColorTo(ink, ui.Snappy)
	repaint(arc, sweep.Get)
	repaint(arc, tint.Get)
	return arc.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		stroke, to := r.H/10, sweep.Peek()
		cx, cy := r.X+r.W/2, r.Y+r.H-stroke/2
		rad := min(r.W/2, r.H) - stroke
		var ring ui.Path
		ring.Circle(cx, cy, rad)
		for i, b := range bands {
			end := 850
			if i+1 < len(bands) {
				end = bands[i+1].from
			}
			p.StrokePath(ring.Trim(0.5+0.5*at(b.from)+0.004, 0.5+0.5*at(end)-0.004), stroke, b.ink.Alpha(0.18))
		}
		p.StrokePath(ring.Trim(0.5, 0.5+0.5*to), stroke, tint.Peek())
		angle := math.Pi * float64(1+to)
		x, y := cx+rad*float32(math.Cos(angle)), cy+rad*float32(math.Sin(angle))
		d := stroke * 1.5
		p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Background, 999)
		p.Fill(ui.Rect{X: x - stroke/2, Y: y - stroke/2, W: stroke, H: stroke}, tint.Peek(), 999)
	}))
}
