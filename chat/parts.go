package chat

import (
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
	hugged   = s.AlignSelf(s.Start)
	oneLine  = s.SingleLine(true)
	restLine = s.Of(flexible, oneLine)
	bold     = s.FontWeight(s.Bold)
	italic   = s.Italic(true)
	pill     = s.Radius(999)
	muted    = s.TextColor(s.Palette.TextMuted)
	accent   = s.TextColor(s.Palette.Accent)
	danger   = s.TextColor(s.Palette.Danger)
	bordered = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	surface  = s.Background(s.Palette.Surface)
	snappy   = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	hovering = s.Hover(s.Background(s.Palette.SurfaceHover))
	// chosen marks a list's choice, hovered or not.
	chosen = s.Of(hovering, s.Checked(s.Background(s.Palette.Accent.Alpha(0.1))))
	// blushing is a clear button that turns faintly accent.
	blushing = s.Of(accent, s.Hover(s.Background(s.Palette.Accent.Alpha(0.12))))
	solid    = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)))
	floating = s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: kit.Shade(0.12)})

	shellBase = s.Of(s.MaxWidth(320), s.Padding(8, 12), s.Gap(4))
	mineLook  = s.Of(s.AlignSelf(s.End), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderWidth(0))
	theirLook = s.Of(hugged, surface, bordered)
	roundBase = s.Of(centered, kept, s.Size(32))
	dotBase   = s.Size(8)

	rising   = kit.From{Y: 8, Fade: 1}
	fadingIn = kit.From{Fade: 1}
	forever  = ui.KeyframeOptions{Repeat: ui.RepeatForever}
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// rounded has the theme's corner radius.
func rounded() s.Attr { return s.Radius(kit.Radius(1)) }

// surfaced is a bubble of a base and a look.
func surfaced(base, look s.Attr) ui.Element {
	return ui.Column().BaseStyle(base).Style(look, s.Radius(kit.Radius(2)))
}

// shell is a bubble surface, accent for mine.
func shell(mine bool) ui.Element {
	if mine {
		return surfaced(shellBase, mineLook)
	}
	return surfaced(shellBase, theirLook)
}

// sided is a bubble that follows whose it is.
func sided(m *ui.Memo[Message]) ui.Element {
	return surfaced(shellBase, s.Of(theirLook, s.When(func() bool { return m.Get().Mine }, mineLook)))
}

// shellRow is their bubble with its parts in a row.
func shellRow(gap float32) ui.Element {
	return surfaced(s.Of(shellBase, across, s.Gap(gap)), theirLook)
}

// glyph is a Lucide icon 16 DIP square.
func glyph(name string) ui.Element { return ui.Icon(icon.Must(name)).Style(s.Size(16), kept) }

// swapping is a glyph that cross-fades between names.
func swapping(name func() string) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(name()) }).ContentTransition(ui.ContentTransition{}).Style(s.Size(16), kept)
}

// fading is one line whose new text cross-fades.
func fading[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).ContentTransition(ui.ContentTransition{}).Style(oneLine)
}

// note is muted text of n root sizes.
func note[V ui.StringValue](text V, n float32) ui.Element { return kit.Muted(text).Style(rem(n)) }

// pressable is a button of a base and a look.
func pressable[N ui.StringValue](base s.Attr, name N, look ...s.Attr) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(base).Style(look...).Label(name))
}

// round is an icon button; its caller plays the cue.
func round(name, glyphName string) ui.Element {
	return pressable(roundBase, name, pill, hovering).Tooltip(name).Children(func() { glyph(glyphName) })
}

// rule is a hairline in ink.
func rule(ink s.Color) ui.Element {
	return ui.Box().Style(s.Grow(1), s.Height(1), s.Background(ink))
}

// looping runs from 0 to 1 again and again.
func looping(d time.Duration) *ui.Animated { return ui.Loop(d, ui.Linear) }

// spinning turns an element once per d.
func spinning(d time.Duration) s.Attr {
	return ui.LivePose(ui.AnimatedPose{Rotate: ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 360, Ease: ui.Linear}}, forever)})
}
