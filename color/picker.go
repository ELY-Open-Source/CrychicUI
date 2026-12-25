package color

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	pickerBase = s.Of(row, s.Justify(s.Center), s.Gap(8), s.Padding(6, 10))
	// openerLook lights the edge of a hovered button.
	openerLook = s.Of(s.NoShrink(true), s.Background(s.Palette.Background), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Hover(ringed))
)

// Picker is a color field opening MyGo's picker.
func Picker(label string, value *ui.Signal[s.Color]) ui.Element {
	if label == "" || value == nil {
		panic("color: Picker needs a label and a color")
	}
	col, open := follow(value), ui.NewSignal(false)
	b := kit.Press(ui.ButtonBase().BaseStyle(pickerBase).Label(label)).
		Style(start, openerLook, s.Radius(kit.Radius(1)), s.When(open, ringed))
	b.OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
		swatch(col.Get, s.Size(20, 20))
		ui.Text(func() string { return hexOf(col.Get()) }).ContentTransition(ui.ContentTransition{})
		ui.Icon(icon.Must("chevron-down")).Style(s.Size(16, 16), s.When(open, s.Rotate(180)), snappy)
	})
	popover(b, label, open, value)
	from := value.Peek()
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			from = value.Peek()
		} else if value.Peek() != from {
			sound.Play(sound.Select)
			kit.Log("Picker", "picked")
		}
	})
	return b
}
