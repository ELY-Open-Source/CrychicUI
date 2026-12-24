package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DrawerOptions tune a Drawer.
type DrawerOptions struct {
	// Close names the close button.
	Close string
	// OnClose runs as the user closes it.
	OnClose func()
}

// Drawer is a side panel sliding in from the end.
func Drawer(title string, open *ui.Signal[bool], o DrawerOptions, content func()) {
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: Drawer %q needs open and content", title))
	}
	def(&o.Close, "Close")
	moved(open.Get, "Drawer", sound.Open, sound.Close)
	side(open, o.OnClose, title, func(back, panel ui.Element) {
		back.Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Align(s.Stretch))
		panel.BaseStyle(s.Width(320), s.Padding(20), s.Gap(12))
	}, fromEnd(320), func() {
		heading(title, o.Close, closer(open, o.OnClose))
		content()
	})
}
