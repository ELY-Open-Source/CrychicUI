package learn

import (
	"math"
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	fullLine = s.Of(filled, s.MinWidth(0), s.SingleLine(true))
	restLine = s.Of(flexible, s.SingleLine(true))
	middle   = s.TextAlign(s.Center)
	bold     = s.FontWeight(s.Bold)
	round    = s.Radius(999)
	muted    = s.TextColor(s.Palette.TextMuted)
	eased    = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	stackBase = s.Of(s.Gap(12), s.Padding(16))
	noteBase  = s.Of(s.Gap(4), s.Padding(10, 12))
	cardLook  = s.Of(filled, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)}))
	accentLook = s.Of(round, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover)))
	quietLook = s.Of(kept, round, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)))

	popping = kit.From{Scale: 0.7, Fade: 1}
	rising  = kit.From{Y: 6, Fade: 1}
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// always is an ink that never changes.
func always(ink s.Color) func() s.Color { return func() s.Color { return ink } }

// blend follows the theme's mix of two palette colors.
func blend(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(from).Mix(t.Resolve(to), k)
	}
}

// fill is base, over on hover; lit puts ink instead.
func fill(base, over s.Color, lit func() bool, ink func() s.Color) s.Attr {
	return s.Dynamic(func() s.Attr {
		if lit() {
			return s.Background(ink())
		}
		return s.Of(s.Background(base), s.Hover(s.Background(over)))
	})
}

// faint is ink at alpha a.
func faint(ink func() s.Color, a float32) func() s.Color {
	return func() s.Color { return ink().Alpha(a) }
}

// inked is ink while lit, else plain.
func inked(lit func() bool, ink func() s.Color, plain s.Color) func() s.Color {
	return func() s.Color {
		if lit() {
			return ink()
		}
		return plain
	}
}

// glyph is a Lucide icon size DIP square.
func glyph[V ui.StringValue](name V, size float32) ui.Element {
	var el ui.Element
	if read, ok := any(name).(func() string); ok {
		el = ui.Icon(func() *ui.SVG { return icon.Must(read()) })
	} else {
		el = ui.Icon(icon.Must(reflect.ValueOf(name).String()))
	}
	return el.Style(s.Size(size), kept)
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	root := ui.Column().BaseStyle(base...).Style(cardLook, s.Radius(kit.Radius(1.5)))
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}

// tile is a tinted icon square, units spaces wide.
func tile(mark string, ink s.Color, units float32) ui.Element {
	box := ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept, s.Radius(kit.Radius(1)), s.TextColor(ink),
		s.Background(ink.Alpha(0.12)))
	return box.Children(func() { glyph(mark, 16).Style(s.Size(kit.Space(units / 2))) })
}

// disc is a round badge, units spaces wide.
func disc(units float32) ui.Element {
	return ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept, round)
}

// drawIn goes from 0 to 1 once.
func drawIn(d, delay time.Duration) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Delay: delay})
}

// popped grows e to scale while on.
func popped(e ui.Element, on func() bool, scale float32) ui.Element {
	size := ui.AnimateTo(either(on, scale, 1), ui.Bouncy)
	return e.Style(ui.LivePose(ui.AnimatedPose{Scale: size}))
}

// chevron turns over while open.
func chevron(open func() bool) {
	glyph("chevron-down", 16).Style(muted, eased, s.When(open, s.Rotate(180)))
}

// repaint draws e again as reads change.
func repaint(e ui.Element, reads func()) {
	ui.Effect(func() {
		reads()
		e.Repaint()
	})
}

func within(v float64) float64 { return max(0, min(1, v)) }

// meter is a bar filled to share in ink.
func meter[V ui.StringValue](label V, share func() float64, ink func() s.Color) {
	level := func() float64 { return within(share()) }
	bar := ui.Box().BaseStyle(s.Height(6)).Style(filled, round, s.Background(s.Palette.SurfaceHover)).
		Role(ui.RoleMeter).Label(label).Range(0, 1, level)
	grow := drawIn(600*time.Millisecond, 0)
	at := ui.AnimateTo(func() float32 { return float32(level()) }, ui.Smooth)
	col := ui.AnimateColorTo(ink, ui.Snappy)
	repaint(bar, func() { grow.Get(); at.Get(); col.Get() })
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * at.Peek(), H: r.H}, col.Peek(), 999)
	}))
}

// dial is a ring, units spaces wide, with an arc.
func dial(units float32, share func() float64, ink func() s.Color, inside func()) ui.Element {
	level := func() float64 { return within(share()) }
	d := ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept).Role(ui.RoleMeter).Range(0, 1, level)
	grow := drawIn(700*time.Millisecond, 0)
	at := ui.AnimateTo(func() float32 { return float32(level()) }, ui.Smooth)
	col := ui.AnimateColorTo(ink, ui.Snappy)
	repaint(d, func() { grow.Get(); at.Get(); col.Get() })
	d.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		arc(p, r, 0.1, grow.Peek()*at.Peek(), col.Peek())
	}))
	return d.Children(inside)
}

// arc strokes a ring track and a share of it.
func arc(p *ui.Painter, r ui.Rect, thick, share float32, ink s.Color) {
	w := r.W * thick
	path := ring(r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2)
	p.StrokePath(path, w, s.Palette.SurfaceHover)
	if share > 0 {
		p.StrokePath(path.Trim(0, share), w, ink)
	}
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// star is a filled five-point star inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer, inner := min(r.W, r.H)/2, min(r.W, r.H)/5
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		th := float64(i) * math.Pi / 5
		x, y := cx+rad*float32(math.Sin(th)), cy-rad*float32(math.Cos(th))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}

// rating draws five stars filled to score of 5.
func rating(label string, score func() float64) {
	now := ui.NewMemo(score)
	stars := ui.Box().BaseStyle(across, s.Gap(2.1)).Style(kept).Role(ui.RoleMeter).Label(label).Range(0, 5, now)
	stars.Children(func() {
		for i := range 5 {
			one := ui.Box().BaseStyle(s.Size(14)).Style(kept)
			repaint(one, func() { now.Get() })
			one.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(star(r), s.Palette.TextMuted.Alpha(0.25))
				if part := float32(within(now.Peek() - float64(i))); part > 0 {
					p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * part, H: r.H}, 0, func() { p.FillPath(star(r), s.Palette.Warning) })
				}
			})
		}
	})
}

// verdict is the answer's mark, word and reason.
func verdict(right func() bool, yes, no string, why func() string) {
	ink := either(right, s.Palette.Success, s.Palette.Danger)
	note := ui.Column().BaseStyle(noteBase).Style(filled, s.Radius(kit.Radius(1)), s.Background(faint(ink, 0.1)))
	kit.Arrive(note, rising, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(6)).Style(s.TextColor(ink)).Children(func() {
			glyph(either(right, "circle-check", "circle-x"), 16)
			ui.Text(either(right, yes, no)).Style(rem(0.85), bold, s.MinWidth(0), s.SingleLine(true))
		})
		ui.Show(func() bool { return why() != "" }, func() {
			ui.Text(why).Style(rem(0.78), filled, s.TextColor(blend(s.Palette.Text, s.Palette.TextMuted, 0.3)))
		})
	})
}

// tally is a chip of progress, then one of success.
func tally(done func() bool, count func() string, word string) {
	ui.Show(done, func() { kit.Arrive(kit.Chip(word, s.Palette.Success), popping, 0) },
		func() { kit.Chip(count, s.Palette.Accent) })
}
