// Package feedback holds alerts, progress, loaders and states.
package feedback

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	// BaseStyle replaces a Row's own direction and centering.
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	atTop    = s.Of(s.Direction(s.Horizontal), s.Align(s.Start))
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled   = s.Width(s.Fill)
	bold     = s.FontWeight(s.Bold)
	atStart  = s.AlignSelf(s.Start)
	over     = s.Of(s.Position(s.Absolute), s.Insets(0))
	// lane lies over its parent from the start on.
	lane = s.Of(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0))

	quick = ui.Animation{Duration: 120 * time.Millisecond}
	eased = ui.Animate(&ui.Transition{Animation: quick, Colors: true})
	gone  = ui.Animation{Duration: 200 * time.Millisecond}

	fade     = leaving(gone, s.Opacity(0))
	collapse = leaving(gone, s.Collapse(true), s.Opacity(0))

	grow  = []ui.Keyframe{{Value: 0}, {At: 320 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}
	shake = []ui.Keyframe{
		{Value: 0}, {At: 70 * time.Millisecond, Value: -6}, {At: 140 * time.Millisecond, Value: 6},
		{At: 210 * time.Millisecond, Value: -4}, {At: 280 * time.Millisecond, Value: 4}, {At: 350 * time.Millisecond, Value: 0},
	}

	// moves loops a pose, fades an opacity.
	moves = ui.KeyframeOptions{Repeat: ui.RepeatForever}
	fades = ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true}

	buttonBase = s.Of(across, s.Justify(s.Center), s.Padding(6, 12))
	quietLook  = s.Of(s.NoShrink(true), s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)))
	strongLook = s.Of(s.NoShrink(true), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)))
	plainLook = s.Of(s.NoShrink(true), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	crossBase = s.Of(across, s.Justify(s.Center), s.Size(28, 28))
	crossLook = s.Of(s.NoShrink(true), s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.Text.Alpha(0.08))))
)

// leaving eases every change and plays exit as it goes.
func leaving(a ui.Animation, exit ...s.Attr) s.Attr {
	return s.Of(ui.Animate(&ui.Transition{Animation: a, Colors: true, Opacity: true, Shadow: true, Pose: true, Position: true, Size: true}),
		s.Exit(exit...))
}

func def(v *string, d string) {
	if *v == "" {
		*v = d
	}
}

// look is a tone's color and Lucide icon.
func look(tone Tone) (s.Color, string) {
	switch tone {
	case ToneInfo:
		return s.Palette.Accent, "info"
	case ToneSuccess:
		return s.Palette.Success, "circle-check"
	case ToneWarning:
		return s.Palette.Warning, "triangle-alert"
	case ToneDanger:
		return s.Palette.Danger, "circle-x"
	}
	panic("feedback: unknown tone")
}

// mix follows from, blended k of the way to to.
func mix(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(from).Mix(t.Resolve(to), k)
	}
}

// rounder follows the theme's radius and 2 DIP more.
func rounder() func() float32 {
	c := ui.Current()
	return func() float32 { return c.Theme().Radius + 2 }
}

// unit converts on to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// glyph is a Lucide icon 16 DIP square.
func glyph(name string) ui.Element { return ui.Icon(icon.Must(name)).Style(s.Size(16, 16)) }

// button is a quiet action button that presses in.
func button(label string, primary bool, fn func()) ui.Element {
	look := quietLook
	if primary {
		look = strongLook
	}
	b := kit.Press(ui.ButtonBase().BaseStyle(buttonBase).Style(look, s.Radius(kit.Radius(1))).Label(label))
	return kit.OnClick(b, sound.Tap, fn).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}

// closer is a small cross button.
func closer(label string, fn func()) ui.Element { return cross(ui.ButtonBase().Label(label), fn) }

// cross makes b a small cross button that runs fn.
func cross(b ui.Element, fn func()) ui.Element {
	kit.Press(b.BaseStyle(crossBase).Style(crossLook, s.Radius(kit.Radius(1))))
	return kit.OnClick(b, sound.Close, fn).Children(func() { glyph("x") })
}

