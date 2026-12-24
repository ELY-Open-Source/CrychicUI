package input

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TemplateFieldOptions tune a TemplateField.
type TemplateFieldOptions struct {
	// Placeholder and Insert are caller copy.
	Placeholder, Insert string
}

// TemplateField inserts variable tokens from a menu.
func TemplateField(label string, value *ui.Signal[string], variables []string, o TemplateFieldOptions) ui.Element {
	if value == nil || len(variables) == 0 {
		panic("input: TemplateField needs a value and variables")
	}
	def(&o.Insert, "Insert variable")
	root := stack(8)
	return root.Children(func() {
		name := caption(label)
		in := area(value, o.Placeholder).Lines(3, 8)
		in.LabelledBy(name)
		forward(root, in.Element)
		ui.MenuButton(o.Insert, func(m *ui.Menu) {
			for _, variable := range variables {
				m.Item(variable).OnClick(func() {
					value.Set(value.Peek() + "{" + variable + "}")
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("TemplateField", "inserted", "count", len(value.Peek()))
				})
			}
		}).Style(s.AlignSelf(s.Start))
	})
}
