package overlay

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmPopoverOptions tune a ConfirmPopover.
type ConfirmPopoverOptions struct {
	Question, Yes, No string
}

// ConfirmPopover asks to confirm; Yes runs onYes, then reports.
func ConfirmPopover(anchor ui.Element, open *ui.Signal[bool], onYes func(), o ConfirmPopoverOptions) ui.Element {
	if open == nil {
		panic("overlay: ConfirmPopover needs open")
	}
	nonNil("ConfirmPopover", "anchor", anchor)
	nonNil("ConfirmPopover", "onYes", onYes)
	def(&o.Question, "Are you sure?")
	def(&o.Yes, "Yes")
	def(&o.No, "No")
	answer := func(said string, fn func()) func() {
		return func() {
			open.Set(false)
			sound.Play(sound.Tap)
			kit.Log("ConfirmPopover", said)
			call(fn)
			anchor.SetChanged()
		}
	}
	moved(open.Get, "ConfirmPopover")
	ui.PopoverBase(anchor, bound(open, func() { anchor.SetChanged() }), func(panel ui.Element) {
		ignoreHeld(panel)
		pop(panel, 0.95, s.Padding(12), s.Gap(8)).Label(o.Question)
		ui.Text(o.Question).Style(bold)
		ui.Box().BaseStyle(atEnd).Children(func() {
			quiet(o.No, answer("no", nil)).AutoFocus()
			primary(o.Yes, danger, answer("yes", onYes))
		})
	}, below(6))
	return anchor
}
