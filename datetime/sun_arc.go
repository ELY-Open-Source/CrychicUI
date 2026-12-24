package datetime

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SunArc moves the sun along an arc, sunrise to sunset.
func SunArc(sunrise, sunset func() time.Time) ui.Element {
	const bad = "datetime: SunArc needs a sunset after its sunrise"
	if sunrise == nil || sunset == nil {
		panic(bad)
	}
	where := regional()
	at := func(x func() time.Time) func() string { return func() string { return where().write(x(), "jm") } }
	// The sun moves once a minute, on the minute.
	part := timed(func(now time.Time) (float32, time.Time) {
		rise, down := sunrise(), sunset()
		if !down.After(rise) {
			panic(bad)
		}
		now = now.Truncate(time.Minute)
		span, next := down.Sub(rise), time.Time{}
		if now.Before(down) {
			next = now.Add(time.Minute)
		}
		return float32(min(max(now.Sub(rise), 0), span)) / float32(span), next
	})
	root := ui.Column().BaseStyle(s.Gap(4)).Style(start).Role(ui.RoleMeter).
		Label(func() string { return at(sunrise)() + " – " + at(sunset)() }).
		Range(0, 1, func() float64 { return float64(part()) })
	return root.Children(func() {
		arc, shown := ui.Box().BaseStyle(s.Size(168, 96)), ui.AnimateTo(part, ui.Smooth)
		arc.Draw(func(p *ui.Painter, r ui.Rect) {
			pad, f := r.H/8, shown.Peek()
			rad := min(r.W/2-pad, r.H-2*pad)
			cx, cy := r.X+r.W/2, r.Y+r.H-pad
			path := func() *ui.Path {
				var l ui.Path
				for i := 0; i <= 48; i++ {
					a := math.Pi * (1 - float64(i)/48)
					x, y := cx+rad*float32(math.Cos(a)), cy-rad*float32(math.Sin(a))
					if i == 0 {
						l.MoveTo(x, y)
					} else {
						l.LineTo(x, y)
					}
				}
				return &l
			}
			segment(p, r.X+pad, cy, r.X+r.W-pad, cy, 1, s.Palette.Border)
			p.StrokePath(path(), 1, s.Palette.Border)
			if f > 0 {
				p.StrokePath(path().Trim(0, f), r.H/32, s.Palette.Warning)
			}
			sun := s.Palette.TextMuted
			if up := ui.Untrack(part); up > 0 && up < 1 {
				sun = s.Palette.Warning
			}
			a := math.Pi * (1 - float64(f))
			var dot ui.Path
			p.FillPath(dot.Circle(cx+rad*float32(math.Cos(a)), cy-rad*float32(math.Sin(a)), r.H/12), sun)
		})
		ui.Effect(func() {
			shown.Get()
			part()
			arc.Repaint()
		})
		ui.Row().BaseStyle(apart).Style(wide).Children(func() {
			kit.Muted(at(sunrise))
			kit.Muted(at(sunset))
		})
	})
}
