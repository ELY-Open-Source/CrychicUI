package chart

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ToggleLegendOptions tune a ToggleLegend.
type ToggleLegendOptions = LineOptions

var (
	toggles    = s.Of(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8))
	toggleBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Padding(4, 10))
)

// ToggleLegend draws lines whose legend hides series by hidden.
func ToggleLegend[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, hidden *ui.Signal[[]bool], at *ui.Signal[int], o ToggleLegendOptions) ui.Element {
	rows := list[Series](series)
	flags := func() []bool {
		if hidden == nil || len(hidden.Get()) != len(rows()) {
			panic(fmt.Sprintf("chart: ToggleLegend %q needs a hidden flag per series", label))
		}
		return hidden.Get()
	}
	ui.Untrack(flags)
	root := column()
	return root.Children(func() {
		lines(label, list[string](labels), rows, at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format,
			comp: "ToggleLegend", off: flags}).OnChange(func() { root.SetChanged() })
		ui.Box().BaseStyle(toggles).Children(func() {
			each(func() int { return len(rows()) }, func(k int) { toggle(root, rows, hidden, k) })
		})
	})
}

// toggle is series k's switch in the legend.
func toggle(root ui.Element, rows func() []Series, hidden *ui.Signal[[]bool], k int) {
	c, small := ui.Current(), kit.Rem(0.8)
	off := func() bool { return nth(hidden.Get(), k) }
	name := func() string { return nth(rows(), k).Name }
	dim := ui.AnimateTo(func() float32 { return 1 - 0.55*unit(off()) }, ui.Snappy)
	b := kit.Press(ui.ButtonBase().BaseStyle(toggleBase).Label(name).Checked(func() bool { return !off() })).
		Style(s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), ui.LiveOpacity(dim)).Children(func() {
		ui.Box().BaseStyle(swatchBase).Style(s.Radius(999), s.BorderWidth(2), s.BorderColor(toned(k)),
			s.Background(func() s.Color { return tone(c.Theme(), k).Alpha(1 - unit(off())) }))
		ui.Text(name).Style(s.FontSize(small))
	})
	kit.OnClick(b, sound.Toggle, func() {
		next := slices.Clone(hidden.Peek())
		next[k] = !next[k]
		hidden.Set(next)
		root.SetChanged()
		kit.Log("ToggleLegend", "toggled", "series", k, "hidden", next[k])
	})
}
