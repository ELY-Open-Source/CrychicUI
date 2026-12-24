package dashboard

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HealthRingOptions word the card; Note sits under the band.
type HealthRingOptions struct {
	Label, Good, Fair, Poor string
	// Note follows; nil or empty shows none.
	Note func() string
}

// HealthRing shows health as a filling ring and a band.
func HealthRing[V ui.FloatValue](score V, o HealthRingOptions) ui.Element {
	def(&o.Label, "Health")
	def(&o.Good, "Healthy")
	def(&o.Fair, "Needs attention")
	def(&o.Poor, "Critical")
	read, words := whole(score), optional(o.Note)
	now := ui.NewMemo(func() int {
		v := read()
		if v < 0 || v > 100 {
			panic(fmt.Sprintf("dashboard: HealthRing score %d must be 0–100", v))
		}
		return v
	})
	band := func() Status {
		switch v := now.Get(); {
		case v >= 80:
			return Up
		case v >= 50:
			return Degraded
		}
		return Down
	}
	ink := func() s.Color { return statusInk(band()) }
	return card(across, s.Gap(16), s.Padding(16)).Children(func() {
		healthDial(o.Label, now, ink)
		ui.Column().BaseStyle(s.Gap(6)).Style(flexible).Children(func() {
			kit.Muted(o.Label).Style(rem(0.8), kept)
			kit.Chip(func() string { return [...]string{o.Good, o.Fair, o.Poor}[band()] }, ink).Style(s.AlignSelf(s.Start))
			ui.Text(words).Style(rem(0.8), muted, filled).Hidden(func() bool { return words() == "" })
		})
	})
}

// healthDial is the score inside its ring.
func healthDial(name string, score *ui.Memo[int], ink func() s.Color) {
	ring := ui.Box().BaseStyle(middle, s.Size(112)).Style(kept).Role(ui.RoleMeter).Label(name).
		Range(0, 100, func() float64 { return float64(score.Get()) })
	fill := ui.AnimateTo(func() float32 { return float32(score.Get()) / 100 }, ui.Smooth)
	tint := ui.AnimateColorTo(ink, ui.Snappy)
	ring.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u := r.W / 28
		var path ui.Path
		path.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-2*u)
		p.StrokePath(&path, 3*u, s.Palette.SurfaceHover)
		if k := fill.Peek(); k > 0 {
			p.StrokePath(path.Trim(0, k), 3*u, tint.Peek())
		}
	}))
	repaint(ring, fill.Get)
	repaint(ring, tint.Get)
	ring.Children(func() {
		kit.Numeric(func() string { return strconv.Itoa(score.Get()) }).Style(rem(1.8), bold, kept)
	})
}
