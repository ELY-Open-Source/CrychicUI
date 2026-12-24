package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Morph springs between a dot and a card on click.
func Morph(label string, open *ui.Signal[bool], content func()) ui.Element {
	if label == "" || open == nil || content == nil {
		panic("motion: Morph needs a label, an open pointer and content")
	}
	root := ui.ButtonBase().Label(label).Checked(open)
	kit.OnClick(root, sound.Swipe, func() {
		open.Set(!open.Peek())
		root.SetChanged()
		kit.Log("Morph", "toggled", "open", open.Peek())
	})
	k := ui.AnimateTo(func() float32 { return unit(open.Get()) }, ui.Bouncy)
	between := func(dot, card func() float32) func() float32 {
		return func() float32 { return dot() + (card()-dot())*k.Get() }
	}
	root.Style(s.Width(between(kit.Space(12), kit.Space(60))), s.Height(between(kit.Space(12), kit.Space(30))),
		s.Radius(between(kit.Space(6), kit.Radius(1))), s.Overflow(s.Clip),
		s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	return kit.Press(root).Children(func() {
		ui.Show(open, func() { ui.Column().BaseStyle(s.Padding(16)).Style(fade).Children(content) })
	})
}
