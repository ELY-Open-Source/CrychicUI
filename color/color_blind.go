package color

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorBlindOptions tune a ColorBlind.
type ColorBlindOptions struct {
	// Names title the normal, protan, deutan and tritan rows.
	Names [4]string
}

// ColorBlind shows colors as color-blind eyes see them.
func ColorBlind[V ui.ListValue[s.Color]](colors V, o ColorBlindOptions) ui.Element {
	const need = "color: ColorBlind needs colors"
	list := followAll(colors)
	if list == nil || len(list.Peek()) == 0 {
		panic(need)
	}
	if o.Names == ([4]string{}) {
		o.Names = [4]string{"Normal", "Protan", "Deutan", "Tritan"}
	}
	return ui.Column().BaseStyle(s.Gap(6)).Style(start).Children(func() {
		for k, name := range o.Names {
			line := ui.Row().BaseStyle(row, s.Gap(4)).Role(ui.RoleGroup).Label(name)
			kit.Arrive(line, kit.From{X: -8, Fade: 1}, time.Duration(k)*60*time.Millisecond).Children(func() {
				kit.Muted(name).BaseStyle(s.Width(72))
				ui.For(func() []int {
					n := len(list.Get())
					if n == 0 {
						panic(need)
					}
					return places(n)
				}, func(i int) int { return i }, func(i int) {
					swatch(func() s.Color {
						col := nth(list.Get(), i)
						if k > 0 {
							col = seen(col, k-1)
						}
						return col
					}, s.Size(32, 32))
				})
			})
		}
	})
}
