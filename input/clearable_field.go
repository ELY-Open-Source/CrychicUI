package input

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// ClearableFieldOptions tune a ClearableField.
type ClearableFieldOptions struct {
	// Placeholder and Clear label the field and action.
	Placeholder, Clear string
}

// ClearableField shows a clear button while text is present.
func ClearableField(label string, value *ui.Signal[string], o ClearableFieldOptions) ui.Element {
	if value == nil {
		panic("input: ClearableField needs a value")
	}
	def(&o.Clear, "Clear "+label)
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		frame().Children(func() {
			in := bare(value, o.Placeholder, fieldPad)
			in.LabelledBy(name)
			forward(root, in.Element)
			clearButton(o.Clear, value, 8, func() {
				root.SetChanged()
				kit.Log("ClearableField", "cleared")
			})
		})
	})
}
