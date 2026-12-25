package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickViewOptions tune a QuickView.
type QuickViewOptions struct {
	// Close names the close button.
	Close string
}

// QuickView is a preview card scaling up over its anchor.
func QuickView(anchor ui.Element, title string, open *ui.Signal[bool], o QuickViewOptions, content func()) ui.Element {
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: QuickView %q needs open and content", title))
	}
	nonNil("QuickView", "anchor", anchor)
	def(&o.Close, "Close")
	moved(open.Get, "QuickView", sound.Open)
	changed := func() { anchor.SetChanged() }
	ui.PopoverBase(anchor, bound(open, changed), func(panel ui.Element) {
		panel.Label(title).BaseStyle(s.Width(360), s.Padding(16), s.Gap(12)).
			Style(paper, edged, shadow(12, 32, 0.2), s.Radius(kit.Radius(1.5)), centeredOn(panel, anchor))
		kit.Arrive(panel, kit.From{Scale: 0.85, Fade: 1}, 0)
		enter(panel)
		heading(title, o.Close, closer(open, changed))
		content()
	}, ui.Placement{Side: ui.SideBottom, Align: s.Center})
	return anchor
}

// centeredOn moves panel over anchor, inside the window.
func centeredOn(panel, anchor ui.Element) s.Attr {
	size, window := panel.Size(), ui.Current().Size()
	return s.Y(func() float32 {
		h, room := size.Get().Height, window.Get().Height
		if h == 0 {
			return 0
		}
		a := anchor.Bounds()
		return max(4, min(a.Y+a.H/2-h/2, room-h-4)) - panel.LayoutBounds().Y
	})
}
