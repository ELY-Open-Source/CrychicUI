package navigation

import (
	"reflect"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TopBarOptions tune a TopBar.
type TopBarOptions struct {
	// Back names the back button.
	Back string
	// OnBack runs as the user presses it.
	OnBack func()
}

var (
	topBase = s.Of(across, s.Height(56), s.Gap(8), s.Padding(0, 8))
	topEnd  = s.Of(across, s.Gap(4))
)

// TopBar is a title between back and actions; titles cross-fade.
func TopBar[V ui.StringValue](title V, o TopBarOptions, actions func()) ui.Element {
	if reflect.ValueOf(title).IsZero() {
		panic("navigation: TopBar needs a title")
	}
	def(&o.Back, "Back")
	root := ui.Row().BaseStyle(topBase).Style(fill, framed, s.Background(s.Palette.Surface), s.Radius(kit.Radius(1)))
	return root.Children(func() {
		button.IconButton(o.Back, "chevron-left", func() {
			if o.OnBack != nil {
				o.OnBack()
			}
		})
		ui.Text(title).Style(bold, single, s.Grow(1)).ContentTransition(ui.ContentTransition{})
		if actions != nil {
			ui.Row().BaseStyle(topEnd).Children(actions)
		}
	})
}
