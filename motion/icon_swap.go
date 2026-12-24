package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconSwap shows the named Lucide icon, swapping in on change.
func IconSwap[V ui.StringValue](name V) ui.Element {
	need(name, "IconSwap", "name")
	read := reader(name)
	// BaseStyle also drops the centering an Icon brings.
	return ui.Icon(func() *ui.SVG { return icon.Must(read()) }).BaseStyle(s.Size(24)).
		ContentTransition(ui.ContentTransition{})
}
