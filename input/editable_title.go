package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditableTitleOptions tune an EditableTitle.
type EditableTitleOptions struct {
	// Placeholder shows while the title is empty.
	Placeholder string
}

// EditableTitle is a heading-sized inline edit.
func EditableTitle(value *ui.Signal[string], o EditableTitleOptions) ui.Element {
	def(&o.Placeholder, "Untitled")
	return inlineEdit(value, 1.5, s.FontWeight(s.Bold), o.Placeholder)
}
