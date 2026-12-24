package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThemeToggleOptions tune a ThemeToggle.
type ThemeToggleOptions struct {
	// Label names the action.
	Label string
}

// ThemeToggle swaps sun and moon with a turn.
func ThemeToggle(dark *ui.Signal[bool], o ThemeToggleOptions) ui.Element {
	if dark == nil {
		panic("button: ThemeToggle needs state")
	}
	if o.Label == "" {
		o.Label = "Toggle theme"
	}
	b := square(o.Label).Checked(dark).Style(start, surface, s.Radius(999))
	return toggles(b, dark, "ThemeToggle", "dark").Children(func() {
		swapping(pick(dark, "sun", "moon")).Style(snappy, s.When(dark, s.Rotate(180)))
	})
}
