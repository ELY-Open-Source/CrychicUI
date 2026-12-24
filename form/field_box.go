package form

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FieldBox frames fields under a legend; it fades in.
func FieldBox(legend string, content func()) ui.Element {
	if legend == "" || content == nil {
		panic("form: FieldBox needs a legend and content")
	}
	box := ui.Fieldset(legend, content).Style(filled, s.Gap(kit.Space(3)), s.Padding(kit.Space(4)),
		s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	return kit.Arrive(box, kit.From{Fade: 1}, 0)
}
