package geo

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GeofenceOptions word the fence; radii run Min to Max meters.
type GeofenceOptions struct {
	Label          string
	Min, Max, Step float64
	Imperial       bool
	Units          Units
}

// Geofence sizes a radius with a slider; cue Tick.
func Geofence(center func() Point, radius *ui.Signal[float64], o GeofenceOptions) ui.Element {
	def(&o.Label, "Radius")
	if o.Min == 0 {
		o.Min = 100
	}
	if o.Max == 0 {
		o.Max = 2000
	}
	if o.Step == 0 {
		o.Step = 50
	}
	o.Units.fill()
	if !(o.Min > 0 && o.Max > o.Min && o.Max <= 1e6 && o.Step > 0 && o.Step <= o.Max-o.Min && (o.Max-o.Min)/o.Step <= 1e4) {
		panic(fmt.Sprintf("geo: Geofence %q needs 0 < Min < Max <= 1,000 km and 1 to 10,000 steps", o.Label))
	}
	bad := fmt.Sprintf("geo: Geofence %q needs a radius from %v to %v", o.Label, o.Min, o.Max)
	if radius == nil {
		panic(bad)
	}
	size := checked(func() float64 {
		v := radius.Get()
		if !(v >= o.Min && v <= o.Max) {
			panic(bad)
		}
		return v
	})
	if center == nil {
		center = always(Point{math.NaN(), math.NaN()})
	}
	middle := checked(func() Point {
		at := center()
		valid("Geofence", o.Label, at)
		return at
	})
	length := func(m float64) string { return span(m, o.Imperial, o.Units) }
	root := card(s.Gap(12), s.Padding(16))
	return root.Children(func() {
		ui.Box().BaseStyle(row, s.Gap(12)).Style(filled).Children(func() {
			tile(always("locate-fixed"), always(s.Palette.Accent), 9)
			ui.Text(o.Label).Style(rem(0.9), bold, rest, s.SingleLine(true))
			capped(kit.Numeric(func() string { return length(size.Get()) }), 40).Style(rem(0.9), bold, accent)
		})
		fenceMap(o, middle, size)
		ui.Box().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			end := func(m float64) { capped(kit.Muted(length(m)), 16).Style(rem(0.7)) }
			end(o.Min)
			fenceSlider(o, radius, func() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Geofence", "radius", "meters", int(math.Round(radius.Peek())))
			})
			end(o.Max)
		})
	})
}

// fenceSlider edits radius in steps; edited hears each new one.
func fenceSlider(o GeofenceOptions, radius *ui.Signal[float64], edited func()) {
	c := ui.Current()
	// at is raw while dragged; StepSlider would add tick marks.
	at := ui.NewSignal(radius.Peek())
	ui.Watch(radius.Get, func(v, _ float64) { at.Set(v) })
	set := func(v float64) {
		v = o.Min + math.Round((v-o.Min)/o.Step)*o.Step
		v = max(o.Min, min(o.Max, math.Round(v*1e9)/1e9))
		at.Set(v)
		if v != radius.Peek() {
			radius.Set(v)
			edited()
		}
	}
	slider := ui.Slider(at, o.Min, o.Max).Label(o.Label).Style(rest)
	slider.OnChange(func() { set(at.Peek()) })
	slider.OnKey(func(k ui.KeyEvent) bool {
		by := 0.0
		switch k.Key {
		case ui.KeyRight, ui.KeyUp:
			by = o.Step
		case ui.KeyLeft, ui.KeyDown:
			by = -o.Step
		}
		if by == 0 || k.Mods != 0 {
			return false
		}
		if c.Direction() == ui.RightToLeft && (k.Key == ui.KeyLeft || k.Key == ui.KeyRight) {
			by = -by
		}
		set(radius.Peek() + by)
		return true
	})
}

// fenceMap draws the fence, at most 45% of the box.
func fenceMap(o GeofenceOptions, center *ui.Memo[Point], radius *ui.Memo[float64]) {
	wide := ui.AnimateTo(func() float32 { return float32(radius.Get()) }, ui.Smooth)
	m := ui.Box().BaseStyle(s.Height(192)).Style(filled, round(1), edge).Role(ui.RoleImage).Label(o.Label)
	m.Draw(func(p *ui.Painter, r ui.Rect) {
		t, at := p.Theme(), center.Peek()
		kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			k := float64(min(r.W, r.H)) * 0.45 / (o.Max / metersPerDegree)
			zoom := math.Log2(k * 360 / 256)
			terrain(p, r, t, at, zoom)
			x, y := project(at, at, zoom, r)
			var fence ui.Path
			fence.Circle(x, y, float32(float64(wide.Peek())/metersPerDegree*k))
			p.FillPath(&fence, t.Accent.Alpha(0.16))
			p.StrokePath(&fence, t.Space(0.5), t.Accent)
			pin(p, x, y, t.Space(3.5), t.Accent, t.Background)
		})(p, r)
	})
	repaint(m, center.Get)
	repaint(m, wide.Get)
}
