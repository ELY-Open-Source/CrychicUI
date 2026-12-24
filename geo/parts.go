package geo

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	row      = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	centered = s.Of(row, s.Justify(s.Center))
	bold     = s.FontWeight(s.Bold)
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	rest     = s.Of(s.Grow(1), s.MinWidth(0))
	single   = s.Of(s.MinWidth(0), s.SingleLine(true))
	muted    = s.TextColor(s.Palette.TextMuted)
	accent   = s.TextColor(s.Palette.Accent)
	mono     = s.Font("monospace")
	pill     = s.Radius(999)
	edge     = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	clip     = s.Overflow(s.Clip)
	eased    = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	cardLook = s.Of(filled, edge, s.Background(s.Palette.Background),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)}))
	// lit is a clear button that lights on hover.
	lit = s.Of(s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover)))
	// plain is a solid button that lights on hover.
	plain = s.Of(s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
	// chosen tints a picked row.
	chosen = s.Checked(s.Background(s.Palette.Accent.Alpha(0.1)))

	frameBase = s.Of(row, s.Gap(8), s.Padding(8, 12))
	frameLook = s.Of(filled, eased, edge, s.Background(s.Palette.Background), s.FocusWithin(s.BorderColor(s.Palette.Accent)))
	pickBase  = s.Of(row, s.Gap(10), s.Padding(8))
	badgeBase = s.Of(row, s.Gap(4), s.Padding(2, 8))
	listBase  = s.Gap(2)
)

// rem is text n rem high.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// round corners are n times the theme's radius.
func round(n float32) s.Attr { return s.Radius(kit.Radius(n)) }

// inset puts an element top and left, in units.
func inset(top, left float32) s.Attr {
	return s.Of(s.Position(s.Absolute), s.Top(kit.Space(top)), s.Left(kit.Space(left)))
}

// capped keeps e on one line, at most n units.
func capped(e ui.Element, n float32) ui.Element {
	return e.BaseStyle(s.MaxWidth(n*4)).Style(kept, s.SingleLine(true))
}

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(s.Size(size), kept)
}

// swap is a glyph whose mark cross-fades.
func swap(mark func() string, size float32) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(mark()) }).ContentTransition(ui.ContentTransition{}).Style(s.Size(size), kept)
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	root := ui.Column().BaseStyle(base...).Style(cardLook, round(1.5)).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}

// tile is a tinted icon square, n units wide.
func tile(mark func() string, ink func() s.Color, n float32) {
	ui.Box().BaseStyle(centered, s.Size(n*4)).Style(kept, round(1), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(mark()) }).Style(s.Size(kit.Space(n/2)), kept)
	})
}

// field is a framed text input; name labels it.
func field(mark, name string, value *ui.Signal[string], corners s.Attr) ui.Element {
	var in ui.Element
	ui.Box().BaseStyle(frameBase).Style(frameLook, corners).Children(func() {
		glyph(mark, 16).Style(muted)
		in = ui.TextInputBase(value).Placeholder(name).Label(name).Style(rem(0.86), rest)
	})
	return in
}

// marking shows text with what query finds in it.
func marking(text, query func() string) ui.Element {
	return ui.Spans(func() []ui.Span {
		lo, hi := kit.IndexFold(text(), query())
		return kit.Marked(text(), lo, hi)
	}).Style(filled, single)
}

// when shows a text only while there is one.
func when(text func() string, show func()) {
	ui.Show(func() bool { return text() != "" }, show)
}

// blend follows the theme's mix of two colors.
func blend(from, to s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color { return mix(c.Theme(), from, to, k) }
}

// repaint paints e again as what get reads changes.
func repaint[T any](e ui.Element, get func() T) {
	ui.Effect(func() {
		get()
		e.Repaint()
	})
}

// rating draws five stars, n units high, filled to score.
func rating(score func() float64, n float32) {
	fill := ui.NewMemo(score)
	ui.Box().BaseStyle(row).Style(kept, s.Gap(kit.Space(n*0.15))).Children(func() {
		for i := range 5 {
			box := ui.Box().BaseStyle(s.Size(n * 4)).Style(kept)
			box.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(star(r), s.Palette.TextMuted.Alpha(0.25))
				if k := float32(max(0, min(1, fill.Peek()-float64(i)))); k > 0 {
					p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * k, H: r.H}, 0, func() { p.FillPath(star(r), s.Palette.Warning) })
				}
			})
			repaint(box, fill.Get)
		}
	})
}
