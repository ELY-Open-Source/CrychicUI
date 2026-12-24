package input

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// ExpiryFieldOptions tune an ExpiryField.
type ExpiryFieldOptions struct {
	// Label and Error are caller copy.
	Label, Error string
}

// ExpiryField formats MM/YY and validates its month.
func ExpiryField(value *ui.Signal[string], o ExpiryFieldOptions) ui.Element {
	if value == nil {
		panic("input: ExpiryField needs a value")
	}
	def(&o.Label, "Expiry")
	def(&o.Error, "Use a month from 01 to 12.")
	root := stack(4)
	return root.Children(func() {
		name := caption(o.Label)
		in := themed(value, "MM/YY")
		in.LabelledBy(name)
		forwardIf(root, in.Element, shaped(in, value, formatExpiry))
		problem(func() bool { return len(value.Get()) == 5 && !validExpiry(value.Get()) }, o.Error)
	})
}

// formatExpiry inserts the MM/YY separator.
func formatExpiry(s string) string {
	d := asciiDigits(s)
	if len(d) > 4 {
		d = d[:4]
	}
	if len(d) > 2 {
		return d[:2] + "/" + d[2:]
	}
	return d
}

// validExpiry checks the month of a complete MM/YY value.
func validExpiry(s string) bool {
	month, err := strconv.Atoi(strings.TrimSuffix(s[:2], "/"))
	return err == nil && month >= 1 && month <= 12
}
