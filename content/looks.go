package content

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	topped   = s.Of(s.Direction(s.Horizontal), s.Align(s.Start))
	evenly   = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch))
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	wraps    = s.Wrap(true)
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	line     = s.SingleLine(true)
	fullLine = s.Of(filled, s.MinWidth(0), line)
	restLine = s.Of(flexible, line)
	middle   = s.TextAlign(s.Center)
	bold     = s.FontWeight(s.Bold)
	mono     = s.Font("monospace")
	pill     = s.Radius(999)
	clipped  = s.Overflow(s.Clip)
	muted    = s.TextColor(s.Palette.TextMuted)
	accented = s.TextColor(s.Palette.Accent)
	edged    = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	under    = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	above    = s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	snappy   = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	surfaceLook = s.Of(filled, edged, s.Background(s.Palette.Background), softShadow)
	softShadow  = s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)})
	quietLook   = s.Of(edged, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
	hoverLook   = s.Of(s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover)))
	pickedLook  = s.Background(s.Palette.Accent.Alpha(0.1))
	barLook     = s.Of(filled, under, s.Background(s.Palette.SurfaceHover))

	rising  = kit.From{Y: 8, Fade: 1}
	noted   = kit.From{Y: 4, Fade: 1}
	sliding = kit.From{X: -8, Fade: 1}
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// rounded is n times the theme's corner radius.
func rounded(n float32) s.Attr { return s.Radius(kit.Radius(n)) }

// say is text n rem high.
func say[V ui.StringValue](text V, n float32, look ...s.Attr) ui.Element {
	return ui.Text(text).Style(rem(n), s.Of(look...))
}

// mute is secondary text n rem high.
func mute[V ui.StringValue](text V, n float32, look ...s.Attr) ui.Element {
	return kit.Muted(text).Style(rem(n), s.Of(look...))
}

// mixed goes k of the way from a to b.
func mixed(a, b s.Color, k float32) func() s.Color {
	c := ui.Current()
	return func() s.Color {
		t := c.Theme()
		return t.Resolve(a).Mix(t.Resolve(b), k)
	}
}

// either follows on with one of two looks.
func either(on func() bool, yes, no s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr {
		if on() {
			return yes
		}
		return no
	})
}

// leftEdge is a colored left border, a space wide.
func leftEdge(ink s.Color) s.Attr {
	wide := kit.Space(1)
	return s.Of(s.BorderColor(ink), s.Dynamic(func() s.Attr { return s.BorderWidth(0, 0, 0, wide()) }))
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element {
	root := ui.Column().BaseStyle(base...).Style(surfaceLook, rounded(1.5))
	return kit.Arrive(root, rising, 0)
}

// tile is a tinted icon square, units spaces wide.
func tile(mark string, ink s.Color, units float32) ui.Element {
	box := ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept, rounded(1), s.Background(ink.Alpha(0.12)), s.TextColor(ink))
	return box.Children(func() { glyph(mark, 16).Style(s.Size(kit.Space(units / 2))) })
}

// head is a title row: icon tile, title, trailing.
func head(mark, title string, trailing func(), base ...s.Attr) {
	ui.Box().BaseStyle(across, s.Of(base...)).Style(filled).Children(func() {
		tile(mark, s.Palette.Accent, 8)
		say(title, 0.95, bold, restLine)
		if trailing != nil {
			trailing()
		}
	})
}

// tag is a tiny tinted pill; units cap its width.
func tag(text string, ink s.Color, n, units float32) ui.Element {
	return say(text, n, bold, line, kept, pill, s.TextColor(ink), s.Background(ink.Alpha(0.12))).
		BaseStyle(s.Padding(1, 6), s.MaxWidth(4*units))
}

// dot joins two meta texts with a drawn dot.
func dot() {
	ui.Box().BaseStyle(s.Size(3)).Style(kept, pill, s.Background(s.Palette.TextMuted.Alpha(0.6)))
}

// meta wraps short facts, each capped to the line.
func meta(parts ...string) {
	ui.Box().BaseStyle(across, wraps, s.Gap(6)).Style(filled, s.MinWidth(0)).Children(func() {
		first := true
		for _, part := range parts {
			if part == "" {
				continue
			}
			if !first {
				dot()
			}
			first = false
			mute(part, 0.74, kept, line, s.MaxWidth(s.Percent(100)))
		}
	})
}
