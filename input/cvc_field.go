package input

import "github.com/egoist/mygo/ui"

// CVCFieldOptions tune a CVCField.
type CVCFieldOptions struct {
	// Label and Error are caller copy.
	Label, Error string
}

// CVCField is three or four masked digits.
func CVCField(value *ui.Signal[string], o CVCFieldOptions) ui.Element {
	if value == nil {
		panic("input: CVCField needs a value")
	}
	def(&o.Label, "CVC")
	def(&o.Error, "Use three or four digits.")
	root := stack(4)
	return root.Children(func() {
		name := caption(o.Label)
		in := themed(value, o.Label).Password(true)
		in.LabelledBy(name)
		forwardIf(root, in.Element, shaped(in, value, cvcDigits))
		problem(func() bool { return len(value.Get()) > 0 && len(value.Get()) < 3 }, o.Error)
	})
}

// cvcDigits keeps the first four digits.
func cvcDigits(s string) string {
	d := asciiDigits(s)
	return d[:min(len(d), 4)]
}
