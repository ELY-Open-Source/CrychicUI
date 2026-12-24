package input

import (
	"regexp"

	"github.com/egoist/mygo/ui"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// EmailFieldOptions tune an EmailField.
type EmailFieldOptions struct {
	// Placeholder and Error are caller copy.
	Placeholder, Error string
}

// EmailField validates its address when focus leaves.
func EmailField(label string, value *ui.Signal[string], o EmailFieldOptions) ui.Element {
	if value == nil {
		panic("input: EmailField needs a value")
	}
	def(&o.Error, "Enter a valid email address.")
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		in := themed(value, o.Placeholder)
		in.LabelledBy(name)
		forward(root, in.Element)
		problem(leftBad(in.Element, value, emailPattern.MatchString).Get, o.Error)
	})
}

// leftBad says whether in was left holding invalid text.
func leftBad(in ui.Element, value *ui.Signal[string], valid func(string) bool) *ui.Signal[bool] {
	bad := ui.NewSignal(false)
	in.OnFocus(func(on bool) { bad.Set(!on && value.Peek() != "" && !valid(value.Peek())) })
	return bad
}
