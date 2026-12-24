package marketing

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	wrapping = s.Of(s.Direction(s.Horizontal), s.Wrap(true))
	apart    = s.Of(across, s.Justify(s.SpaceBetween))
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	line     = s.SingleLine(true)
	fullLine = s.Of(filled, s.MinWidth(0), line)
	restLine = s.Of(flexible, line)
	midText  = s.Of(filled, s.TextAlign(s.Center))
	bold     = s.FontWeight(s.Bold)
	pill     = s.Radius(999)
	clipped  = s.Overflow(s.Clip)
	muted    = s.TextColor(s.Palette.TextMuted)
	accented = s.TextColor(s.Palette.Accent)
	edged    = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	snappy   = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	// picked turns inherited text to the accent while checked.
	picked = s.Of(s.TextColor(s.Palette.Text), s.Checked(accented))
	nudged = s.Of(snappy, s.GroupHover(s.X(3)))

	surfaceLook = s.Of(filled, edged, s.Background(s.Palette.Background),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.06)}))
	quietLook = s.Of(edged, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
	fieldLook = s.Of(edged, snappy, s.Background(s.Palette.Background), s.FocusWithin(s.BorderColor(s.Palette.Accent)))

	actionBase = s.Of(across, s.Justify(s.Center), s.Gap(6), s.Padding(9, 16))
	arrowBase  = s.Of(across, s.Justify(s.Center), s.Size(36, 36))
	fieldBase  = s.Of(across, s.Gap(8), s.Padding(8, 12))
	dotBase    = s.Size(3, 3)
	trackBase  = s.Size(36, 20)
	emptyBase  = s.Of(s.Align(s.Center), s.Gap(8), s.Padding(24, 0))

	// inks tint the tiles of a grid in turn.
	inks = [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}

	rising = kit.From{Y: 8, Fade: 1}
	noted  = kit.From{Y: 6, Fade: 1}
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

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

// washed eases a background k toward over on hover.
func washed(base, over s.Color, k float32) s.Attr {
	lit := mixed(base, over, k)
	return s.Of(s.Background(base), s.Dynamic(func() s.Attr { return s.Hover(s.Background(lit())) }))
}

// rowLook shows hover, and a faint accent while on.
func rowLook(on func() bool) s.Attr {
	lit := mixed(s.Palette.Background, s.Palette.Accent, 0.08)
	both := mixed(s.Palette.SurfaceHover, s.Palette.Accent, 0.08)
	return s.Dynamic(func() s.Attr {
		if on() {
			return s.Of(s.Background(lit()), s.Hover(s.Background(both())))
		}
		return s.Of(s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
	})
}

// choiceLook lights edge and fill on hover or while on.
func choiceLook(on func() bool) s.Attr {
	faint := mixed(s.Palette.Background, s.Palette.Accent, 0.04)
	return s.Dynamic(func() s.Attr {
		lit := s.Of(s.Background(faint()), s.BorderColor(s.Palette.Accent))
		if on() {
			return s.Of(s.BorderWidth(1), lit)
		}
		return s.Of(edged, s.Background(s.Palette.Background), s.Hover(lit))
	})
}

// widening springs from base to base+more spaces while on.
func widening(base, more float32, on func() bool) s.Attr {
	c := ui.Current()
	k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	return s.Width(func() float32 { return c.Theme().Space(base + more*k.Get()) })
}

// section is a full-width column of parts with a role.
func section(gap float32) ui.Element {
	return ui.Column().BaseStyle(s.Gap(gap)).Style(filled).Role(ui.RoleGroup)
}

// card is the shared arriving card surface.
func card(base ...s.Attr) ui.Element { return kit.Arrive(surface(base...), rising, 0) }

// surface is a card that leaves arrival to its caller.
func surface(base ...s.Attr) ui.Element {
	return ui.Column().BaseStyle(base...).Style(surfaceLook, s.Radius(kit.Radius(1.5)))
}

// tile is a tinted icon square, units spaces wide.
func tile(mark string, ink s.Color, units float32) ui.Element {
	return tileOf(always(mark), ink, units)
}

func tileOf(mark func() string, ink s.Color, units float32) ui.Element {
	box := ui.Box().BaseStyle(centered, s.Size(4*units, s.Px(4*units))).
		Style(kept, s.Radius(kit.Radius(1)), s.Background(ink.Alpha(0.12)), s.TextColor(ink))
	return box.Children(func() { glyphOf(mark, 16).Style(s.Size(kit.Space(units / 2))) })
}

// heading is a centered section title and line.
func heading(title func() string, text string) {
	titled := func() bool { return title() != "" }
	ui.Show(func() bool { return titled() || text != "" }, func() {
		ui.Column().BaseStyle(s.Gap(6), s.Align(s.Center)).Style(filled).Children(func() {
			ui.Show(titled, func() { kit.Arrive(say(title, 1.3, bold, midText), rising, 0) })
			if text != "" {
				mute(text, 0.86, midText).BaseStyle(s.MaxWidth(440))
			}
		})
	})
}

// dot joins two meta texts with a drawn dot.
func dot() {
	ui.Box().BaseStyle(dotBase).Style(kept, pill, s.Background(s.Palette.TextMuted.Alpha(0.6)))
}

// empty stands in for a list without rows.
func empty(mark, text string) {
	ui.Column().BaseStyle(emptyBase).Style(filled).Children(func() {
		glyph(mark, 28).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
		mute(text, 0.84, kept)
	})
}

// thanks is a green line that arrives after a success.
func thanks(text string) {
	note := ui.Box().BaseStyle(across, s.Gap(8)).Style(filled, s.TextColor(s.Palette.Success))
	kit.Arrive(note, noted, 0).Children(func() {
		glyph("circle-check", 16)
		say(text, 0.82, bold, flexible)
	})
}

// fitting lets an action's label give way to its column.
var fitting = s.Of(s.NoShrink(false), s.MinWidth(0))
