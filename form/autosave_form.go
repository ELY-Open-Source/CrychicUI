package form

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// AutosaveFormOptions tune an AutosaveForm.
type AutosaveFormOptions struct {
	// Delay is the pause before saving; one second when zero.
	Delay time.Duration
	// Saving and Saved are status copy.
	Saving, Saved string
}

// AutosaveForm reports a change a pause after content bumps edits.
func AutosaveForm(edits *ui.Signal[uint64], o AutosaveFormOptions, content func()) ui.Element {
	if edits == nil || content == nil || o.Delay < 0 {
		panic(fmt.Sprintf("form: AutosaveForm needs edits, content and a delay of 0 or more, not %v", o.Delay))
	}
	if o.Delay == 0 {
		o.Delay = time.Second
	}
	c, root := ui.Current(), stack(formBase)
	saving, touched := ui.NewSignal(false), ui.NewSignal(false)
	seen, stop := edits.Peek(), func() {}
	ui.OnCleanup(func() { stop() })
	ui.Watch(edits.Get, func(n, _ uint64) {
		if n == seen {
			return
		}
		seen = n
		touched.Set(true)
		saving.Set(true)
		stop()
		stop = c.After(o.Delay, func() {
			saving.Set(false)
			root.SetChanged()
			kit.Log("AutosaveForm", "saved", "edits", edits.Peek())
		})
	})
	return root.Children(func() {
		content()
		ui.Show(touched, func() {
			feedback.SaveStatus(saving, feedback.SaveStatusOptions{Saving: o.Saving, Saved: o.Saved})
		})
	})
}
