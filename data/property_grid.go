package data

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Property names a signal of string, bool or float64.
type Property struct {
	Name  string
	Value any
	// Min, Max and Step bound a number.
	Min, Max, Step float64
}

// PropertyGrid edits typed properties, one row each.
func PropertyGrid(label string, props []Property) ui.Element {
	name := who("PropertyGrid", label)
	if label == "" || len(props) == 0 {
		panic(name + " needs properties")
	}
	for _, p := range props {
		if kit.IsNil(p.Value) {
			panic(fmt.Sprintf("%s cannot edit %T", name, p.Value))
		}
		if v, ok := p.Value.(*ui.Signal[float64]); ok {
			needs(fmt.Sprintf("%s number %q needs finite Min < Max, Step and value", name, p.Name), func() bool {
				now := v.Get()
				return finite64(p.Min) && finite64(p.Max) && finite64(p.Step) && finite64(now) && p.Max > p.Min && p.Step >= 0 &&
					now >= p.Min && now <= p.Max
			})
		}
	}
	unique("PropertyGrid", label, props, func(p Property) string { return p.Name })
	root := frame(label)
	return root.Children(func() {
		for i, p := range props {
			row := ui.Row().BaseStyle(rowBase, s.Padding(6, 12)).Style(filled, tinting)
			kit.Arrive(row, kit.From{Y: 8, Fade: 1}, time.Duration(i)*30*time.Millisecond).Children(func() {
				kit.Muted(p.Name).Style(s.Width(kit.Space(36)), kept, single)
				var e ui.Element
				switch v := p.Value.(type) {
				case *ui.Signal[string]:
					e = ui.TextInput(v).Label(p.Name).Style(rest)
				case *ui.Signal[bool]:
					e = ui.Switch(v, "").Label(p.Name)
				case *ui.Signal[float64]:
					step := p.Step
					if step == 0 {
						step = 1
					}
					e = ui.NumberInput(v, p.Min, p.Max, step).Label(p.Name).Style(rest)
				default:
					panic(fmt.Sprintf("%s cannot edit %T", name, p.Value))
				}
				kit.OnChange(e, sound.Tick).OnChange(func() {
					root.SetChanged()
					kit.Log("PropertyGrid", "edited", "index", i)
				})
			})
		}
	})
}
