package home

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThermostatOptions set the range; zero means default.
type ThermostatOptions struct {
	Min, Max, Step                                    float64
	Unit, Now, Heating, Cooling, Idle, Warmer, Cooler string
}

var warmthBase = s.Of(middle, s.Size(176, 176))

// next is one step from a target, within the range.
func (o ThermostatOptions) next(from float64, up bool) float64 {
	// Steps count from Min; the ends stay reachable.
	k := (from - o.Min) / o.Step
	n := math.Ceil(k-1e-9) - 1
	if up {
		n = math.Floor(k+1e-9) + 1
	}
	return math.Max(o.Min, math.Min(o.Max, o.Min+n*o.Step))
}

// Thermostat dials a target temperature; cue Tick.
func Thermostat[V ui.FloatValue](name string, target *ui.Signal[float64], current V, o ThermostatOptions) ui.Element {
	if o.Min == 0 && o.Max == 0 {
		o.Min, o.Max = 10, 30
	}
	if o.Step == 0 {
		o.Step = 0.5
	}
	if strings.TrimSpace(name) == "" || target == nil || !(o.Max > o.Min) || math.IsInf(o.Max-o.Min, 0) ||
		!(o.Step > 0 && o.Step <= o.Max-o.Min && (o.Max-o.Min)/o.Step <= 1e6) {
		panic(fmt.Sprintf("home: Thermostat %q needs a target and a finite range with a step of at most 1e6 per range", name))
	}
	read := num(current)
	if read == nil {
		panic(fmt.Sprintf("home: Thermostat %q requires non-nil current", name))
	}
	type temps struct{ target, current float64 }
	now := ui.NewMemo(func() temps {
		v := temps{target.Get(), read()}
		if !(v.target >= o.Min && v.target <= o.Max) || !(v.current >= -60 && v.current <= 60) {
			panic(fmt.Sprintf("home: Thermostat %q target %v must sit in %v..%v, current in -60..60", name, v.target, o.Min, o.Max))
		}
		return v
	})
	def(&o.Unit, "°C")
	def(&o.Now, "Now %s°")
	def(&o.Heating, "Heating")
	def(&o.Cooling, "Cooling")
	def(&o.Idle, "Idle")
	def(&o.Warmer, "Warmer")
	def(&o.Cooler, "Cooler")
	deg := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
	// 1 heats, -1 cools.
	mode := func() int {
		switch v := now.Get(); {
		case v.target > v.current+0.25:
			return 1
		case v.target < v.current-0.25:
			return -1
		}
		return 0
	}
	root := card(cardBase, s.Align(s.Center)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			line(name, 0.92).Style(bold, s.Grow(1))
			ui.DynamicOn(mode, func(at int) {
				text, mark, ink := o.Idle, "pause", s.Palette.TextMuted
				switch at {
				case 1:
					text, mark, ink = o.Heating, "flame", s.Palette.Danger
				case -1:
					text, mark, ink = o.Cooling, "snowflake", s.Palette.Accent
				}
				badge(always(ink), 8, func() {
					glyph(mark, 12)
					word(text, 0.7).Style(bold)
				})
			})
		})
		dial := warmthDial(func() float32 { return float32((now.Get().target - o.Min) / (o.Max - o.Min)) })
		dial.Role(ui.RoleMeter).Label(name).Range(o.Min, o.Max, func() float64 { return now.Get().target }).Children(func() {
			ui.Column().BaseStyle(s.Align(s.Center), s.Gap(2)).Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(2)).Children(func() {
					kit.Numeric(func() string { return deg(now.Get().target) }).Style(s.FontSize(kit.Rem(2.2)), bold, kept)
					word(o.Unit, 0.8).Style(muted)
				})
				word(func() string { return fmt.Sprintf(o.Now, deg(now.Get().current)) }, 0.74).Style(muted)
			})
		})
		ui.Row().BaseStyle(row, s.Gap(24)).Children(func() {
			step := func(label, mark string, up bool) {
				b := round(always(label), always(mark), s.Palette.SurfaceHover, s.Palette.Text).
					Disabled(func() bool { return o.next(target.Get(), up) == target.Get() })
				kit.OnClick(b, sound.Tick, func() {
					target.Set(o.next(target.Peek(), up))
					root.SetChanged()
					kit.Log("Thermostat", "target", "tenths", int(math.Round(target.Peek()*10)))
				})
			}
			step(o.Cooler, "minus", false)
			step(o.Warmer, "plus", true)
		})
	})
}

// warmthDial draws share on an open ring with a knob.
func warmthDial(share func() float32) ui.Element {
	c := ui.Current()
	k := grow(700*time.Millisecond, share)
	ink := ui.AnimateColorTo(func() s.Color {
		t := c.Theme()
		return t.Resolve(t.Accent).Mix(t.Resolve(t.Danger), share())
	}, ui.Snappy)
	dial := ui.Box().BaseStyle(warmthBase).Style(kept)
	dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w := r.W * 3 / 44
		cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
		p.StrokePath(arc(cx, cy, rr, -135, 135), w, s.Palette.SurfaceHover)
		end := -135 + 270*k.Peek()
		if end > -134 {
			p.StrokePath(arc(cx, cy, rr, -135, end), w, ink.Peek())
		}
		a := float64(end) * math.Pi / 180
		kx, ky := cx+rr*float32(math.Sin(a)), cy-rr*float32(math.Cos(a))
		p.FillPath(ring(kx, ky, w*0.9), s.Palette.Background)
		p.StrokePath(ring(kx, ky, w*0.9), w/6, ink.Peek())
	}))
	repaint(dial, k.Get)
	repaint(dial, ink.Get)
	return dial
}
