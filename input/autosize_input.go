package input

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutosizeInputOptions tune an AutosizeInput.
type AutosizeInputOptions struct {
	// Placeholder is caller copy; MinWidth and MaxWidth bound the field.
	Placeholder        string
	MinWidth, MaxWidth float32
}

// AutosizeInput follows its text width with a transition.
func AutosizeInput(value *ui.Signal[string], o AutosizeInputOptions) ui.Element {
	if value == nil {
		panic("input: AutosizeInput needs a value")
	}
	low, high := orRem(o.MinWidth, 8), orRem(o.MaxWidth, 40)
	root := ui.Box().Style(s.AlignSelf(s.Start), ui.Animate(&ui.Transition{Animation: ui.Snappy, Width: true}),
		s.MaxWidth(high), s.MinWidth(func() float32 {
			if !positive(low()) || !positive(high()) || high() < low() {
				panic("input: AutosizeInput needs valid width bounds")
			}
			return low()
		}))
	return root.Children(func() {
		// An unseen copy of the text gives the width.
		ui.Text(func() string {
			if value.Get() == "" {
				return o.Placeholder
			}
			return value.Get()
		}).AccessHidden(true).BaseStyle(s.Padding(0, 12)).Style(s.Invisible(true), s.NoWrap(true), s.Height(0))
		in := boxed(value, o.Placeholder)
		in.Label(o.Placeholder)
		forward(root, in.Element)
	})
}

// orRem is size, or n rem for zero.
func orRem(size, n float32) func() float32 {
	if size != 0 {
		return func() float32 { return size }
	}
	return kit.Rem(n)
}

// positive reports whether a size is finite and above zero.
func positive(size float32) bool { return finite(float64(size)) && size > 0 }
