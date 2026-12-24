package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LabelOptions tune a Label.
type LabelOptions struct {
	// Required shows a danger mark; read once.
	Required bool
}

var labelBase = s.Of(row, s.Gap(4))

// Label is medium text with an optional required mark.
func Label[V ui.StringValue](text V, o LabelOptions) ui.Element {
	need("Label", "", "text", text)
	return ui.Row().BaseStyle(labelBase).Style(s.FontWeight(s.Medium)).Children(func() {
		crossFade(ui.Text(text))
		if o.Required {
			kit.Arrive(ui.Text("*").Style(s.TextColor(s.Palette.Danger)), kit.From{Scale: 0.5, Fade: 1}, 0)
		}
	})
}
