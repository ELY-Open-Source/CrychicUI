package finance

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var tapeLook = s.Of(filled, s.Overflow(s.Clip), s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText))

// TickerTape scrolls a dark strip of quotes in a loop.
func TickerTape[V ui.ListValue[TickerItem]](items V, currency string) ui.Element {
	list := listed(items, func(it TickerItem) string { return it.ID }, "finance: TickerTape", func(all []TickerItem) {
		if len(all) == 0 || currency == "" {
			panic("finance: TickerTape needs items and a currency")
		}
		for _, it := range all {
			if it.Symbol == "" || it.Price < 0 || !finite(it.Price) || !finite(it.Change) {
				panic(fmt.Sprintf("finance: TickerTape item %q needs a finite price and change", it.Symbol))
			}
		}
	})
	c, gap := ui.Current(), kit.Space(6)
	phase := ui.Loop(12*time.Second, ui.Linear)
	return ui.Box().BaseStyle(s.Height(40)).Style(tapeLook, corners()).Children(func() {
		var first ui.Element
		tape := ui.Row().BaseStyle(across, s.Gap(24), s.Padding(0, 12)).Style(s.Height(s.Fill))
		tape.Children(func() {
			first = tapeRun(list, currency)
			tapeRun(list, currency)
		})
		size := first.Size()
		tape.Style(ui.LivePose(func() s.Transform {
			wide := size.Get().Width
			// v0.8.3 stands still from right to left.
			if wide == 0 || c.Direction() == ui.RightToLeft {
				return s.Transform{}
			}
			return s.Transform{X: -phase.Get() * (wide + gap())}
		}))
	})
}

// tapeRun is one copy of the quotes.
func tapeRun(list roster[TickerItem], currency string) ui.Element {
	return ui.Row().BaseStyle(across, s.Gap(24)).Style(kept).Children(func() {
		list.each(func(_ string, item func() TickerItem, _ func() int) {
			ink := s.TextColor(func() s.Color { return changeInk(item().Change) })
			ui.Row().BaseStyle(across, s.Gap(6)).Style(kept).Children(func() {
				word(func() string { return item().Symbol }, 0.85).Style(bold)
				money(func() float64 { return item().Price }, currency, 0.85).Style(kept, s.TextColor(s.Palette.InverseText.Alpha(0.8)))
				glyph(pick(func() bool { return item().Change < 0 }, "chevron-down", "chevron-up"), 12).Style(ink)
				figure(func() string { return fmt.Sprintf("%+.2f%%", item().Change) }, 0.8).Style(bold, ink)
			})
		})
	})
}
