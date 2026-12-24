package color

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NamedColor is a color and what people call it.
type NamedColor struct {
	Name  string
	Color s.Color
}

// ColorName shows the nearest of names for value; it cross-fades.
func ColorName[C s.ColorValue](value C, names []NamedColor) ui.Element {
	if len(names) == 0 {
		panic("color: ColorName needs names")
	}
	for i, n := range names {
		if n.Name == "" {
			panic(fmt.Sprintf("color: ColorName entry %d has no name", i))
		}
	}
	col := follow(value)
	if col == nil {
		panic("color: ColorName requires non-nil value")
	}
	c := ui.Current()
	nearest := func() string {
		best, near := "", math.Inf(1)
		l, a, b := oklab(col.Get())
		for _, n := range names {
			nl, na, nb := oklab(c.Theme().Resolve(n.Color))
			if d := math.Hypot(math.Hypot(l-nl, a-na), b-nb); d < near {
				best, near = n.Name, d
			}
		}
		return best
	}
	return ui.Row().BaseStyle(row, s.Gap(8)).Style(start).Children(func() {
		swatch(col.Get, s.Size(32, 32))
		ui.Column().Children(func() {
			ui.Text(nearest).Style(bold).ContentTransition(ui.ContentTransition{})
			kit.Muted(func() string { return hexOf(col.Get()) }).ContentTransition(ui.ContentTransition{})
		})
	})
}
