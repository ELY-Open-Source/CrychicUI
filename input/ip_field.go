package input

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// IPFieldOptions tune an IPField.
type IPFieldOptions struct {
	// Label, Placeholder and Error are caller copy.
	Label, Placeholder, Error string
}

// IPField edits four octets and validates their range.
func IPField(value *ui.Signal[string], o IPFieldOptions) ui.Element {
	if value == nil {
		panic("input: IPField needs a value")
	}
	def(&o.Label, "IP address")
	def(&o.Placeholder, "192.168.0.1")
	def(&o.Error, "Each octet must be 0 through 255.")
	root := stack(4)
	return root.Children(func() {
		name := caption(o.Label)
		in := themed(value, o.Placeholder)
		in.LabelledBy(name)
		forwardIf(root, in.Element, shaped(in, value, formatIPv4))
		problem(func() bool { return value.Get() != "" && !validIPv4(value.Get()) }, o.Error)
	})
}

// formatIPv4 groups digits and preserves typed octet boundaries.
func formatIPv4(s string) string {
	if strings.Contains(s, ".") {
		parts := strings.Split(s, ".")
		var octets []string
		for _, part := range parts {
			digits := asciiDigits(part)
			for len(digits) > 3 && len(octets) < 3 {
				octets = append(octets, digits[:3])
				digits = digits[3:]
			}
			octets = append(octets, digits)
		}
		if len(octets) > 4 {
			octets = octets[:4]
		}
		return strings.Join(octets, ".")
	}
	digits := asciiDigits(s)
	if len(digits) > 12 {
		digits = digits[:12]
	}
	var parts []string
	for len(digits) > 3 && len(parts) < 3 {
		parts = append(parts, digits[:3])
		digits = digits[3:]
	}
	if digits != "" {
		parts = append(parts, digits)
	}
	return strings.Join(parts, ".")
}

// validIPv4 checks all four octets' range.
func validIPv4(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n > 255 {
			return false
		}
	}
	return true
}
