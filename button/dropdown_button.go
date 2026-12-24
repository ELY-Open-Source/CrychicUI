package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropdownButton flips its chevron and opens a menu panel.
func DropdownButton[L ui.StringValue](label L, items []Item, open *ui.Signal[bool], selected *ui.Signal[string]) ui.Element {
	const bad = "button: DropdownButton needs a label, items and state"
	if blank(label) || open == nil {
		panic(bad)
	}
	choices(named("DropdownButton", label), bad, items, selected)
	root := textBase("DropdownButton", label).Style(surface)
	root.OnClick(func() {
		open.Set(!open.Peek())
		sound.Play(openCue(open.Peek()))
		kit.Log("DropdownButton", "toggled", "open", open.Peek())
		root.SetChanged()
	}).Children(func() {
		words(label)
		glyph("chevron-down").Style(snappy, s.When(open, s.Rotate(180)))
	})
	// Its own signal tells a dismissal from the app's Set.
	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on || !open.Peek() {
			return
		}
		open.Set(false)
		sound.Play(sound.Close)
		kit.Log("DropdownButton", "dismissed")
		root.SetChanged()
	})
	ui.Popover(root, shown, func(panel ui.Element) {
		panel.Style(s.Dynamic(func() s.Attr { return s.MinWidth(root.Size().Get().Width) }))
		ui.Column().BaseStyle(s.Gap(4)).Children(func() {
			for i, item := range items {
				kit.OnClick(ui.Button(item.Label).Style(s.Width(s.Fill), s.Justify(s.Start)), sound.Tap, func() {
					selected.Set(item.ID)
					open.Set(false)
					kit.Log("DropdownButton", "selected", "index", i)
					root.SetChanged()
				})
			}
		})
	})
	return root
}
