package input

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextFieldOptions tune a TextField.
type TextFieldOptions struct {
	// Placeholder and Help are caller copy.
	Placeholder, Help string
	// Error is followed; empty text is no error.
	Error func() string
}

var shakeFrames = []ui.Keyframe{
	{Value: 0}, {At: 50 * time.Millisecond, Value: -4}, {At: 100 * time.Millisecond, Value: 4},
	{At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
}

// TextField is a labeled input with a shaking error.
func TextField(label string, value *ui.Signal[string], o TextFieldOptions) ui.Element {
	if value == nil {
		panic("input: TextField needs a value")
	}
	if o.Error == nil {
		o.Error = func() string { return "" }
	}
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		in := boxed(value, o.Placeholder)
		in.LabelledBy(name).Style(easing, s.BorderColor(func() s.Color {
			if o.Error() != "" {
				return s.Palette.Danger
			}
			if in.Focused() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}))
		forward(root, in.Element)
		// Each new error is a new line, which shakes.
		ui.DynamicOn(o.Error, func(text string) {
			small := s.FontSize(kit.Rem(0.85))
			if text != "" {
				ui.Text(text).Style(s.TextColor(s.Palette.Danger), small, ui.LivePose(ui.AnimatedPose{X: ui.Keyframes(shakeFrames)}))
			} else if o.Help != "" {
				kit.Muted(o.Help).Style(small)
			}
		})
	})
}
