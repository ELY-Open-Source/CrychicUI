package home

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	row    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	middle = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled = s.Width(s.Fill)
	whole  = s.Of(filled, s.Height(s.Fill))
	rest   = s.Of(s.Grow(1), s.MinWidth(0))
	kept   = s.NoShrink(true)
	bold   = s.FontWeight(s.Bold)
	muted  = s.TextColor(s.Palette.TextMuted)
	pill   = s.Radius(999)
	eased  = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	soft   = s.Background(s.Palette.SurfaceHover.Alpha(0.6))

	cardLook = s.Of(filled, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)}))
	cardBase  = s.Of(s.Gap(12), s.Padding(16))
	lineBase  = s.Of(row, s.Gap(12))
	pairBase  = s.Of(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8))
	trackBase = s.Of(row, s.Size(36, 20))
	roundBase = s.Of(row, s.Justify(s.Center), s.Size(44, 44))
	meterBase = s.Height(6)
	// share splits a row's width evenly among buttons.
	share = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))
	// picked is a chosen button's edge.
	picked = s.Checked(s.BorderColor(s.Palette.Accent))
)

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	root := ui.Column().BaseStyle(base...).Style(cardLook, s.Radius(kit.Radius(1.5)))
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}

// line is text n rem high, cut where it ends.
func line[V ui.StringValue](text V, n float32) ui.Element {
	return ui.Text(text).Style(s.FontSize(kit.Rem(n)), s.MinWidth(0), s.SingleLine(true))
}

// word is text n rem high that keeps its width.
func word[V ui.StringValue](text V, n float32) ui.Element {
	return ui.Text(text).Style(s.FontSize(kit.Rem(n)), kept)
}

// heading stacks a bold name over what under makes.
func heading[V ui.StringValue](name V, n, gap float32, under func()) {
	ui.Column().BaseStyle(s.Gap(gap)).Style(rest).Children(func() {
		line(name, n).Style(bold, filled)
		under()
	})
}

// place is a muted line for a room, if any.
func place(room string) {
	if room != "" {
		line(room, 0.72).Style(muted, filled)
	}
}

// said shows words for key; new ones rise in.
func said[K comparable](key func() K, n float32, words func(K) (string, s.Color)) {
	ui.DynamicOn(key, func(k K) {
		text, ink := words(k)
		kit.Arrive(word(text, n).Style(bold, s.TextColor(ink)), kit.From{Y: 4, Fade: 1}, 0)
	})
}

// status shows words for key, then the room.
func status[K comparable](gap, n float32, key func() K, room string, words func(K) (string, s.Color)) {
	ui.Row().BaseStyle(row, s.Gap(gap)).Style(filled).Children(func() {
		said(key, n, words)
		if room != "" {
			line(room, 0.72).Style(muted, rest)
		}
	})
}

// mix goes k of the way from a to b.
func mix(a, b s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(a).Mix(t.Resolve(b), k)
	}
}

// faint is ink at alpha a.
func faint(ink func() s.Color, a float32) func() s.Color {
	return func() s.Color { return ink().Alpha(a) }
}

// fill mixes in over on hover, the accent while on.
func fill(base, over s.Color, h float32, on func() bool, k float32) s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		t := c.Theme()
		at := t.Resolve(base)
		lit := at.Mix(t.Resolve(over), h)
		if on() {
			accent := t.Resolve(t.Accent)
			at, lit = at.Mix(accent, k), lit.Mix(accent, k)
		}
		return s.Of(s.Background(at), s.Hover(s.Background(lit)))
	})
}

// tile is an icon square, n units; lit tints it.
func tile(mark func() string, ink func() s.Color, n float32, lit func() bool) {
	c := ui.Current()
	back := func() s.Color {
		t := c.Theme()
		return t.Resolve(t.SurfaceHover).Mix(t.Resolve(ink()), 0.14*unit(lit()))
	}
	front := func() s.Color {
		if lit() {
			return ink()
		}
		return s.Palette.TextMuted
	}
	ui.Box().BaseStyle(middle, s.Size(n*4, s.Px(n*4))).
		Style(kept, s.Radius(kit.Radius(1)), s.Background(back), s.TextColor(front), eased).
		Children(func() { swap(mark, kit.Space(n/2)) })
}

// meter is a bar filled to share in the accent.
func meter(share func() float32) {
	at := grow(600*time.Millisecond, func() float32 { return max(0, min(1, share())) })
	bar := ui.Box().BaseStyle(meterBase).Style(filled, pill, s.Background(s.Palette.SurfaceHover))
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * at.Peek(), H: r.H}, s.Palette.Accent, 999)
	}))
	repaint(bar, at.Get)
}

// knob slides across e; pad is a share of height.
func knob(e ui.Element, on func() bool, pad float32) ui.Element {
	x := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		in := r.H * pad
		d := r.H - 2*in
		p.Fill(ui.Rect{X: r.X + in + x.Peek()*(r.W-r.H), Y: r.Y + in, W: d, H: d}, s.Palette.Background, d/2)
	})
	repaint(e, x.Get)
	return e
}

// toggle is a labeled switch of root's on; cue Toggle.
func toggle(root ui.Element, component, label string, on *ui.Signal[bool]) {
	b := kit.Press(ui.ButtonBase().BaseStyle(trackBase).Label(label).Checked(on).
		Style(kept, pill, fill(s.Palette.SurfaceHover, s.Palette.Border, 0.6, on.Get, 1)))
	kit.OnClick(knob(b, on.Get, 0.1), sound.Toggle, flip(root, component, on))
}

// flip turns on over as a user's edit of root.
func flip(root ui.Element, component string, on *ui.Signal[bool]) func() {
	return func() {
		on.Set(!on.Peek())
		root.SetChanged()
		kit.Log(component, "switched", "on", on.Peek())
	}
}

// round is a round icon button in bg.
func round(label, mark func() string, bg, ink s.Color) ui.Element {
	b := kit.Press(ui.ButtonBase().BaseStyle(roundBase).Label(label).
		Style(kept, pill, s.TextColor(ink), fill(bg, s.Palette.Text, 0.08, always(false), 0)))
	return b.Children(func() { swap(mark, kit.Space(4.95)) })
}

// badge is a tinted pill that pops in.
func badge(ink func() s.Color, pad float32, content func()) {
	pillow := ui.Row().BaseStyle(row, s.Gap(4), s.Padding(2, pad)).
		Style(kept, pill, s.Background(faint(ink, 0.12)), s.TextColor(ink))
	kit.Arrive(pillow, kit.From{Scale: 0.8, Fade: 1}, 0).Children(content)
}

// stepped slides value in steps of 0.05; done hears edits.
func stepped(value *ui.Signal[float64], label string, done func()) ui.Element {
	var was float64
	ui.Watch(value.Get, func(v, _ float64) { was = v })
	// StepSlider would add 21 tick marks.
	return ui.Slider(value, 0, 1).Label(label).OnChange(func() {
		value.Set(math.Round(value.Peek()*20) / 20)
		if value.Peek() != was {
			done()
		}
	})
}

func percent(v float64) int { return int(math.Round(v * 100)) }
