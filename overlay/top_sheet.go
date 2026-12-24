package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TopSheetOptions tune a TopSheet.
type TopSheetOptions struct {
	// Close names the close button.
	Close string
	// OnClose runs as the user closes it.
	OnClose func()
}

// TopSheet is a panel dropping from the top.
func TopSheet(title string, open *ui.Signal[bool], o TopSheetOptions, content func()) {
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: TopSheet %q needs open and content", title))
	}
	def(&o.Close, "Close")
	moved(open.Get, "TopSheet", sound.Open)
	side(open, o.OnClose, title, func(back, panel ui.Element) {
		back.Style(s.Justify(s.Start))
		panel.BaseStyle(s.Padding(20), s.Gap(12)).Style(filled)
	}, func() kit.From { return kit.From{Y: -96, Fade: 1} }, func() {
		heading(title, o.Close, closer(open, o.OnClose))
		content()
	})
}
