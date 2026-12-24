package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var setLook = s.Of(s.Background(s.Transparent),
	s.Checked(s.Background(s.LightDark(s.Palette.Background, s.Palette.SurfacePressed)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: kit.Shade(0.12)})))

// ToggleSet is joined toggles choosing several.
func ToggleSet[V ui.ListValue[string]](label string, list V, selected *ui.Signal[[]string]) ui.Element {
	name := who("ToggleSet", label)
	items := options(name, list)
	subset(name, items, selected)
	if label == "" {
		panic("choice: " + name + " needs a label")
	}
	var root ui.Element
	root = ui.ToggleGroup(func() {
		ui.For(items, same, func(item string) {
			b := toggled(ui.RoleToggleButton, holds(selected, item), func() {
				selected.Set(flip(selected.Peek(), item))
				root.SetChanged()
				kit.Log("ToggleSet", "toggled", "count", len(selected.Peek()))
			}).Label(item).BaseStyle(pill).Style(setLook, s.Radius(corner(-0.5, 0)))
			kit.Press(b).Children(func() { ui.Text(item).Style(single) })
		})
	}).Label(label)
	return root.BaseStyle(segmentTrack).Style(trackLook, s.Radius(kit.Radius(1)))
}
