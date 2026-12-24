package home

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HumidityOptions set the comfort band; zero means default.
type HumidityOptions struct {
	Title, Room, Unit, Dry, Comfortable, Humid string
	Low, High                                  float64
}

var (
	humidBase = s.Of(s.Align(s.Center), s.Gap(4), s.Padding(12, 12, 16, 12))
	gaugeBase = s.Size(192, 104)
)

// Humidity gauges relative humidity against a comfort band.
func Humidity[V ui.FloatValue](percent V, o HumidityOptions) ui.Element {
	def(&o.Title, "Humidity")
	def(&o.Unit, "%")
	def(&o.Dry, "Dry")
	def(&o.Comfortable, "Comfortable")
	def(&o.Humid, "Humid")
	if o.Low == 0 && o.High == 0 {
		o.Low, o.High = 40, 60
	}
	text := fmt.Sprintf("home: Humidity %q needs 0 to 100 percent and a band inside it", o.Title)
	read := num(percent)
	if read == nil || !(o.Low >= 0 && o.Low < o.High && o.High <= 100) {
		panic(text)
	}
	at := valid(read, func(v float64) bool { return v >= 0 && v <= 100 }, text)
	// -1 is dry, 1 humid.
	side := func() int {
		switch v := at.Get(); {
		case v < o.Low:
			return -1
		case v > o.High:
			return 1
		}
		return 0
	}
	look := func(side int) (string, s.Color) {
		switch side {
		case -1:
			return o.Dry, s.Palette.Warning
		case 1:
			return o.Humid, s.Palette.Accent
		}
		return o.Comfortable, s.Palette.Success
	}
	return card().Role(ui.RoleGroup).Children(func() {
		kit.CardHead("droplets", o.Title, nil)
		ui.Column().BaseStyle(humidBase).Style(filled).Children(func() {
			humidGauge(at, o, func() s.Color {
				_, ink := look(side())
				return ink
			})
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(2)).Children(func() {
				kit.Numeric(func() string { return fmt.Sprint(int(math.Round(at.Get()))) }).Style(s.FontSize(kit.Rem(1.8)), bold, kept)
				word(o.Unit, 0.8).Style(muted)
			})
			ui.DynamicOn(side, func(at int) {
				state, ink := look(at)
				badge(always(ink), 10, func() { word(state, 0.76).Style(bold) })
			})
			if o.Room != "" {
				word(o.Room, 0.72).Style(muted)
			}
		})
	})
}

// humidGauge draws the band and a needle at the percent.
func humidGauge(at *ui.Memo[float64], o HumidityOptions, ink func() s.Color) {
	k := grow(700*time.Millisecond, func() float32 { return float32(at.Get() / 100) })
	col := ui.AnimateColorTo(ink, ui.Snappy)
	gauge := ui.Box().BaseStyle(gaugeBase).Style(kept).Role(ui.RoleMeter).Label(o.Title).Range(0, 100, at)
	gauge.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		unit := r.H / 26
		sw := 2.5 * unit
		cx, cy := r.X+r.W/2, r.Y+r.H-sw/2
		rr := min(r.W/2, r.H) - sw
		p.StrokePath(arc(cx, cy, rr, -90, 90), sw, s.Palette.SurfaceHover)
		p.StrokePath(arc(cx, cy, rr, float32(-90+180*o.Low/100), float32(-90+180*o.High/100)), sw, s.Palette.Success.Alpha(0.35))
		a := float64(-90+180*k.Peek()) * math.Pi / 180
		var needle ui.Path
		needle.MoveTo(cx, cy).LineTo(cx+(rr-sw)*float32(math.Sin(a)), cy-(rr-sw)*float32(math.Cos(a)))
		p.StrokePath(&needle, 0.75*unit, col.Peek())
		p.FillPath(ring(cx, cy, 1.25*unit), col.Peek())
	}))
	repaint(gauge, k.Get)
	repaint(gauge, col.Get)
}
