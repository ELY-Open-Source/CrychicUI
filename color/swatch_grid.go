package color

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwatchGridOptions tune a SwatchGrid.
type SwatchGridOptions struct {
	// Columns per row; 8 when zero.
	Columns int
	// Names name the swatches; their hex when empty.
	Names []string
}

// SwatchGrid picks one of its colors; the chosen one rings.
func SwatchGrid(label string, colors []s.Color, value *ui.Signal[s.Color], o SwatchGridOptions) ui.Element {
	if o.Columns == 0 {
		o.Columns = 8
	}
	if label == "" || len(colors) == 0 || value == nil || o.Columns < 1 || o.Names != nil && len(o.Names) != len(colors) {
		panic(fmt.Sprintf("color: SwatchGrid %q needs colors, a color, Columns >= 1 and a name per color", label))
	}
	list, now := followAll(colors), follow(value)
	// Of repeated colors only the first one rings.
	first := func() int { return slices.Index(list.Get(), now.Get()) }
	chosen := ui.NewSignal(-1)
	ui.Watch(first, func(i, _ int) { chosen.Set(i) })
	const size, gap = 32, 6
	wide := s.MaxWidth(float32(o.Columns)*(size+gap) - gap)
	var root ui.Element
	root = ui.RadioGroup(func() {
		for i, col := range colors {
			shown := func() s.Color { return list.Get()[i] }
			name := func() string { return hexOf(shown()) }
			if o.Names != nil {
				name = func() string { return o.Names[i] }
			}
			b := kit.Press(ui.RadioBase(chosen, i).BaseStyle(ringBase, s.Size(size, size)).Label(name).Tooltip(name)).
				Style(ringLook, s.Radius(kit.Radius(1)), s.Hover(s.BorderColor(s.Palette.Border)), s.Checked(ringed))
			kit.OnChange(b, sound.Select).OnChange(func() {
				if now.Peek() != shown() {
					value.Set(col)
					root.SetChanged()
					kit.Log("SwatchGrid", "picked", "index", i)
				}
				// It may repeat a color, or the caller refused it.
				chosen.Set(first())
			})
			b.Children(func() { swatch(shown, filled) })
		}
	})
	return root.BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(gap), wide).Label(label)
}
