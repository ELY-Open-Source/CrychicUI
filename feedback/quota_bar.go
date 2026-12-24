package feedback

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuotaBarOptions tune a QuotaBar.
type QuotaBarOptions struct {
	// Format writes used and limit; "%.0f of %.0f" when empty.
	Format string
}

// QuotaBar is used of a limit; Warning past 80%.
func QuotaBar[V ui.FloatValue](label string, used V, limit float64, o QuotaBarOptions) ui.Element {
	const text = "feedback: QuotaBar needs a label, used >= 0 and a finite limit > 0"
	if label == "" || !(limit > 0) || math.IsInf(limit, 0) {
		panic(text)
	}
	needed("QuotaBar", label, "used", used)
	def(&o.Format, "%.0f of %.0f")
	read := number(used)
	v := ui.NewMemo(func() float64 {
		x := read()
		if !(x >= 0) || math.IsInf(x, 0) {
			panic(text)
		}
		return x
	})
	fill := ui.AnimateTo(func() float32 { return float32(min(v.Get()/limit, 1)) }, ui.Smooth)
	tint := func() s.Color {
		switch x := v.Get(); {
		case x >= limit:
			return s.Palette.Danger
		case x/limit > 0.8:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
	return ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
		ui.Row().Children(func() {
			ui.Text(label).Style(s.Grow(1))
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, v.Get(), limit) }).
				Style(s.TextColor(s.Palette.TextMuted), s.FontSize(kit.Rem(0.85)))
		})
		track(6, 0.75).Role(ui.RoleMeter).Label(label).Range(0, limit, v).Children(func() {
			ui.Box().Style(lane, eased, s.Radius(kit.Space(0.75)), s.Background(tint), share(fill.Get))
		})
	})
}
