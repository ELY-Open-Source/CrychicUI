package input

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// MaskedFieldOptions tune a MaskedField.
type MaskedFieldOptions struct {
	// Label and Placeholder are caller copy.
	Label, Placeholder string
}

// MaskedField fills a mask such as ###-##-####.
func MaskedField(label string, value *ui.Signal[string], mask string, o MaskedFieldOptions) ui.Element {
	if value == nil || !strings.Contains(mask, "#") {
		panic("input: MaskedField needs a value and digit slots")
	}
	def(&o.Label, label)
	def(&o.Placeholder, mask)
	root := stack(4)
	return root.Children(func() {
		name := caption(o.Label)
		in := themed(value, o.Placeholder)
		in.LabelledBy(name)
		forwardIf(root, in.Element, shaped(in, value, func(text string) string { return applyDigitMask(text, mask) }))
	})
}

// applyDigitMask fills # slots with typed digits.
func applyDigitMask(text, mask string) string {
	digits := asciiDigits(text)
	var out strings.Builder
	at := 0
	for _, r := range mask {
		if r == '#' {
			if at >= len(digits) {
				return out.String()
			}
			out.WriteByte(digits[at])
			at++
		} else if at > 0 {
			out.WriteRune(r)
		}
	}
	return out.String()
}
