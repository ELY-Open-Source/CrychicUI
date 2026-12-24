package navigation

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is a step's ID, title and description.
type Step struct{ ID, Title, Detail string }

var (
	trackBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.NoShrink(true), s.Gap(12))
	trackSide = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.NoShrink(true))
	trackDot  = s.Of(center, s.Size(28, 28))
	trackLine = s.Of(s.Direction(s.Vertical), s.MinHeight(16), s.Margin(4, 0))
	trackText = s.Of(upward, s.Gap(2), s.Padding(4, 0, 16, 0))
)

// StepperNav is vertical steps with descriptions; lines fill.
func StepperNav(label string, steps []Step, current *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("navigation: StepperNav %q needs two steps and a current one", label)
	if label == "" || len(steps) < 2 || current == nil {
		panic(bad)
	}
	ids := make([]string, len(steps))
	for i, p := range steps {
		if p.Title == "" {
			panic(fmt.Sprintf("navigation: StepperNav %q steps need titles", label))
		}
		ids[i] = p.ID
	}
	kit.Unique(ids, same, who("StepperNav", label))
	oneOf(bad, ids, current)
	at, size := place(ids, current), kit.Rem(0.85)
	root := ui.Column().BaseStyle(upward, s.Width(320)).FocusGroup(ui.Vertical).Label(label)
	return root.Children(func() {
		for i, p := range steps {
			done, on := func() bool { return i < at() }, func() bool { return i == at() }
			b := kit.Press(ui.ButtonBase().Label(p.Title).Checked(on).BaseStyle(trackBase).Style(fill, s.Radius(kit.Radius(1))))
			kit.OnClick(b, sound.Select, choose(root, "StepperNav", current, p.ID, i)).Children(func() {
				ui.Column().BaseStyle(trackSide).Children(func() {
					stepped(trackDot, strconv.Itoa(i+1), 0.8, done, on)
					if i < len(steps)-1 {
						ui.Column().BaseStyle(trackLine).Style(lineLook, s.Grow(1), s.Width(2)).Children(func() { filling(done) })
					}
				})
				ui.Column().BaseStyle(trackText).Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(p.Title).Style(named, bold, single, s.When(func() bool { return i <= at() }, namedOn))
					if p.Detail != "" {
						kit.Muted(p.Detail).Style(s.FontSize(size))
					}
				})
			})
		}
	})
}
