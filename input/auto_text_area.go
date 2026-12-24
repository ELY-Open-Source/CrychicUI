package input

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// AutoTextAreaOptions tune an AutoTextArea.
type AutoTextAreaOptions struct {
	// MinLines and MaxLines bound height; zero is 3-8.
	MinLines, MaxLines int
	Placeholder        string
}

// AutoTextArea grows with its lines and transitions height.
func AutoTextArea(value *ui.Signal[string], o AutoTextAreaOptions) ui.Element {
	if value == nil {
		panic("input: AutoTextArea needs a value")
	}
	if o.MinLines == 0 && o.MaxLines == 0 {
		o.MinLines, o.MaxLines = 3, 8
	}
	if o.MinLines <= 0 || o.MaxLines < o.MinLines {
		panic("input: AutoTextArea needs valid line bounds")
	}
	in := area(value, o.Placeholder).Lines(o.MinLines, o.MaxLines)
	return kit.OnChange(in.Label(o.Placeholder).Style(ui.Animate(&ui.Transition{Animation: ui.Smooth, Size: true})), sound.Tick)
}
