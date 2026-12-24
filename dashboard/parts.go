package dashboard

import (
	"reflect"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	middle   = s.Of(s.Align(s.Center), s.Justify(s.Center))
	halves   = s.Of(s.Columns(s.Repeat(2, s.Fr(1))))
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	share    = s.Of(flexible, s.Basis(0))
	fullLine = s.Of(filled, s.MinWidth(0), s.SingleLine(true))
	restLine = s.Of(flexible, s.SingleLine(true))
	bold     = s.FontWeight(s.Bold)
	muted    = s.TextColor(s.Palette.TextMuted)
	pill     = s.Radius(999)
	eased    = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	lineBase = s.Of(across, s.Gap(8))
	bodyBase = s.Of(s.Gap(12), s.Padding(12))
	tightBox = s.Of(s.Gap(8), s.Padding(12))
	toneBase = s.Of(across, s.Gap(4), s.Padding(2, 8))
	// lit is a row's fill, shown under the pointer.
	lit = s.Of(s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover)), eased)
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// card is the shared widget surface that arrives once.
func card(base ...s.Attr) ui.Element {
	return kit.Arrive(kit.Card().BaseStyle(base...).Style(filled).Role(ui.RoleGroup), kit.From{Y: 8, Fade: 1}, 0)
}

// line is a full row of children, centered on it.
func line(base ...s.Attr) ui.Element {
	return ui.Box().BaseStyle(lineBase, s.Of(base...)).Style(filled)
}

// stack is a full column of children.
func stack(base ...s.Attr) ui.Element { return ui.Column().BaseStyle(base...).Style(filled) }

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

// tile is a rounded square holding a tinted icon.
func tile(mark func() string, ink func() s.Color) ui.Element {
	box := ui.Box().BaseStyle(middle, s.Size(36)).Style(kept, s.Radius(kit.Radius(1)), s.TextColor(ink), s.Background(faint(ink, 0.12)))
	return box.Children(func() { glyph(mark, 16) })
}

// faint is ink at alpha a.
func faint(ink func() s.Color, a float32) func() s.Color {
	return func() s.Color { return ink().Alpha(a) }
}

// note is muted text, gone while it is empty.
func note(words func() string, n float32) ui.Element {
	return kit.Muted(words).Style(rem(n), kept).Hidden(func() bool { return words() == "" })
}

// deltaChip tints a signed change by its leading sign.
func deltaChip(change func() string) {
	sign := func() int {
		switch v := change(); {
		case strings.HasPrefix(v, "+"):
			return 1
		case falling(v):
			return 2
		}
		return 0
	}
	ui.Show(func() bool { return change() != "" }, func() {
		tone(change, func() s.Color {
			return [...]s.Color{s.Palette.TextMuted, s.Palette.Success, s.Palette.Danger}[sign()]
		}, func() string { return [...]string{"minus", "trending-up", "trending-down"}[sign()] })
	})
}

// tone is a tinted pill with an icon and number.
func tone(words func() string, ink func() s.Color, mark func() string) {
	ui.Box().BaseStyle(toneBase).Style(kept, pill, eased, s.Background(faint(ink, 0.12)), s.TextColor(ink)).Children(func() {
		glyph(mark, 12).ContentTransition(ui.ContentTransition{})
		kit.Numeric(words).Style(rem(0.75), bold, kept)
	})
}

// empty is what an empty list shows.
func empty(mark, words string, pad float32) {
	ui.Column().BaseStyle(s.Gap(6), s.Align(s.Center), s.Padding(pad)).Style(filled, kit.Enter).Children(func() {
		glyph(mark, 20).Style(muted)
		kit.Muted(words).Style(rem(0.85))
	})
}

// ends names the first and last point under a chart.
func ends(first, last func() string) {
	ui.Box().BaseStyle(across).Style(filled).Children(func() {
		kit.Muted(first).ContentTransition(ui.ContentTransition{}).Style(rem(0.7), s.Grow(1))
		kit.Muted(last).ContentTransition(ui.ContentTransition{}).Style(rem(0.7), kept)
	})
}
