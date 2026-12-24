package input

import (
	"strconv"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CountedFieldOptions tune a CountedField.
type CountedFieldOptions struct {
	// Placeholder is caller copy; Max is the character limit.
	Placeholder string
	Max         int
}

// CountedField counts characters and warns near the limit.
func CountedField(label string, value *ui.Signal[string], o CountedFieldOptions) ui.Element {
	if o.Max == 0 {
		o.Max = 280
	}
	if value == nil || o.Max < 0 {
		panic("input: CountedField needs a value and positive limit")
	}
	count := func() int { return utf8.RuneCountInString(value.Get()) }
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		in := themed(value, o.Placeholder)
		in.LabelledBy(name)
		forward(root, in.Element)
		kit.Muted(func() string { return strconv.Itoa(count()) + "/" + strconv.Itoa(o.Max) }).
			Style(s.AlignSelf(s.End), s.FontSize(kit.Rem(0.85)), easing, s.TextColor(func() s.Color {
				if count() >= int(float64(o.Max)*0.9) {
					return s.Palette.Warning
				}
				return s.Palette.TextMuted
			}))
	})
}
