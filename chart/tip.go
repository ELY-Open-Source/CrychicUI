package chart

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tipDelay is the engine's own wait before a tip.
const tipDelay = 600 * time.Millisecond

var (
	tipPlace = ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 6}
	tipLook  = s.Of(s.MaxWidth(320), s.Padding(4, 8), s.Radius(5), s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.2)}))
)

// tip shows late words, which the engine's Tooltip misses.
type tip struct {
	// rested lags over; keyed is set while keys move.
	rested, keyed *ui.Signal[bool]
	stop          func()
}

// newTip shows text by box while over or by keys.
func newTip(box ui.Element, over func() bool, text func() string) *tip {
	c := ui.Current()
	t := &tip{rested: ui.NewSignal(false), keyed: ui.NewSignal(false), stop: func() {}}
	ui.OnCleanup(func() { t.stop() })
	ui.Watch(over, func(on, _ bool) {
		wait := c.Theme().TooltipDelay
		if wait == 0 {
			wait = tipDelay
		}
		// Between two parts the next tip comes at once.
		if !on {
			wait = wait * 2 / 3
		}
		t.stop()
		t.stop = c.After(max(wait, 0), func() { t.rested.Set(on) })
	})
	ui.Show(func() bool { return text() != "" && (t.keyed.Get() || over() && t.rested.Get()) }, func() {
		ui.AttachTo(box, tipPlace, func(panel ui.Element) {
			panel.BaseStyle(tipLook).PassThrough(true).Role(ui.RoleTooltip).
				Style(s.FontSize(func() float32 { return c.Theme().FontSize - 1 }))
			ui.Text(text)
		})
	})
	return t
}

// hide drops the tip until the next part.
func (t *tip) hide() {
	t.stop()
	t.rested.Set(false)
	t.keyed.Set(false)
}
