package input

import (
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileNameFieldOptions tune a FileNameField.
type FileNameFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// FileNameField edits a name while its extension stays fixed.
func FileNameField(label string, name *ui.Signal[string], extension string, o FileNameFieldOptions) ui.Element {
	if name == nil || strings.TrimSpace(extension) == "" {
		panic("input: FileNameField needs a name and extension")
	}
	root := stack(4)
	return root.Children(func() {
		title := caption(label)
		frame().Children(func() {
			in := bare(name, o.Placeholder, fieldPad)
			in.LabelledBy(title)
			forward(root, in.Element)
			kit.Muted("." + strings.TrimPrefix(extension, ".")).BaseStyle(s.Padding(8, 12, 8, 0))
		})
	})
}
