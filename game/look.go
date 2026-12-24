package game

import (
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
	bold     = s.FontWeight(s.Bold)
	mono     = s.Font("monospace")
	pill     = s.Radius(999)
	placed   = s.Position(s.Absolute)
	eased    = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	stageBase = s.Of(s.Gap(16), s.Padding(20, 16), s.Align(s.Center))
	cardLook  = s.Of(filled, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)}))
	quietLook = s.Of(kept, pill, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	solidLook = s.Of(kept, pill, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover)))

	popping = kit.From{Scale: 0.7, Fade: 1}
	// fading is Smooth for what moves nothing.
	fading = ui.Animation{Duration: ui.Smooth.Duration, Ease: ui.Smooth.Ease, Spring: ui.Smooth.Spring, NonMotion: true}
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// mixed resolves the theme's from and to, k toward to.
func mixed(t *ui.Theme, from, to s.Color, k float32) s.Color {
	return t.Resolve(from).Mix(t.Resolve(to), k)
}

// blend follows the theme's mix of two palette colors.
func blend(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color { return mixed(c.Theme(), from, to, k) }
}

// fill is a background at rest and under the pointer.
func fill(rest, over func() s.Color) s.Attr {
	return s.Dynamic(func() s.Attr { return s.Of(s.Background(rest()), s.Hover(s.Background(over()))) })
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

// inked colors a glyph.
func inked(ink s.Color) s.Attr { return s.TextColor(ink) }

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	root := ui.Column().BaseStyle(base...).Style(cardLook, s.Radius(kit.Radius(1.5)))
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}

// tile is a tinted icon square, units spaces wide.
func tile[V ui.StringValue](mark V, ink func() s.Color, units float32) ui.Element {
	box := ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept, s.Radius(kit.Radius(1)), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) }))
	return box.Children(func() { glyph(mark, 16).Style(s.Size(kit.Space(units / 2))) })
}

// turnIn eases e in from a scale and turn.
func turnIn(e ui.Element, scale, degrees, opacity float32) ui.Element {
	ease := func(from, to float32, fade bool) *ui.Animated {
		return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: 200 * time.Millisecond, Value: to, Ease: ui.EaseOut}},
			ui.KeyframeOptions{NonMotion: fade})
	}
	return e.Style(ui.LivePose(ui.AnimatedPose{Scale: ease(scale, 1, false), Rotate: ease(degrees, 0, false)}),
		ui.LiveOpacity(ease(opacity, 1, true)))
}

// shown fades e as on follows; it keeps its place.
func shown(e ui.Element, on func() bool) ui.Element {
	return e.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return unit(on()) }, fading)))
}

// steady is an ink that never changes.
func steady(ink s.Color) ui.Reader[s.Color] { return ui.NewSignal(ink) }

// repaint paints e again as what get reads changes.
func repaint[T any](e ui.Element, get func() T) {
	ui.Effect(func() {
		get()
		e.Repaint()
	})
}

// bounce returns a scale and what bumps it to peak.
func bounce(peak float32) (*ui.Animated, func()) {
	at, later := ui.NewAnimated(1, ui.Bouncy), timer()
	return at, func() {
		at.Set(peak)
		later(120*time.Millisecond, func() { at.Set(1) })
	}
}

// pulse runs 0 to 1 each period while on.
func pulse(on func() bool, period time.Duration) *ui.Animated {
	at := ui.NewAnimated(0, ui.Animation{})
	ui.Watch(on, func(beat, _ bool) {
		if !beat {
			at.Jump(0)
			return
		}
		at.Play([]ui.Keyframe{{}, {At: period, Value: 1, Ease: ui.EaseInOut}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
	})
	return at
}

// bar is filled to share in ink, units spaces high.
func bar(share func() float64, ink ui.Reader[s.Color], units float32) ui.Element {
	b := ui.Box().BaseStyle(s.Height(4*units)).Style(filled, pill, s.Background(s.Palette.SurfaceHover))
	grow := ui.Keyframes([]ui.Keyframe{{}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	at := ui.AnimateTo(func() float32 { return float32(max(0, min(1, share()))) }, ui.Smooth)
	repaint(b, grow.Get)
	repaint(b, at.Get)
	repaint(b, ink.Get)
	return b.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * at.Peek(), H: r.H}, ink.Peek(), 999)
	}))
}

// meter is a bar named label.
func meter[V ui.StringValue](label V, share func() float64, ink ui.Reader[s.Color], units float32) ui.Element {
	return bar(share, ink, units).Role(ui.RoleMeter).Label(label).Range(0, 1, share)
}

// action is a solid pill that runs fn.
func action(label, mark string, fn func()) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Gap(6), s.Padding(8, 20)).Style(solidLook)).
		Label(label).OnClick(fn)
	return b.Children(func() {
		glyph(mark, 16)
		ui.Text(label).Style(rem(0.85), bold, kept)
	})
}

// stars draws n of three stars, units spaces wide.
func stars(n func() int, units float32) {
	ui.Box().BaseStyle(across, s.Gap(0.6*units)).Children(func() {
		for i := range 3 {
			on := ui.NewMemo(func() bool { return i < n() })
			b := ui.Box().BaseStyle(s.Size(4 * units)).Style(kept)
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				if on.Peek() {
					p.FillPath(star(r), s.Palette.Warning)
				} else {
					p.FillPath(star(r), s.Palette.TextMuted.Alpha(0.25))
				}
			})
			repaint(b, on.Get)
		}
	})
}
