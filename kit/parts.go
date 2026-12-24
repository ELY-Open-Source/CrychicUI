package kit

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle replaces a Row's own, so these are Boxes.
var (
	headBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(10, 12))
	headLook = s.Of(s.Width(s.Fill), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	headIcon = s.Of(s.Size(14, 14), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
	headText = s.Of(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
	chipBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(1, 8))
	chipLook = s.Of(s.NoShrink(true), s.Radius(999))
	chipText = s.Of(s.FontWeight(s.Bold), s.NoShrink(true))
)

// Names copies its list: one copy serves every CardHead.
var glyphs = icon.Names()

// CardHead is a card's title row: icon, title, then trailing.
func CardHead[V ui.StringValue](glyph string, title V, trailing func()) ui.Element {
	if isNil(title) {
		panic("kit: CardHead requires non-nil title")
	}
	if _, ok := slices.BinarySearch(glyphs, glyph); !ok {
		panic(fmt.Sprintf("kit: CardHead %q unknown glyph %q", current(title), glyph))
	}
	return ui.Box().BaseStyle(headBase).Style(headLook).Children(func() {
		ui.Icon(icon.Must(glyph)).Style(headIcon)
		ui.Text(title).Style(headText, s.FontSize(Rem(0.8)))
		if trailing != nil {
			trailing()
		}
	})
}

// Chip is a small tinted pill; new text cross-fades.
func Chip[V ui.StringValue, C s.ColorValue](text V, ink C) ui.Element {
	if isNil(text) {
		panic("kit: Chip requires non-nil text")
	}
	if isNil(ink) {
		panic(fmt.Sprintf("kit: Chip %q requires non-nil ink", current(text)))
	}
	back := tint(text, ink)
	return ui.Box().BaseStyle(chipBase).Style(chipLook, back).Children(func() {
		ui.Text(text).ContentTransition(ui.ContentTransition{}).Style(chipText, s.FontSize(Rem(0.7)), s.TextColor(ink))
	})
}

// tint is a faint background of ink, following it.
func tint[V ui.StringValue, C s.ColorValue](text V, ink C) s.Attr {
	faint := func(c s.Color) s.Color {
		if !c.IsSet() {
			panic(fmt.Sprintf("kit: Chip %q requires set ink color", current(text)))
		}
		return c.Alpha(0.12)
	}
	var read func() s.Color
	switch v := any(ink).(type) {
	case s.Color:
		return s.Background(faint(v))
	case func() s.Color:
		read = v
	case ui.Reader[s.Color]:
		read = v.Get
	}
	return s.Background(func() s.Color { return faint(read()) })
}
