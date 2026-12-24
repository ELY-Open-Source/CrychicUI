package input

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// codeInput is the shared boxed one-time-code input.
func codeInput(label string, value *ui.Signal[string], length int, masked, success bool) ui.Element {
	if value == nil || length <= 0 || length > 12 {
		panic("input: code input needs a value and 1-12 boxes")
	}
	count := func() int { return utf8.RuneCountInString(value.Get()) }
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		in := ui.TextInputBase(value).Password(masked)
		in.Label(label).Style(s.Position(s.Absolute), s.Insets(0), s.Opacity(0))
		forwardIf(root, in.Element, shaped(in, value, func(text string) string { return firstDigits(text, length) }))
		full := false
		in.OnChange(func() {
			if success && count() == length && !full {
				sound.Play(sound.Success)
			}
		})
		// It runs after the edit's own handler.
		ui.Watch(count, func(n, _ int) { full = n == length })
		ui.Box().BaseStyle(across, s.Gap(8)).PassThrough(true).Children(func() {
			for i := range length {
				box := ui.Box().BaseStyle(buttonBase, s.Size(40, 40)).Style(frameLook, s.Radius(kit.Radius(1)), easing)
				box.Style(s.BorderColor(func() s.Color {
					if in.Focused() && i == min(count(), length-1) {
						return s.Palette.Accent
					}
					return s.Palette.Border
				})).Children(func() {
					ui.Show(func() bool { return i < count() }, func() {
						digit := ui.Text(func() string {
							runes := []rune(value.Get())
							if i >= len(runes) {
								return "" // the box empties in this same change
							}
							if masked {
								return "•"
							}
							return string(runes[i])
						})
						kit.Arrive(digit.ContentTransition(ui.ContentTransition{}), kit.From{Scale: 0.5, Fade: 1}, 0)
					})
				})
			}
		})
	})
}

// firstDigits keeps the first n digits of any script.
func firstDigits(text string, n int) string {
	clean := []rune(strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, text))
	return string(clean[:min(len(clean), n)])
}

// OTPInputOptions tune an OTPInput.
type OTPInputOptions struct {
	// Label names the hidden input.
	Label string
}

// OTPInput is n digit boxes with paste and completion cues.
func OTPInput(value *ui.Signal[string], length int, o OTPInputOptions) ui.Element {
	def(&o.Label, "One-time code")
	return codeInput(o.Label, value, length, false, true)
}
