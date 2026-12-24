package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// ModalOptions tune a Modal.
type ModalOptions struct {
	// Close names the close button.
	Close string
	// OnClose runs as the user closes it.
	OnClose func()
}

// Modal is a titled dialog scaling in over a dim.
func Modal(title string, open *ui.Signal[bool], o ModalOptions, content func()) {
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: Modal %q needs open and content", title))
	}
	def(&o.Close, "Close")
	moved(open.Get, "Modal", sound.Open, sound.Close)
	dialog(open, o.OnClose, title, 440, func() {
		heading(title, o.Close, closer(open, o.OnClose))
		content()
	})
}
