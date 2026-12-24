package choice

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	drawIn = ui.Animation{Duration: 160 * time.Millisecond}
	quick  = ui.Animation{Duration: 120 * time.Millisecond}

	// An element keeps one Animate.
	snappy  = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	quickly = ui.Animate(&ui.Transition{Animation: quick})
	bouncy  = ui.Animate(&ui.Transition{Animation: ui.Bouncy})

	// BaseStyle replaces a base's own row, so it is restated.
	line    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true))
	across  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	center  = s.Of(line, s.Justify(s.Center))
	stacked = s.Of(s.Direction(s.Vertical), s.NoShrink(true))
	small   = s.Of(s.Size(16, 16), s.NoShrink(true))
	bold    = s.FontWeight(s.Bold)
	single  = s.SingleLine(true)
	round   = s.Radius(999)
	cover   = s.Of(s.Position(s.Absolute), s.Insets(0))

	wrapped = s.Of(s.Direction(s.Horizontal), s.NoShrink(true), s.Wrap(true), s.Gap(8))
	pill    = s.Of(center, s.Padding(4, 12))

	markBase = s.Of(s.Size(16, 16), s.NoShrink(true))
	markLook = s.Of(snappy, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.GroupHover(s.BorderColor(s.Palette.Accent)))
	markOn = s.Of(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))
)

// unit converts on to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// follow animates to 1 while on holds; nil never does.
func follow(on func() bool, a ui.Animation) *ui.Animated {
	if on == nil {
		return ui.NewAnimated(0, a)
	}
	return ui.AnimateTo(func() float32 { return unit(on()) }, a)
}

// box strokes its check mark in; mixed may be nil.
func box(on, mixed func() bool) {
	lit := on
	if mixed != nil {
		lit = func() bool { return on() || mixed() }
	}
	drawn, dash, half := follow(lit, drawIn), follow(mixed, ui.Snappy), kit.Space(0.5)
	b := ui.Box().BaseStyle(markBase).Style(markLook, s.Radius(kit.Space(1)), s.When(lit, markOn))
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		mark(p, r, drawn.Peek(), dash.Peek(), ui.Untrack(half), s.Palette.AccentText)
	})
	ui.Effect(func() {
		drawn.Get()
		dash.Get()
		half()
		b.Repaint()
	})
}

// mark strokes a check, part drawn, morphed toward a dash.
func mark(p *ui.Painter, r ui.Rect, drawn, dash, width float32, col s.Color) {
	if drawn <= 0 {
		return
	}
	check := [3][2]float32{{0.22, 0.52}, {0.42, 0.71}, {0.78, 0.31}}
	flat := [3][2]float32{{0.25, 0.5}, {0.5, 0.5}, {0.75, 0.5}}
	var pts [3][2]float32
	for i := range pts {
		pts[i] = [2]float32{
			r.X + r.W*(check[i][0]+(flat[i][0]-check[i][0])*dash),
			r.Y + r.H*(check[i][1]+(flat[i][1]-check[i][1])*dash),
		}
	}
	a, b := span(pts[0], pts[1]), span(pts[1], pts[2])
	left := (a + b) * min(drawn, 1)
	stroke := [][2]float32{pts[0]}
	if left <= a {
		stroke = append(stroke, along(pts[0], pts[1], left/a))
	} else {
		stroke = append(stroke, pts[1], along(pts[1], pts[2], (left-a)/b))
	}
	p.StrokePolyline(stroke, width, col)
}

func span(a, b [2]float32) float32 {
	return float32(math.Hypot(float64(b[0]-a[0]), float64(b[1]-a[1])))
}

func along(a, b [2]float32, f float32) [2]float32 {
	return [2]float32{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f}
}

// dot is a radio circle whose center springs in.
func dot(on func() bool) {
	k, size := follow(on, ui.Bouncy), kit.Space(1.5)
	d := ui.Box().BaseStyle(markBase).Style(markLook, s.Radius(999), s.When(on, markOn))
	d.DrawOver(func(p *ui.Painter, r ui.Rect) {
		w := ui.Untrack(size) * max(k.Peek(), 0)
		p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + (r.H-w)/2, W: w, H: w}, s.Palette.AccentText, w/2)
	})
	ui.Effect(func() {
		k.Get()
		size()
		d.Repaint()
	})
}

var (
	trackBase = s.Of(s.Size(36, 20), s.NoShrink(true))
	knobBase  = s.Size(16, 16)
	knobLook  = s.Of(snappy, s.Position(s.Absolute), s.Radius(999), s.Background(s.Palette.AccentText),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.25)}))
)

// trackColor is a switch track's color, following the theme.
func trackColor(on func() bool) s.Attr {
	c := ui.Current()
	return s.Background(func() s.Color {
		if on() {
			return s.Palette.Accent
		}
		t := c.Theme()
		return t.Border.Mix(t.Text, 0.15)
	})
}

// slid moves a knob by travel while on holds.
func slid(on func() bool, travel func() float32) s.Attr {
	return s.X(func() float32 { return travel() * unit(on()) })
}

// track is a switch track whose knob springs across.
func track(on func() bool) {
	in := kit.Space(0.5)
	ui.Box().BaseStyle(trackBase).Style(snappy, s.Radius(999), trackColor(on)).Children(func() {
		ui.Box().BaseStyle(knobBase).Style(knobLook, s.Top(in), s.Left(in), slid(on, kit.Space(4)))
	})
}

// edited plays cue and runs log on user edits.
func edited(e ui.Element, cue sound.Cue, log func()) ui.Element {
	return kit.OnChange(e, cue).OnChange(log)
}

// picker is a radio group that reports its radios' picks.
func picker(log func(), radios func(heard func(radio ui.Element) ui.Element)) ui.Element {
	var root ui.Element
	root = ui.RadioGroup(func() {
		radios(func(radio ui.Element) ui.Element {
			return edited(radio, sound.Select, func() {
				root.SetChanged()
				log()
			})
		})
	})
	return root
}

// toggled is a toggle whose state the caller derives.
func toggled(role ui.AccessRole, on func() bool, flip func()) ui.Element {
	return kit.OnClick(ui.ButtonBase().Role(role).Checked(on), sound.Toggle, flip)
}

// corner follows the theme's radius, units of spacing and dips.
func corner(units, dips float32) func() float32 {
	c := ui.Current()
	return func() float32 {
		t := c.Theme()
		return max(0, t.Radius+t.Space(units)+dips)
	}
}
