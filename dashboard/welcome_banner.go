package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BannerStat is one figure in the day's summary.
type BannerStat struct{ ID, Label, Value string }

// WelcomeBannerOptions add an icon and up to four stats.
type WelcomeBannerOptions struct {
	Icon string
	// Stats follows; nil or empty shows none.
	Stats func() []BannerStat
}

var (
	bannerBase = s.Of(s.Gap(12), s.Padding(16))
	bannerLook = s.Of(filled, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	figBase    = s.Of(s.Gap(1), s.Padding(8, 10))
	figLook    = s.Of(share, s.Background(s.Palette.AccentText.Alpha(0.14)), s.Hover(s.Background(s.Palette.AccentText.Alpha(0.22))), eased)
)

// WelcomeBanner shows a greeting with the day's summary and stats.
func WelcomeBanner[G, S ui.StringValue](greeting G, summary S, o WelcomeBannerOptions) ui.Element {
	def(&o.Icon, "sun")
	hello, about, stats := text(greeting), text(summary), optional(o.Stats)
	list := listed(stats, func(v BannerStat) string { return v.ID }, "dashboard: WelcomeBanner", func(all []BannerStat) {
		if hello() == "" || about() == "" || len(all) > 4 {
			panic(fmt.Sprintf("dashboard: WelcomeBanner %q needs a greeting, a summary and at most four stats", hello()))
		}
		for _, v := range all {
			if v.Label == "" || v.Value == "" {
				panic(fmt.Sprintf("dashboard: WelcomeBanner %q stat needs a label and a value", hello()))
			}
		}
	})
	root := ui.Column().BaseStyle(bannerBase).Style(bannerLook, s.Radius(kit.Radius(1))).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 12, Fade: 1}, 0).Children(func() {
		line(s.Gap(12)).Children(func() {
			ui.Box().BaseStyle(middle, s.Size(44)).Style(kept, pill, s.Background(s.Palette.AccentText.Alpha(0.18))).
				Children(func() { glyph(o.Icon, 20) })
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(hello).Style(rem(1.4), bold, filled)
				ui.Text(about).Style(rem(0.85), filled, s.TextColor(s.Palette.AccentText.Alpha(0.85)))
			})
		})
		row := line().Hidden(list.empty)
		row.Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, stat func() BannerStat, _ func() int) {
				arrive(ui.Column().BaseStyle(figBase).Style(figLook, s.Radius(kit.Radius(1)))).Children(func() {
					kit.Numeric(func() string { return stat().Value }).Style(rem(1.1), bold, fullLine)
					ui.Text(func() string { return stat().Label }).Style(rem(0.7), fullLine, s.TextColor(s.Palette.AccentText.Alpha(0.8)))
				})
			})
		})
	})
}
