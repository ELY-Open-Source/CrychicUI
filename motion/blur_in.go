package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlurIn sharpens content from a blur on first build.
func BlurIn(content func()) ui.Element {
	if content == nil {
		panic("motion: BlurIn needs content")
	}
	k, most := ui.Keyframes(arrive), kit.Space(2)
	return ui.Box().Style(s.Blur(func() float32 { return most() * (1 - k.Get()) })).Children(content)
}
