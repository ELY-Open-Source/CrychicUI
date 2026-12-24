package color

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HarmonyOptions tune a Harmony.
type HarmonyOptions struct {
	// Names title the complement, triad and analogous rows.
	Names [3]string
}

// turns are each row's hues away from the base.
var turns = [3][]float64{{180}, {120, 240}, {-30, 30}}

// Harmony offers base's complement, triad and analogous colors.
func Harmony[C s.ColorValue](label string, base C, value *ui.Signal[s.Color], o HarmonyOptions) ui.Element {
	if label == "" || value == nil {
		panic("color: Harmony needs a label and a color")
	}
	from := follow(base)
	if from == nil {
		panic(fmt.Sprintf("color: Harmony %q requires non-nil base", label))
	}
	if o.Names == ([3]string{}) {
		o.Names = [3]string{"Complement", "Triad", "Analogous"}
	}
	root := ui.Column().BaseStyle(s.Gap(8)).Style(start).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		for g, by := range turns {
			ui.Row().BaseStyle(row, s.Gap(8)).Children(func() {
				kit.Muted(o.Names[g]).BaseStyle(s.Width(96))
				swatch(from.Get, s.Size(36, 36))
				for i, turn := range by {
					col := ui.NewMemo(func() s.Color {
						l, ch, h := oklch(from.Get())
						return s.Oklch(float32(l), float32(ch), float32(h+turn)).SRGB()
					})
					pick(col, value, func() {
						root.SetChanged()
						kit.Log("Harmony", "picked", "row", g, "index", i)
					}).BaseStyle(ringBase, s.Size(36, 36))
				}
			})
		}
	})
}

// pick is a button for col, ringed while chosen.
func pick(col *ui.Memo[s.Color], value *ui.Signal[s.Color], picked func()) ui.Element {
	name, chosen := func() string { return hexOf(col.Get()) }, follow(value)
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name)).
		Style(ringLook, s.Radius(kit.Radius(1)), s.When(func() bool { return col.Get() == chosen.Get() }, ringed))
	return kit.OnClick(b, sound.Select, func() {
		if chosen.Peek() != col.Peek() {
			value.Set(col.Peek())
			picked()
		}
	}).Children(func() { swatch(col.Get, filled) })
}
