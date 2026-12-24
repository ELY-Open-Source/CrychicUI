package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContainerOptions tune a Container.
type ContainerOptions struct {
	// MaxWidth follows; nil or zero is 64 rem.
	MaxWidth func() float32
}

// Container is a centered, padded page column; its width animates.
func Container(o ContainerOptions, content func()) ui.Element {
	need("Container", "content", content)
	page := kit.Rem(64)
	most := func() float32 {
		if o.MaxWidth == nil {
			return page()
		}
		w := o.MaxWidth()
		if !finite(w) || w < 0 {
			panic("layout: Container MaxWidth must be finite and non-negative")
		}
		if w == 0 {
			return page()
		}
		return w
	}
	return ui.Column().BaseStyle(s.Padding(24)).
		Style(sized, s.Width(s.Fill), s.MaxWidth(most), s.Margin(0, s.AutoMargin)).Children(content)
}
