package input

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"
)

// JSONFieldOptions tune a JSONField.
type JSONFieldOptions struct {
	// Label, Placeholder and Error are caller copy.
	Label, Placeholder, Error string
}

// JSONField edits JSON and fades in validation errors.
func JSONField(value *ui.Signal[string], o JSONFieldOptions) ui.Element {
	if value == nil {
		panic("input: JSONField needs a value")
	}
	def(&o.Label, "JSON")
	def(&o.Placeholder, `{"name":"Crychic"}`)
	def(&o.Error, "Enter valid JSON.")
	root := stack(4)
	return root.Children(func() {
		name := caption(o.Label)
		in := area(value, o.Placeholder).Lines(4, 10)
		in.LabelledBy(name)
		forward(root, in.Element)
		problem(func() bool { return strings.TrimSpace(value.Get()) != "" && !json.Valid([]byte(value.Get())) }, o.Error)
	})
}