// pulse loops a pose between two values for ever.
func pulse(from, to float32, d time.Duration, ease ui.Easing) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: d, Value: to, Ease: ease}}, moves)
}

// glow is pulse for an opacity, which Reduce Motion keeps.
func glow(from, to float32, d time.Duration, ease ui.Easing) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: d, Value: to, Ease: ease}}, fades)
}

// pulseWhile loops as loop says while on, else it rests.
func pulseWhile(on func() bool, loop ui.KeyframeOptions, rest, from, to float32, d time.Duration, ease ui.Easing) *ui.Animated {
	x := ui.NewAnimated(rest, ui.Animation{})
	ui.Watch(on, func(on, _ bool) {
		if !on {
			x.Jump(rest)
			return
		}
		x.Jump(from)
		x.Play([]ui.Keyframe{{Value: from}, {At: d, Value: to, Ease: ease}}, loop)
	})
	return x
}

// share is k, 0 to 1, of its parent's width.
func share(k func() float32) s.Attr { return s.Width(func() s.Length { return s.Percent(100 * k()) }) }

// track is a rounded bar that clips its fill.
func track(height, radius float32) ui.Element {
	return ui.Box().BaseStyle(s.Height(height)).
		Style(filled, s.Radius(kit.Space(radius)), s.Background(s.Palette.Border), s.Overflow(s.Clip))
}

// sheen paints a skeleton block with a band sweeping by.
func sheen(e ui.Element, pill bool) ui.Element {
	base, shine := s.Palette.Text.Alpha(0.07), s.Palette.Text.Alpha(0.13)
	return e.Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		w, radius := p.Theme().Space(60), p.Theme().Radius
		if pill {
			radius = r.H / 2
		}
		view := p.Visible()
		phase := float32(p.Now().UnixMilli()%1600) / 1600
		x := view.X - w + (view.W+2*w)*phase
		p.Fill(r, base, radius)
		p.Clip(r, radius, func() {
			p.FillGradient(ui.Rect{X: x, Y: r.Y, W: w, H: r.H},
				ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{{Color: base, At: 0}, {Color: shine, At: 0.5}, {Color: base, At: 1}}}, 0)
		})
	})
}

// loader is a drawing named label that never ends.
func loader(component, label string, w, h float32, draw func(p *ui.Painter, r ui.Rect)) ui.Element {
	if label == "" {
		panic("feedback: " + component + " needs a label")
	}
	return ui.Box().BaseStyle(s.Size(w, s.Length(h))).Style(s.NoShrink(true)).Role(ui.RoleProgress).Label(label).Range(0, 1, -1).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.AnimationFrame()
			draw(p, r)
		})
}

// ring is a circle's center, radius and line width.
type ring struct{ x, y, r, w float32 }

// ringIn is the ring w wide that r holds.
func ringIn(r ui.Rect, w float32) ring { return ring{r.X + r.W/2, r.Y + r.H/2, r.W/2 - w, w} }

// arc strokes part of the ring, clockwise from deg.
func (g ring) arc(p *ui.Painter, deg, part float32, ink s.Color) {
	var path ui.Path
	path.Circle(0, 0, g.r)
	if part < 1 {
		path.Trim(0, part)
	}
	p.Transform(ui.Rotation(deg).Then(ui.Translation(g.x, g.y)), func() { p.StrokePath(&path, g.w, ink) })
}

// at is the point at angle degrees clockwise from right.
func (g ring) at(r float32, deg float64) (float32, float32) {
	a := deg * math.Pi / 180
	return g.x + r*float32(math.Cos(a)), g.y + r*float32(math.Sin(a))
}

// mirrored tells, once laid out, if e starts right.
func mirrored(e ui.Element) func() bool {
	var mark ui.Element
	e.Children(func() { mark = ui.Box().Style(lane, s.Width(0)) })
	return func() bool { return mark.LayoutBounds().X > e.LayoutBounds().X }
}

// needed panics on a nil v, naming component and label.
func needed(component, label, what string, v any) {
	if kit.IsNil(v) {
		panic(fmt.Sprintf("feedback: %s %q requires non-nil %s", component, label, what))
	}
}
