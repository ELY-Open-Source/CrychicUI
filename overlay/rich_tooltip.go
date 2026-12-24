package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RichTooltip is a fading tooltip with title and text.
func RichTooltip[B ui.StringValue](anchor ui.Element, title string, text B) ui.Element {
	if title == "" || blank(text) {
		panic(fmt.Sprintf("overlay: RichTooltip %q needs a title and text", title))
	}
	nonNil("RichTooltip", "anchor", anchor)
	c := ui.Current()
	// A theme may leave its inverse colors unset.
	inverse := func() (back, ink s.Color) {
		t := c.Theme()
		if !t.Inverse.IsSet() {
			return t.Resolve(t.Text), t.Resolve(t.Background)
		}
		return t.Resolve(t.Inverse), t.Resolve(t.InverseText)
	}
	anchor.TooltipPlacement(ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 6})
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.BaseStyle(s.Width(240), s.Padding(8, 12), s.Gap(2)).Style(s.Radius(kit.Radius(1)), s.Dynamic(func() s.Attr {
			back, ink := inverse()
			return s.Of(s.Background(back), s.TextColor(ink))
		}))
		kit.Arrive(tip, kit.From{Y: 4, Fade: 1}, 0)
		ui.Text(title).Style(bold)
		ui.Text(text).Style(s.FontSize(kit.Rem(0.85)), s.TextColor(func() s.Color {
			_, ink := inverse()
			return ink.Alpha(0.8)
		}))
	})
	return anchor
}
