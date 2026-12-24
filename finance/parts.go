package finance

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	centered = s.Of(s.Align(s.Center), s.Justify(s.Center))
	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	rest     = s.Of(s.Grow(1), s.MinWidth(0))
	share    = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0))
	bold     = s.FontWeight(s.Bold)
	muted    = s.TextColor(s.Palette.TextMuted)
	pill     = s.Radius(999)
	eased    = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	above    = s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	outlined = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	surface  = s.Background(s.Palette.Surface)
	// lit is a clear button that a hover fills.
	lit = s.Of(s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover)))

	stackBase = s.Of(s.Gap(12), s.Padding(16))
	bodyBase  = s.Of(s.Gap(12), s.Padding(12))
	listBase  = s.Padding(4, 12, 8, 12)
	entryBase = s.Of(across, s.Gap(12), s.Padding(8, 0))
	footBase  = s.Of(across, s.Padding(12))
	noteBase  = s.Of(across, s.Gap(8), s.Padding(8, 12))
	noteLook  = s.Of(filled, s.Background(s.Palette.Success.Alpha(0.1)), s.TextColor(s.Palette.Success))

	popping = kit.From{Scale: 0.8, Fade: 1}
	fading  = ui.ContentTransition{}
)

// rem is a font size of n root sizes.
func rem(n float32) s.Attr { return s.FontSize(kit.Rem(n)) }

// corners is the theme's own radius.
func corners() s.Attr { return s.Radius(kit.Radius(1)) }

// card is the shared surface, arriving from rise below.
func card(rise float32, base ...s.Attr) ui.Element {
	root := kit.Card().BaseStyle(base...).Style(filled).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: rise, Fade: 1}, 0)
}

// row is a filled line of parts, gap apart.
func row(gap float32, content func()) ui.Element {
	return ui.Row().BaseStyle(across, s.Gap(gap)).Style(filled).Children(content)
}

// stack takes a row's rest, its lines gap apart.
func stack(gap float32, content func()) ui.Element {
	return ui.Column().BaseStyle(s.Gap(gap)).Style(rest).Children(content)
}

// line is text n rem high, cut where it ends.
func line[V ui.StringValue](text V, n float32) ui.Element {
	return ui.Text(text).Style(rem(n), s.MinWidth(0), s.SingleLine(true))
}

// word is text n rem high that keeps its width.
func word[V ui.StringValue](text V, n float32) ui.Element { return ui.Text(text).Style(rem(n), kept) }

// figure is a word whose digits roll.
func figure[V ui.StringValue](text V, n float32) ui.Element {
	return kit.Numeric(text).Style(rem(n), kept)
}

// optional is a muted line shown while it has text.
func optional(text func() string, n float32) {
	ui.Show(func() bool { return text() != "" }, func() { line(text, n).Style(muted, filled) })
}

// money is a rolling amount n rem high.
func money(value func() float64, currency string, n float32) ui.Element {
	return typography.Money(func() float64 {
		v := value()
		if currency == "" || !finite(v) {
			panic(badMoney(v))
		}
		return v
	}, currency).Style(rem(n))
}

// glyph is a Lucide icon, size square.
func glyph[V ui.StringValue, L s.LengthValue](name V, size L) ui.Element {
	var el ui.Element
	if read, ok := any(name).(func() string); ok {
		el = ui.Icon(func() *ui.SVG { return icon.Must(read()) })
	} else {
		el = ui.Icon(icon.Must(reflect.ValueOf(name).String()))
	}
	return el.Style(s.Size(size), kept)
}

// tile is a tinted icon square, units spaces wide.
func tile[V ui.StringValue](mark V, ink func() s.Color, units float32) ui.Element {
	return ui.Box().BaseStyle(centered, s.Size(4*units)).Style(kept, corners(), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() { glyph(mark, 18) })
}

// symbolTile shows a symbol's first letters in its palette tint.
func symbolTile(symbol func() string) {
	ink := hue(func() int { return len(symbol()) + int(symbol()[0]) })
	ui.Box().BaseStyle(centered, s.Size(40)).
		Style(kept, corners(), s.Background(func() s.Color { return ink().Alpha(0.14) })).Children(func() {
		word(func() string {
			r := []rune(symbol())
			return string(r[:min(2, len(r))])
		}, 0.75).Style(bold, s.TextColor(ink))
	})
}

