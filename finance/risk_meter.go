package finance

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RiskMeterOptions word the scale; Levels name each step.
type RiskMeterOptions struct {
	Title, Low, High, Of string
	Levels               [5]string
}

// RiskMeter marks risk one through five on a colored scale.
func RiskMeter[V s.IntValue](level V, o RiskMeterOptions) ui.Element {
	read := whole(level)
	now := checked(func() int {
		v := read()
		if v < 1 || v > 5 {
			panic(fmt.Sprintf("finance: RiskMeter level %d must be 1–5", v))
		}
		return v
	})
	def(&o.Title, "Risk level")
	def(&o.Low, "Low risk")
	def(&o.High, "High risk")
	def(&o.Of, "%d of 5")
	for i, name := range [...]string{"Very low", "Low", "Moderate", "High", "Very high"} {
		def(&o.Levels[i], name)
	}
	ink := riskInk(func() int { return now.Get() - 1 })
	return card(8, stackBase).Children(func() {
		row(12, func() {
			tile("shield", ink, 10)
			stack(2, func() {
				word(o.Title, 0.75).Style(muted)
				line(func() string { return o.Levels[now.Get()-1] }, 1.1).Style(bold, filled).ContentTransition(fading)
			})
			kit.Chip(func() string { return fmt.Sprintf(o.Of, now.Get()) }, ink)
		})
		riskScale(now.Get, ink).Label(o.Title)
		row(0, func() {
			ui.Text(o.Low).Style(muted, rem(0.75), s.Grow(1))
			word(o.High, 0.75).Style(muted)
		})
	})
}

// riskInk goes from green over yellow to red.
func riskInk(at func() int) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		if i := at(); i < 2 {
			return mixed(t, t.Success, t.Warning, float32(i)/2)
		} else {
			return mixed(t, t.Warning, t.Danger, float32(i-2)/2)
		}
	}
}

// riskScale is five segments under a sliding pin.
func riskScale(level func() int, ink func() s.Color) ui.Element {
	c := ui.Current()
	scale := ui.Box().BaseStyle(s.Height(24)).Style(filled).Role(ui.RoleMeter).Range(1, 5, func() float64 { return float64(level()) })
	at := ui.AnimateTo(func() float32 { return float32(level() - 1) }, ui.Bouncy)
	marker := ui.AnimateColorTo(ink, ui.Snappy)
	repaint(scale, at.Get)
	repaint(scale, marker.Get)
	var lit [5]*ui.AnimatedColor
	for i := range lit {
		step := riskInk(always(i))
		lit[i] = ui.AnimateColorTo(func() s.Color {
			if i < level() {
				return step()
			}
			return c.Theme().Resolve(s.Palette.SurfaceHover)
		}, ui.Snappy)
		repaint(scale, lit[i].Get)
	}
	return scale.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u := r.H / 6
		w := (r.W - 4*u) / 5
		for i, col := range lit {
			p.Fill(ui.Rect{X: r.X + float32(i)*(w+u), Y: r.Y + r.H - 2*u, W: w, H: 2 * u}, col.Peek(), 999)
		}
		cx := r.X + at.Peek()*(w+u) + w/2
		var pin ui.Path
		pin.MoveTo(cx-1.25*u, r.Y).LineTo(cx+1.25*u, r.Y).LineTo(cx, r.Y+2*u).Close()
		p.FillPath(&pin, marker.Peek())
	}))
}
