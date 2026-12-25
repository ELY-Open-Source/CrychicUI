package color

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var wellBase = s.Of(row, s.Justify(s.Center), s.Size(40, 40), s.Padding(4))

// Well is a swatch button that opens MyGo's picker.
func Well(label string, value *ui.Signal[s.Color]) ui.Element {
	if label == "" || value == nil {
		panic("color: Well needs a label and a color")
	}
	col, open := follow(value), ui.NewSignal(false)
	b := kit.Press(ui.ButtonBase().BaseStyle(wellBase).Label(label).Tooltip(label)).
		Style(openerLook, s.Radius(kit.Radius(1)), s.When(open, ringed))
	b.OnClick(func() {
		open.Set(!open.Peek())
		if open.Peek() {
			sound.Play(sound.Open)
			kit.Log("Well", "open")
		}
	}).Children(func() { swatch(col.Get, s.Size(32, 32)) })
	popover(b, label, open, value)
	return b
}
