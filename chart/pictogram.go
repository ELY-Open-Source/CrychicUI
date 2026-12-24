package chart

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PictogramOptions tune a Pictogram.
type PictogramOptions struct {
	// Per is one icon's value; zero gives 1.
	Per float64
	// Format prints a value; "%g" when empty.
	Format string
}

var (
	pictRow   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Padding(4, 8))
	pictName  = s.Of(s.Width(80), s.NoShrink(true))
	pictIcons = s.Of(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(2))
	pictIcon  = s.Of(s.Width(16), s.Height(16), s.NoShrink(true))
)

// Pictogram fills a row of icons per name.
func Pictogram[N ui.ListValue[string], V ui.ListValue[float64]](label string, names N, vs V, glyph string, at *ui.Signal[int], o PictogramOptions) ui.Element {
	def(&o.Format, "%g")
	readNames, nums := list[string](names), list[float64](vs)
	per := o.Per
	if per == 0 {
		per = 1
	}
	most := func(d amounts) int { return int(math.Ceil(d.top / per)) }
	data := laid("Pictogram", label, at, amounts.count, func() amounts {
		names, vs := readNames(), nums()
		values("Pictogram", label, names, vs)
		finite("Pictogram", label, o.Per)
		if o.Per < 0 {
			panic(fmt.Sprintf("chart: Pictogram %q per must not be negative", label))
		}
		d := tally("Pictogram", label, names, vs)
		if most(d) > 100 {
			panic(fmt.Sprintf("chart: Pictogram %q needs 100 icons a row at most; raise Per", label))
		}
		return d
	})
	svg, c := icon.Must(glyph), ui.Current()
	root := ui.Column().BaseStyle(funnelBase).Style(wide).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		eachName(func() []string { return data.Get().names }, func(name string, i func() int) {
			picked := func() bool { return at.Get() == i() }
			row := kit.Press(ui.ButtonBase().BaseStyle(pictRow).Checked(picked)).
				Style(wide, s.Justify(s.Start), s.Radius(kit.Radius(1)), s.Background(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(picked()))
				}), s.Hover(s.Background(s.Palette.SurfaceHover)))
			part{root, at, "Pictogram"}.picks(row, i, func() string {
				return name + ": " + fmt.Sprintf(o.Format, nth(data.Get().vs, i()))
			}).Children(func() {
				kit.Muted(name).BaseStyle(pictName).Style(s.NoWrap(true))
				ui.Box().BaseStyle(pictIcons).Children(func() {
					each(func() int { return most(data.Get()) }, func(k int) {
						shape := ui.Icon(svg).BaseStyle(pictIcon).Style(recolor, s.TextColor(func() s.Color {
							t := c.Theme()
							if k >= int(math.Round(nth(data.Get().vs, i())/per)) {
								return t.Border
							}
							if at.Get() >= 0 && !picked() {
								return tone(t, max(i(), 0)).Alpha(0.4)
							}
							return tone(t, max(i(), 0))
						}))
						kit.Arrive(shape, kit.From{Scale: 0.4, Fade: 1}, time.Duration(k)*20*time.Millisecond)
					})
				})
			})
		})
	})
}
