package navigation

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FloatingNavOptions tune a FloatingNav.
type FloatingNavOptions struct {
	// After is how far down the pill appears.
	After float32
}

var (
	floatBase = s.Of(across, s.Gap(2), s.Padding(4))
	floatLook = s.Of(round, framed, s.Background(s.Palette.Background),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: kit.Shade(0.12)}), gliding, s.Enter(s.Y(-16), s.Opacity(0)), s.Exit(s.Y(-16), s.Opacity(0)))
	gliding = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond}})
)

// passed tells whether st is past after, or the default.
func passed(st *ui.ScrollState, after, units float32) func() bool {
	usual := kit.Space(units)
	return func() bool {
		if after == 0 {
			return st.Y() > usual()
		}
		return st.Y() > after
	}
}

func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

// FloatingNav is a pill nav sliding down past After.
func FloatingNav(label string, links []string, active *ui.Signal[string], st *ui.ScrollState, o FloatingNavOptions) ui.Element {
	tabs("FloatingNav", label, links, active)
	if st == nil || o.After < 0 || !finite(o.After) {
		panic(fmt.Sprintf("navigation: FloatingNav %q needs a scroll and a finite After", label))
	}
	root := ui.Row().BaseStyle(across, s.Justify(s.Center)).Style(fill)
	return root.Children(func() {
		ui.Show(passed(st, o.After, 40), func() {
			slide := slides()
			ui.Row().BaseStyle(floatBase).Style(floatLook).FocusGroup(ui.Horizontal).Label(label).Children(func() {
				for i, l := range links {
					on := func() bool { return active.Get() == l }
					b := kit.Press(ui.ButtonBase().Label(l).Checked(on).BaseStyle(line).Style(round))
					kit.OnClick(b, sound.Tap, choose(root, "FloatingNav", active, l, i)).Children(func() {
						ui.Show(on, func() { ui.Box().Style(cover, round, tint, slide) })
						ui.Row().BaseStyle(rowPad).Children(func() { ui.Text(l).Style(single) })
					})
				}
			})
		})
	})
}
