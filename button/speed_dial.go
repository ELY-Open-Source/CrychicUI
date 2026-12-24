package button

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpeedDialAction names one fanned-out action; ID is its key.
type SpeedDialAction struct{ ID, Label, Icon string }

// SpeedDialOptions tune a SpeedDial.
type SpeedDialOptions struct {
	// Label names the main action.
	Label string
}

var (
	dialBase = s.Of(s.Align(s.End), s.Gap(8))
	dropped  = s.Exit(s.Y(8), s.Opacity(0))
)

// SpeedDial fans actions out with a stagger.
func SpeedDial(open *ui.Signal[bool], actions []SpeedDialAction, selected *ui.Signal[string], o SpeedDialOptions) ui.Element {
	const bad = "button: SpeedDial needs state and actions"
	if open == nil {
		panic(bad)
	}
	if o.Label == "" {
		o.Label = "Actions"
	}
	items := make([]Item, len(actions))
	for i, a := range actions {
		items[i] = Item{a.ID, a.Label}
	}
	choices(fmt.Sprintf("button: SpeedDial %q", o.Label), bad, items, selected)
	root := ui.Column().BaseStyle(dialBase).Style(start)
	return root.Children(func() {
		ui.Show(open, func() {
			for i, action := range actions {
				delay := time.Duration(i) * 30 * time.Millisecond
				b := textBase("SpeedDial", action.Label).
					Style(surface, dropped, ui.Animate(&ui.Transition{Animation: ui.Snappy, ExitDelay: delay}))
				kit.OnClick(kit.Arrive(b, kit.From{Y: 8, Fade: 1}, delay), sound.Tap, func() {
					selected.Set(action.ID)
					open.Set(false)
					kit.Log("SpeedDial", "selected", "index", i)
					root.SetChanged()
				}).Children(func() {
					glyph(action.Icon)
					words(action.Label)
				})
			}
		})
		name := pick(open, "x", "plus")
		floating(o.Label).OnClick(func() {
			open.Set(!open.Peek())
			sound.Play(openCue(open.Peek()))
			kit.Log("SpeedDial", "toggled", "open", open.Peek())
			root.SetChanged()
		}).Children(func() { ui.Icon(func() *ui.SVG { return icon.Must(name()) }).Style(small) })
	})
}
