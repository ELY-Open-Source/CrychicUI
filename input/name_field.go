package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NameFieldOptions tune a NameField.
type NameFieldOptions struct {
	// Given and Family are placeholder copy.
	Given, Family string
}

// NameField edits given and family names in one row.
func NameField(given, family *ui.Signal[string], o NameFieldOptions) ui.Element {
	if given == nil || family == nil {
		panic("input: NameField needs both values")
	}
	def(&o.Given, "Given name")
	def(&o.Family, "Family name")
	root := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(8)).Style(filled)
	return root.Children(func() {
		half := func(value *ui.Signal[string], label string) {
			in := themed(value, label)
			in.Label(label).Style(s.Grow(1), s.Basis(0))
			forward(root, in.Element)
		}
		half(given, o.Given)
		half(family, o.Family)
	})
}
