package typography

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Footnote is a superscript number with a popover note.
func Footnote[V ui.StringValue](number int, note V, open *ui.Signal[bool]) ui.Element {
	if number <= 0 || open == nil {
		panic("typography: Footnote needs a number and open state")
	}
	need("Footnote", strconv.Itoa(number), "note", note)
	root := ui.Row().Style(hugged)
	// shown tells the user's dismissal from the app's.
	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on || !open.Peek() {
			return
		}
		open.Set(false)
		root.SetChanged()
		kit.Log("Footnote", "closed")
		// The caller refuses by setting open again.
		shown.Set(open.Peek())
	})
	return root.Children(func() {
		anchor := kit.Press(ui.ButtonBase().Label("Footnote " + strconv.Itoa(number)).Style(accent))
		kit.OnClick(anchor, sound.Open, func() {
			open.Set(!open.Peek())
			root.SetChanged()
			kit.Log("Footnote", "toggled", "open", open.Peek())
		}).Children(func() {
			ui.Text(strconv.Itoa(number)).Style(s.FontSize(kit.Rem(0.75)), s.Y(-4))
		})
		ui.Popover(anchor, shown, func(ui.Element) {
			ui.Text(note).Style(s.MaxWidth(kit.Rem(24)))
		})
	})
}
