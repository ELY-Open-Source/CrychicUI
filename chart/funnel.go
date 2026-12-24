package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FunnelOptions tune a Funnel.
type FunnelOptions struct {
	// Format prints a value; Rate takes a stage's percent kept.
	Format, Rate string
}

var (
	funnelBase  = s.Of(s.Gap(6))
	stageBase   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12))
	stageMiddle = s.Of(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center))
	stageBar    = s.Of(s.Height(36), s.Align(s.Center), s.Justify(s.Center))
	rateBase    = s.Of(s.Width(48), s.NoShrink(true))
)

// Funnel narrows stages by value, each with its rate kept.
func Funnel[N ui.ListValue[string], V ui.ListValue[float64]](label string, names N, vs V, at *ui.Signal[int], o FunnelOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Rate, "%.0f%%")
	readNames, nums := list[string](names), list[float64](vs)
	data := laid("Funnel", label, at, amounts.count, func() amounts {
		d := tally("Funnel", label, readNames(), nums())
		if d.vs[0] == 0 {
			panic(fmt.Sprintf("chart: Funnel %q first stage must be above zero", label))
		}
		return d
	})
	widths := newGlide(func() sheet {
		d := data.Get()
		out := sheet{keys: d.names}
		for _, v := range d.vs {
			out.rows = append(out.rows, []float64{v / d.vs[0]})
		}
		return out
	}, ui.Snappy)
	g, small := grow(), kit.Rem(0.8)
	root := ui.Column().BaseStyle(funnelBase).Style(wide).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		eachName(func() []string { return data.Get().names }, func(name string, i func() int) {
			ui.Box().BaseStyle(stageBase).Style(wide).Children(func() {
				ui.Box().Style(stageMiddle).Children(func() {
					on := part{root, at, "Funnel"}
					b := ui.Box().BaseStyle(stageBar).Style(s.Radius(kit.Radius(1)), on.shade(i, func(t *ui.Theme) s.Color {
						return tone(t, 0).Mix(t.Background, 0.12*float32(i()))
					}), s.Width(func() s.Length { return s.Percent(100 * g.Get() * float32(widths.row(i(), 1)[0])) }))
					on.picks(b, i, func() string { return fmt.Sprintf("%s: "+o.Format, name, nth(data.Get().vs, i())) }).Children(func() {
						ui.Text(name).Style(s.FontSize(small), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.NoWrap(true))
					})
				})
				kit.Numeric(func() string {
					vs, k := data.Get().vs, i()
					if k > 0 && vs[k-1] > 0 {
						return fmt.Sprintf(o.Rate, 100*vs[k]/vs[k-1])
					}
					return ""
				}).BaseStyle(rateBase).Style(s.TextColor(s.Palette.TextMuted), s.TextAlign(s.End))
			})
		})
	})
}
