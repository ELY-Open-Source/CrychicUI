package display

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconViewOptions tune an IconView.
type IconViewOptions struct {
	// Size is the icon's edge in DIPs; zero is 16.
	Size float32
}

// IconView shows a Lucide icon with swapping content.
func IconView[N ui.StringValue](name N, o IconViewOptions) ui.Element {
	read := text(name, "IconView", "name")
	if !finite(float64(o.Size)) || o.Size < 0 {
		panic("display: IconView size must be finite and positive")
	}
	el := ui.Icon(func() *ui.SVG { return icon.Must(read()) }).ContentTransition(ui.ContentTransition{})
	if o.Size == 0 {
		return el.BaseStyle(s.Size(16, 16))
	}
	return el.BaseStyle().Style(s.Size(o.Size, s.Length(o.Size)))
}