// changePill is a signed percent with a trend arrow.
func changePill(change func() float64) {
	ink := func() s.Color { return changeInk(change()) }
	ui.Row().BaseStyle(across, s.Gap(4), s.Padding(2, 8)).Style(kept, pill, eased, s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() {
		glyph(func() string {
			switch v := change(); {
			case v > 0:
				return "trending-up"
			case v < 0:
				return "trending-down"
			}
			return "minus"
		}, 12).ContentTransition(fading)
		figure(func() string { return fmt.Sprintf("%+.2f%%", change()) }, 0.75).Style(bold)
	})
}

// dot is a round legend mark, size DIP wide.
func dot[C s.ColorValue](ink C, size float32) {
	ui.Box().BaseStyle(s.Size(size)).Style(kept, pill, s.Background(ink))
}

// fact is a small labeled value tile.
func fact(label string, value func() string) {
	ui.Column().BaseStyle(s.Gap(2), s.Padding(8)).Style(share, corners(), surface).Children(func() {
		line(label, 0.7).Style(muted, filled)
		line(value, 0.85).Style(bold, filled).ContentTransition(ui.ContentTransition{Numeric: true})
	})
}

// total is a card's last line, label and amount.
func total(label string, value func() float64, currency string) ui.Element {
	var sum ui.Element
	ui.Row().BaseStyle(footBase).Style(filled, above).Children(func() {
		ui.Text(label).Style(bold, rest, s.SingleLine(true))
		sum = money(value, currency, 1.1).Style(bold, kept)
	})
	return sum
}

// entry is a list row, underlined while more follow.
func entry(more func() bool) ui.Element {
	return ui.Row().BaseStyle(entryBase).Style(filled, s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(pick(more, s.Palette.Border, s.Palette.Border.Alpha(0))))
}

// level is a bar filled to part, units spaces high.
func level[V ui.StringValue](label V, part func() float64, ink func() s.Color, units float32) {
	at := func() float64 { return max(0, min(1, part())) }
	bar := ui.Box().BaseStyle(s.Height(4*units)).Style(filled, pill, surface).Role(ui.RoleMeter).Label(label).Range(0, 1, at)
	fill := ui.AnimateTo(func() float32 { return float32(at()) }, ui.Smooth)
	tint := ui.AnimateColorTo(ink, ui.Snappy)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if k := fill.Peek(); k > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*k), H: r.H}, tint.Peek(), 999)
		}
	}))
	repaint(bar, fill.Get)
	repaint(bar, tint.Get)
}

// split is a stacked bar over a money legend.
func split(values []func() float64, names []string, currency string) {
	sum := checked(func() float64 {
		total := 0.0
		for _, v := range values {
			total += v()
		}
		if total <= 0 || !finite(total) {
			panic("finance: split needs a positive finite total")
		}
		return total
	})
	ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
		bar := ui.Box().BaseStyle(s.Height(10)).Style(filled).Role(ui.RoleImage).Label(strings.Join(names, ", "))
		shares := make([]*ui.Animated, len(values))
		for i, v := range values {
			shares[i] = ui.AnimateTo(func() float32 { return float32(v() / sum.Get()) }, ui.Smooth)
			repaint(bar, shares[i].Get)
		}
		bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			x := r.X
			for i, part := range shares {
				w := r.W * part.Peek()
				if w > 0 {
					p.Fill(ui.Rect{X: x, Y: r.Y, W: max(0, w-r.H/5), H: r.H}, palette(p.Theme(), i), 999)
				}
				x += w
			}
		}))
		row(12, func() {
			for i, v := range values {
				ui.Row().BaseStyle(across, s.Gap(6)).Style(share).Children(func() {
					dot(hue(always(i)), 8)
					word(names[i], 0.75).Style(muted)
					money(v, currency, 0.75).Style(bold, rest, s.TextAlign(s.End), s.SingleLine(true))
				})
			}
		})
	})
}

// roundButton is a clear round icon button with a tooltip.
func roundButton(name, mark func() string, size, inner float32) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(across, centered, s.Size(size)).Style(kept, pill, lit)).
		Label(name).Tooltip(name).Children(func() { glyph(mark, inner).ContentTransition(fading) })
}

// counter is a number between a minus and a plus.
func counter(value func() int, width float32, less, more string, can func(by int) bool, step func(by int)) {
	button := func(name, mark string, by int) {
		roundButton(always(name), always(mark), 32, 14).
			Disabled(func() bool { return !can(by) }).OnClick(func() {
			if can(by) {
				step(by)
			}
		})
	}
	button(less, "minus", -1)
	kit.Numeric(func() string { return fmt.Sprint(value()) }).BaseStyle(s.MinWidth(width)).
		Style(bold, s.TextAlign(s.Center))
	button(more, "plus", 1)
}
