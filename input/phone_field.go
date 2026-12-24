package input

import (
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PhoneFieldOptions tune a PhoneField.
type PhoneFieldOptions struct {
	// CountryCode and Placeholder are caller copy.
	CountryCode, Placeholder string
}

// PhoneField groups digits as they are typed.
func PhoneField(label string, value *ui.Signal[string], o PhoneFieldOptions) ui.Element {
	if value == nil {
		panic("input: PhoneField needs a value")
	}
	def(&o.CountryCode, "+1")
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		frame().Children(func() {
			kit.Muted(o.CountryCode).BaseStyle(s.Padding(8, 0, 8, 12))
			in := bare(value, o.Placeholder, prefixed)
			in.LabelledBy(name)
			forwardIf(root, in.Element, shaped(in, value, func(text string) string { return groupDigits(text, []int{3, 3, 4}) }))
		})
	})
}

// groupDigits groups digits by the given widths.
func groupDigits(s string, widths []int) string {
	d := asciiDigits(s)
	var parts []string
	for _, w := range widths {
		if len(d) <= w {
			break
		}
		parts = append(parts, d[:w])
		d = d[w:]
	}
	if d != "" {
		parts = append(parts, d)
	}
	return strings.Join(parts, " ")
}
