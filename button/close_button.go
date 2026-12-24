package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var crossed = s.Of(snappy, s.GroupHover(s.Rotate(90)))

// CloseButton turns its cross ninety degrees on hover.
func CloseButton[L ui.StringValue](label L, onClick func()) ui.Element {
	if blank(label) {
		panic("button: CloseButton needs a label")
	}
	needs("CloseButton", label, "onClick", onClick)
	b := square(label).Style(start, surface, s.Radius(kit.Radius(1)))
	return kit.OnClick(b, sound.Close, onClick).Group().Children(func() { ui.Text("×").Style(crossed) })
}
