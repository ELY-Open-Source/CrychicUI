package input

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnitFieldOptions tune a UnitField.
type UnitFieldOptions struct {
	// Min, Max and Step bound the number.
	Min, Max, Step float64
}

// UnitField pairs a number with a unit select.
func UnitField(label string, value *ui.Signal[float64], unit *ui.Signal[string], units []string, o UnitFieldOptions) ui.Element {
	const need = "input: UnitField needs a finite value and selected unit"
	if value == nil || unit == nil {
		panic(need)
	}
	if o.Step == 0 {
		o.Step = 1
	}
	if o.Max == 0 {
		o.Max = 1000000
	}
	ui.Effect(func() {
		if !finite(value.Get()) || !slices.Contains(units, unit.Get()) {
			panic(need)
		}
	})
	if !finite(o.Min) || !finite(o.Max) || !finite(o.Step) || o.Step <= 0 || o.Min > o.Max {
		panic("input: UnitField needs units and a valid range")
	}
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		frame().BaseStyle(across, s.Gap(8)).Children(func() {
			// NumberInput rounds what it is given: not the caller's value.
			whole := rounded(value, o.Step)
			shown := part(whole)
			in := ui.NumberInput(shown, o.Min, o.Max, o.Step).LabelledBy(name)
			in.Style(flexible, s.PaddingY(kit.Space(2)), s.PaddingLeft(kit.Space(3)))
			forwardPart(root, in, shown, whole, func() { value.Set(shown.Peek()) })
			ui.MenuButton("", func(m *ui.Menu) {
				for _, choice := range units {
					m.Item(choice).Checked(choice == unit.Peek()).OnClick(func() {
						if choice != unit.Peek() {
							unit.Set(choice)
							root.SetChanged()
						}
						sound.Play(sound.Select)
						kit.Log("UnitField", "unit")
					})
				}
			}).Label(unit).Children(func() { ui.Text(unit).ContentTransition(ui.ContentTransition{}) })
		})
	})
}
