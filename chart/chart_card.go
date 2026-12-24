package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChartCardOptions tune a ChartCard.
type ChartCardOptions struct {
	// Delta prints the change; "%+.1f%%" when empty.
	Delta string
	// Down marks a fall as good, as for costs.
	Down bool
}

var (
	cardBase  = s.Of(s.Padding(16), s.Gap(12))
	cardHead  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	badgeBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(2, 8), s.NoShrink(true))
)

// ChartCard frames a chart under a title, value and change.
func ChartCard[V ui.StringValue, D ui.FloatValue](title string, value V, delta D, o ChartCardOptions, content func()) ui.Element {
	if title == "" || content == nil {
		panic("chart: ChartCard needs a title and content")
	}
	def(&o.Delta, "%+.1f%%")
	read := number(delta)
	change := func() float64 {
		d := read()
		finite("ChartCard", title, d)
		return d
	}
	ui.Untrack(change)
	c := ui.Current()
	ink := func() s.Color {
		if (change() >= 0) != o.Down {
			return c.Theme().Success
		}
		return c.Theme().Danger
	}
	up, down := icon.Must("trending-up"), icon.Must("trending-down")
	card := kit.Card().BaseStyle(cardBase).Style(wide)
	kit.Arrive(card, kit.From{Y: 8, Fade: 1}, 0)
	return card.Children(func() {
		ui.Box().BaseStyle(cardHead).Style(wide).Children(func() {
			kit.Muted(title).Style(s.Grow(1), s.FontSize(kit.Rem(0.85)))
			ui.Box().BaseStyle(badgeBase).Style(recolor, s.Radius(999), s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() {
				ui.Icon(func() *ui.SVG {
					if change() < 0 {
						return down
					}
					return up
				}).Style(s.Size(16, 16), s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
				kit.Numeric(func() string { return fmt.Sprintf(o.Delta, change()) }).
					Style(s.FontSize(kit.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink))
			})
		})
		kit.Numeric(value).Style(s.FontSize(kit.Rem(1.6)), s.FontWeight(s.Bold))
		content()
	})
}
