package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToTopOptions tune a ToTop.
type ToTopOptions struct {
	// After is how far down the button appears.
	After float32
	// OnTop runs as the user presses the button.
	OnTop func()
}

var (
	topButton = s.Of(center, s.Size(40, 40))
	topLook   = s.Of(round, framed, s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: kit.Shade(0.12)}),
		s.Enter(s.Y(16), s.Opacity(0)), s.Exit(s.Y(16), s.Opacity(0)))
)

// ToTop appears past a scroll and scrolls st back up.
func ToTop(label string, st *ui.ScrollState, o ToTopOptions) ui.Element {
	if label == "" || st == nil || o.After < 0 || !finite(o.After) {
		panic(fmt.Sprintf("navigation: ToTop %q needs a label, a scroll and a finite After", label))
	}
	return ui.Box().Children(func() {
		ui.Show(passed(st, o.After, 60), func() {
			up := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).BaseStyle(topButton).Style(topLook))
			kit.OnClick(up, sound.Tap, func() {
				st.ScrollTo(st.X(), 0, ui.Smooth)
				kit.Log("ToTop", "scrolled up")
				if o.OnTop != nil {
					o.OnTop()
				}
			}).Children(func() { glyph("arrow-up") })
		})
	})
}
