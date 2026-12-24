package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ExpandButtonOptions tune an ExpandButton.
type ExpandButtonOptions struct {
	// Label names the action.
	Label string
}

// ExpandButton turns its chevron one hundred eighty degrees.
func ExpandButton(expanded *ui.Signal[bool], o ExpandButtonOptions) ui.Element {
	if expanded == nil {
		panic("button: ExpandButton needs state")
	}
	if o.Label == "" {
		o.Label = "Expand"
	}
	b := square(o.Label).Expanded(expanded).Style(start, surface, s.Radius(kit.Radius(1)))
	return toggles(b, expanded, "ExpandButton", "expanded").Children(func() {
		glyph("chevron-down").Style(snappy, s.When(expanded, s.Rotate(180)))
	})
}
