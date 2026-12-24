package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dashedLook = s.Of(s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1), s.BorderStyle(s.Dashed),
	s.BorderColor(s.Palette.Border), s.Hover(s.BorderColor(s.Palette.Accent)), recolor)

// Placeholder is a dashed box whose dash color animates.
func Placeholder(label string, w, h float32) ui.Element {
	if !finite(float64(w)) || !finite(float64(h)) || w <= 0 || h <= 0 {
		panic("display: Placeholder size must be finite and positive")
	}
	return ui.Box().Style(dashedLook, s.Size(w, s.Length(h)), s.Radius(kit.Radius(1))).Children(func() { kit.Muted(label) })
}
