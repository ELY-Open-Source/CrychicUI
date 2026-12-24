package geo

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Point is a place in degrees.
type Point struct{ Lat, Lng float64 }

// View is a map's center and zoom.
type View struct {
	Center Point
	Zoom   float64
}

// MapPin is a named place painted on a map.
type MapPin struct {
	ID, Name string
	At       Point
}

// MapCanvasOptions size and word the map; zoom 10 to 18.
type MapCanvasOptions struct {
	Label, ZoomIn, ZoomOut string
	Height                 float32
	MinZoom, MaxZoom       float64
	Units                  Units
}

// MapCanvas is a drawn map; drag pans; cue Tick.
func MapCanvas[V ui.ListValue[MapPin]](view *ui.Signal[View], pins V, o MapCanvasOptions) ui.Element {
	def(&o.Label, "Map")
	def(&o.ZoomIn, "Zoom in")
	def(&o.ZoomOut, "Zoom out")
	if o.Height == 0 {
		o.Height = 64
	}
	if o.MinZoom == 0 {
		o.MinZoom = 10
	}
	if o.MaxZoom == 0 {
		o.MaxZoom = 18
	}
	o.Units.fill()
	bad := fmt.Sprintf("geo: MapCanvas %q needs a view zoomed within 3 <= MinZoom < MaxZoom <= 20", o.Label)
	if view == nil || !(o.MinZoom >= 3 && o.MinZoom < o.MaxZoom && o.MaxZoom <= 20) {
		panic(bad)
	}
	now := checked(func() View {
		v := view.Get()
		if !(v.Zoom >= o.MinZoom && v.Zoom <= o.MaxZoom) {
			panic(bad)
		}
		valid("MapCanvas", o.Label, v.Center)
		return v
	})
	list := listed(pins, func(m MapPin) string { return m.ID }, fmt.Sprintf("geo: MapCanvas %q", o.Label), func(all []MapPin) {
		for _, m := range all {
			valid("MapCanvas", m.Name, m.At)
		}
		unique("MapCanvas", column(all, func(m MapPin) string { return m.Name }))
	})
	root := ui.Box().BaseStyle(s.Height(o.Height*4)).
		Style(filled, round(1.5), clip, edge, s.Cursor(s.CursorGrab)).Role(ui.RoleGroup).Label(o.Label)
	kit.Arrive(root, kit.From{Scale: 0.98, Fade: 1}, 0)
	set := func(v View) {
		view.Set(v)
		root.SetChanged()
	}
	panning(root, func(dx, dy float32) {
		v := view.Peek()
		k := scale(v.Zoom)
		lat := min(85, max(-85, v.Center.Lat+float64(dy)/k))
		lng := wrap(v.Center.Lng - float64(dx)/(k*math.Cos(v.Center.Lat*math.Pi/180)))
		if moved := (Point{lat, lng}); moved != v.Center {
			set(View{moved, v.Zoom})
			kit.Log("MapCanvas", "panned")
		}
	})
	zoom := ui.AnimateTo(func() float32 { return float32(now.Get().Zoom) }, ui.Smooth)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		t, center, z := p.Theme(), now.Peek().Center, float64(zoom.Peek())
		kit.Inside(t.Radius*1.5, func(p *ui.Painter, r ui.Rect) {
			terrain(p, r, t, center, z)
			for _, m := range list.all.Peek() {
				x, y := project(center, m.At, z, r)
				pin(p, x, y, t.Space(3), t.Danger, t.Background)
			}
		})(p, r)
	})
	repaint(root, now.Get)
	repaint(root, list.all.Get)
	repaint(root, zoom.Get)
	return root.Children(func() {
		zoomButtons(now, o, set)
		scaleBar(now, o.Units)
	})
}

// panning hands on how far the primary button drags e.
func panning(e ui.Element, move func(dx, dy float32)) {
	var x, y float32
	held := false
	e.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		if held && (ev.Kind == ui.PointerMove || ev.Kind == ui.PointerRelease) && (ev.X != x || ev.Y != y) {
			move(ev.X-x, ev.Y-y)
		}
		held = ev.Kind == ui.PointerPress || held && ev.Kind == ui.PointerMove
		x, y = ev.X, ev.Y
	})
}

// zoomButtons step the zoom until its limits.
func zoomButtons(now *ui.Memo[View], o MapCanvasOptions, set func(View)) {
	ui.Column().BaseStyle(s.Gap(4)).Style(s.Position(s.Absolute), s.Top(kit.Space(2)), s.Right(kit.Space(2))).Children(func() {
		var sides [2]ui.Element
		for i, step := range [2]float64{1, -1} {
			label, mark := o.ZoomIn, "plus"
			if i == 1 {
				label, mark = o.ZoomOut, "minus"
			}
			next := func(v View) float64 { return min(o.MaxZoom, max(o.MinZoom, v.Zoom+step)) }
			b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(32)).Label(label).Style(round(1), edge, plain,
				s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.1)})).
				Disabled(func() bool { return next(now.Get()) == now.Get().Zoom }))
			sides[i] = b.OnClick(func() {
				v := now.Peek()
				if next(v) == v.Zoom {
					return
				}
				v.Zoom = next(v)
				set(v)
				sound.Play(sound.Tick)
				kit.Log("MapCanvas", "zoomed", "zoom", v.Zoom)
				// A side that turns off hands its focus on.
				if next(v) == v.Zoom && b.Focused() {
					sides[1-i].Focus()
				}
			}).Children(func() { glyph(mark, 16) })
		}
	})
}

// scaleBar spans a round distance under 24 spacing units.
func scaleBar(now *ui.Memo[View], u Units) {
	c := ui.Current()
	perDIP := func() float64 { return metersPerDegree / scale(now.Get().Zoom) }
	long := func() float64 {
		best := 10.0
		for _, n := range []float64{20, 50, 100, 200, 500, 1000, 2000, 5000, 10000, 20000, 50000} {
			if n/perDIP() <= float64(c.Theme().Space(24)) {
				best = n
			}
		}
		return best
	}
	ui.Column().BaseStyle(s.Gap(2), s.Padding(4, 6)).Style(s.Position(s.Absolute), s.Left(kit.Space(2)), s.Bottom(kit.Space(2)),
		round(1), s.Background(s.Palette.Background.Alpha(0.85))).Children(func() {
		capped(ui.Text(func() string { return span(long(), false, u) }), 30).Style(rem(0.66), bold).
			ContentTransition(ui.ContentTransition{})
		wide := ui.AnimateTo(func() float32 { return float32(long() / perDIP()) }, ui.Smooth)
		ui.Box().BaseStyle(s.Height(3)).Style(pill, s.Background(s.Palette.Text), s.Width(wide.Get))
	})
}
