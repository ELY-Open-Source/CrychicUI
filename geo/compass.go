package geo

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CompassOptions word the compass; Points run from N clockwise.
type CompassOptions struct {
	Label, Degrees string
	Points         [8]string
}

// Compass is a dial; its needle turns the short way.
func Compass[V ui.FloatValue](heading V, o CompassOptions) ui.Element {
	def(&o.Label, "Heading")
	def(&o.Degrees, "%d°")
	for i, d := range [8]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"} {
		def(&o.Points[i], d)
	}
	read := num(heading)
	h := checked(func() float64 {
		v := read()
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(fmt.Sprintf("geo: Compass %q needs a finite heading, got %v", o.Label, v))
		}
		return math.Mod(math.Mod(v, 360)+360, 360)
	})
	// shown is unwrapped, so 350 to 10 turns 20 degrees.
	shown := h.Peek()
	angle := ui.AnimateTo(func() float32 {
		d := math.Mod(h.Get()-shown, 360)
		if d > 180 {
			d -= 360
		} else if d < -180 {
			d += 360
		}
		shown += d
		return float32(shown)
	}, ui.Smooth)
	root := ui.Column().BaseStyle(s.Gap(8), s.Align(s.Center)).Style(kept).Role(ui.RoleGroup).Label(o.Label)
	kit.Arrive(root, kit.From{Scale: 0.92, Fade: 1}, 0)
	return root.Children(func() {
		dial := ui.Box().BaseStyle(s.Size(160)).Style(kept, pill, edge, s.Background(s.Palette.Background),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.08)}))
		dial.Draw(func(p *ui.Painter, r ui.Rect) { drawDial(p, r, float64(angle.Peek())) })
		repaint(dial, angle.Get)
		dial.Children(func() {
			for i, xy := range [4][2]float32{{0.5, 0.2}, {0.8, 0.5}, {0.5, 0.8}, {0.2, 0.5}} {
				ink := s.Palette.TextMuted
				if i == 0 {
					ink = s.Palette.Danger
				}
				ui.Box().BaseStyle(centered, s.Size(24)).Style(inset(40*xy[1]-3, 40*xy[0]-3)).Children(func() {
					ui.Text(o.Points[i*2]).Style(rem(0.74), bold, s.TextColor(ink), kept, s.SingleLine(true))
				})
			}
		})
		ui.Box().BaseStyle(row, s.Gap(6)).Children(func() {
			capped(kit.Numeric(func() string { return fmt.Sprintf(o.Degrees, int(math.Round(h.Get()))%360) }), 30).
				Style(rem(1.3), bold)
			capped(ui.Text(func() string { return o.Points[int(math.Round(h.Get()/45))%8] }), 16).
				Style(rem(0.9), bold, s.TextColor(s.Palette.Danger)).ContentTransition(ui.ContentTransition{})
		})
	})
}

// drawDial paints ticks, the needle at degrees and its hub.
func drawDial(p *ui.Painter, r ui.Rect, degrees float64) {
	t := p.Theme()
	cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2
	for i := range 36 {
		a := float64(i) * 10 * math.Pi / 180
		in := rad - t.Space(1.5)
		if i%9 == 0 {
			in = rad - t.Space(3)
		}
		var tick ui.Path
		tick.MoveTo(cx+in*float32(math.Sin(a)), cy-in*float32(math.Cos(a))).
			LineTo(cx+(rad-t.Space(0.5))*float32(math.Sin(a)), cy-(rad-t.Space(0.5))*float32(math.Cos(a)))
		p.StrokePath(&tick, 1, t.TextMuted.Alpha(0.5))
	}
	a := degrees * math.Pi / 180
	sin, cos := float32(math.Sin(a)), float32(math.Cos(a))
	at := func(along, across float32) (float32, float32) {
		return cx + along*sin + across*cos, cy - along*cos + across*sin
	}
	needle := func(tip float32, ink s.Color) {
		var half ui.Path
		x0, y0 := at(tip, 0)
		x1, y1 := at(0, t.Space(2))
		x2, y2 := at(0, -t.Space(2))
		half.MoveTo(x0, y0).LineTo(x1, y1).LineTo(x2, y2).Close()
		p.FillPath(&half, ink)
	}
	needle(rad*0.62, t.Danger)
	needle(-rad*0.62, t.TextMuted.Alpha(0.6))
	var hub ui.Path
	p.FillPath(hub.Circle(cx, cy, t.Space(1.5)), t.Text)
}
