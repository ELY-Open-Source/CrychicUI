package input

import (
	"unicode"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasswordFieldOptions tune a PasswordField.
type PasswordFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// PasswordField masks input, reveals it and shows strength.
func PasswordField(label string, value *ui.Signal[string], o PasswordFieldOptions) ui.Element {
	if value == nil {
		panic("input: PasswordField needs a value")
	}
	visible := ui.NewSignal(false)
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		frame().Children(func() {
			in := bare(value, o.Placeholder, fieldPad).Password(func() bool { return !visible.Get() })
			in.LabelledBy(name)
			forward(root, in.Element)
			iconButton("Reveal "+label, func() *ui.SVG {
				if visible.Get() {
					return icon.Must("eye-off")
				}
				return icon.Must("eye")
			}, 8, sound.Toggle, func() {
				visible.Set(!visible.Peek())
				root.SetChanged()
				kit.Log("PasswordField", "toggled", "visible", visible.Peek())
			})
		})
		score := ui.NewMemo(func() int { return passwordStrength(value.Get()) })
		ui.Box().BaseStyle(across, s.Gap(4)).Style(filled).Children(func() {
			for i := range 4 {
				ui.Box().BaseStyle(s.Height(4)).Style(s.Grow(1), s.Basis(0), s.Radius(999), easing, s.Background(func() s.Color {
					if i < score.Get() {
						return s.Palette.Success
					}
					return s.Palette.Border
				}))
			}
		})
	})
}

// passwordStrength scores length and character classes.
func passwordStrength(s string) int {
	score := 0
	if len([]rune(s)) >= 8 {
		score++
	}
	var lower, upper, digit, symbol bool
	for _, r := range s {
		lower = lower || unicode.IsLower(r)
		upper = upper || unicode.IsUpper(r)
		digit = digit || unicode.IsDigit(r)
		symbol = symbol || !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}
	for _, on := range []bool{lower, upper, digit, symbol} {
		if on {
			score++
		}
	}
	return min(score, 4)
}
