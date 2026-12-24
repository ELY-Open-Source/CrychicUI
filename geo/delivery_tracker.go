package geo

import (
	"fmt"
	"math"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeliveryTrackerOptions word the courier line; ETA formats minutes.
type DeliveryTrackerOptions struct {
	Courier, Role, ETA, Arrived string
	Photo                       *ui.Bitmap
	// Minutes follows; nil is 0.
	Minutes func() int
}

// trip is the checked state of a delivery.
type trip struct {
	route    []Point
	progress float64
	minutes  int
}

// DeliveryTracker moves a courier along a route by progress.
func DeliveryTracker[R ui.ListValue[Point], V ui.FloatValue](route R, progress V, o DeliveryTrackerOptions) ui.Element {
	def(&o.Role, "Your courier")
	def(&o.ETA, "Arriving in %d min")
	def(&o.Arrived, "Delivered")
	path, at, minutes := items[Point](route), num(progress), optional(o.Minutes)
	now := checked(func() trip {
		v := trip{path(), at(), minutes()}
		if len(v.route) < 2 || strings.TrimSpace(o.Courier) == "" || !(v.progress >= 0 && v.progress <= 1) || v.minutes < 0 {
			panic(fmt.Sprintf("geo: DeliveryTracker %q needs a courier, two route points, progress 0 to 1 and minutes >= 0", o.Courier))
		}
		for _, q := range v.route {
			valid("DeliveryTracker", o.Courier, q)
		}
		return v
	})
	done := ui.AnimateTo(func() float32 { return float32(now.Get().progress) }, ui.Smooth)
	arrived := func() bool { return now.Get().progress == 1 }
	return card().Style(clip).Children(func() {
		m := ui.Box().BaseStyle(s.Height(176)).Style(filled).Role(ui.RoleImage).Label(o.Courier)
		m.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) { drawTrip(p, r, now.Peek().route, done.Peek()) }))
		repaint(m, now.Get)
		repaint(m, done.Get)
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12, 16)).Style(filled).Children(func() {
			ui.Box().BaseStyle(row, s.Gap(12)).Style(filled).Children(func() {
				display.Avatar(o.Courier, always(o.Photo)).Style(s.Size(kit.Space(10)), kept)
				ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
					ui.Text(o.Courier).Style(rem(0.86), bold, filled, single)
					kit.Muted(o.Role).Style(rem(0.72), filled, single)
				})
				capped(kit.Numeric(func() string {
					if arrived() {
						return o.Arrived
					}
					return fmt.Sprintf(o.ETA, now.Get().minutes)
				}), 40).Style(rem(0.78), bold, s.TextColor(pick(arrived, s.Palette.Success, s.Palette.Accent)))
			})
			bar := ui.Box().BaseStyle(s.Height(5)).Style(filled, pill, s.Background(s.Palette.SurfaceHover))
			bar.Draw(func(p *ui.Painter, r ui.Rect) {
				ink := s.Palette.Accent
				if now.Peek().progress == 1 {
					ink = s.Palette.Success
				}
				if k := done.Peek(); k > 0 {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * k, H: r.H}, ink, r.H/2)
				}
			})
			repaint(bar, now.Get)
			repaint(bar, done.Get)
		})
	})
}

// drawTrip paints the route and the courier, done along it.
func drawTrip(p *ui.Painter, r ui.Rect, route []Point, done float32) {
	t := p.Theme()
	center, zoom := fit(route, r)
	terrain(p, r, t, center, zoom)
	xs, ys := make([]float32, len(route)), make([]float32, len(route))
	long := func(i int) float32 { return float32(math.Hypot(float64(xs[i]-xs[i-1]), float64(ys[i]-ys[i-1]))) }
	var line ui.Path
	total := float32(0)
	for i, q := range route {
		xs[i], ys[i] = project(center, q, zoom, r)
		if i == 0 {
			line.MoveTo(xs[i], ys[i])
		} else {
			line.LineTo(xs[i], ys[i])
			total += long(i)
		}
	}
	p.StrokePath(&line, t.Space(1.5), t.Text.Alpha(0.22))
	p.StrokePath(line.Trim(0, done), t.Space(1.5), t.Accent)
	// The courier sits done of the way along.
	x, y, left := xs[0], ys[0], done*total
	for i := 1; i < len(route); i++ {
		seg := long(i)
		if left <= seg || i == len(route)-1 {
			f := min(1, left/max(seg, 1e-6))
			x, y = xs[i-1]+(xs[i]-xs[i-1])*f, ys[i-1]+(ys[i]-ys[i-1])*f
			break
		}
		left -= seg
	}
	var start, halo, dot, core ui.Path
	p.FillPath(start.Circle(xs[0], ys[0], t.Space(1.25)), t.Success)
	pin(p, xs[len(xs)-1], ys[len(ys)-1], t.Space(4), t.Danger, t.Background)
	p.FillPath(halo.Circle(x, y, t.Space(4)), t.Accent.Alpha(0.2))
	p.FillPath(dot.Circle(x, y, t.Space(2.25)), t.Background)
	p.FillPath(core.Circle(x, y, t.Space(1.6)), t.Accent)
}
