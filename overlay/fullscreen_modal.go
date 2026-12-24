package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FullscreenModalOptions tune a FullscreenModal.
type FullscreenModalOptions struct {
	// Close names the close button.
	Close string
	// OnClose runs as the user closes it.
	OnClose func()
}

// FullscreenModal fills the window and slides up.
func FullscreenModal(title string, open *ui.Signal[bool], o FullscreenModalOptions, content func()) {
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: FullscreenModal %q needs open and content", title))
	}
	def(&o.Close, "Close")
	moved(open.Get, "FullscreenModal", sound.Open)
	side(open, o.OnClose, title, func(_, panel ui.Element) {
		panel.BaseStyle(s.Padding(24), s.Gap(16)).Style(filled, s.Height(s.Fill))
	}, func() kit.From { return kit.From{Y: 96, Fade: 1} }, func() {
		heading(title, o.Close, closer(open, o.OnClose))
		ui.Column().Style(filled, s.Grow(1)).Children(content)
	})
}
