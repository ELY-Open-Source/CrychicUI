package dashboard

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Insight is one generated insight; Metric is a signed figure.
type Insight struct {
	ID, Title, Body, Icon, Metric string
}

// InsightsOptions word the card.
type InsightsOptions struct{ Title, Empty string }

var (
	insightBase = s.Of(across, s.Gap(12), s.Padding(12))
	insightLook = s.Of(filled, s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)), eased)
)

// Insights lists generated insight cards, staggered in.
func Insights[V ui.ListValue[Insight]](cards V, o InsightsOptions) ui.Element {
	def(&o.Title, "Insights")
	def(&o.Empty, "No insights yet")
	if kit.IsNil(cards) {
		panic(fmt.Sprintf("dashboard: Insights %q requires non-nil cards", o.Title))
	}
	list := listed(items[Insight](cards), func(v Insight) string { return v.ID }, fmt.Sprintf("dashboard: Insights %q", o.Title), func(all []Insight) {
		for _, v := range all {
			if v.Body == "" {
				panic(fmt.Sprintf("dashboard: Insights card %q needs a body", v.Title))
			}
		}
		unique("Insights", column(all, func(v Insight) string { return v.Title }))
	})
	return card().Children(func() {
		kit.CardHead("sparkles", o.Title, nil)
		stack(tightBox).Children(func() {
			ui.Show(list.empty, func() { empty("lightbulb", o.Empty, 16) })
			arrive := kit.Stagger()
			list.each(func(_ string, insight func() Insight, place func() int) {
				panel := ui.Box().BaseStyle(insightBase).Style(insightLook, s.Radius(kit.Radius(1)))
				arrive(panel).Children(func() {
					tile(func() string {
						if mark := insight().Icon; mark != "" {
							return mark
						}
						return "lightbulb"
					}, paletteOf(place))
					ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
						line().Children(func() {
							ui.Text(func() string { return insight().Title }).Style(rem(0.85), bold, flexible)
							insightMetric(func() string { return insight().Metric })
						})
						ui.Text(func() string { return insight().Body }).Style(rem(0.8), muted, filled)
					})
				})
			})
		})
	})
}

// insightMetric is a signed change, a plain figure or nothing.
func insightMetric(metric func() string) {
	signed := func() bool { return strings.HasPrefix(metric(), "+") || falling(metric()) }
	ui.Show(signed, func() { deltaChip(metric) }, func() {
		ui.Show(func() bool { return metric() != "" }, func() { kit.Chip(metric, s.Palette.Accent) })
	})
}
