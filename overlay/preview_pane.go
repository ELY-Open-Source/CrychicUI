package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PreviewPaneOptions tune a PreviewPane.
type PreviewPaneOptions struct {
	// Empty shows while nothing is selected.
	Empty string
}

// crossing fades a page in and out in place.
var crossing = s.Of(ui.Animate(&ui.Transition{Opacity: true}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))

// PreviewPane shows the selected item; content cross-fades by key.
func PreviewPane(label string, key func() int, o PreviewPaneOptions, content func()) ui.Element {
	bad := fmt.Sprintf("overlay: PreviewPane %q needs content and a key or -1", label)
	if label == "" || content == nil || key == nil {
		panic(bad)
	}
	def(&o.Empty, "Select an item to preview")
	root := ui.Box().BaseStyle(s.Columns(s.Tracks(s.Fr(1))), s.Padding(16)).Style(filled, edged, s.Radius(kit.Radius(1)))
	return root.Role(ui.RoleGroup).Label(label).Children(func() {
		ui.DynamicOn(func() int {
			k := key()
			if k < -1 {
				panic(bad)
			}
			return k
		}, func(k int) {
			page := ui.Column().BaseStyle(s.Gap(8)).Style(cell, crossing)
			if k < 0 {
				page.Children(func() { kit.Muted(o.Empty) })
				return
			}
			page.Children(content)
		})
	})
}
