package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StrengthOptions tune a Strength.
type StrengthOptions struct {
	// Words name scores 1 to 4; Weak to Strong.
	Words [4]string
}

// Strength is password strength 0 to 4: bars, word.
func Strength(label string, score func() int, o StrengthOptions) ui.Element {
	const text = "feedback: Strength needs a label and a score from 0 to 4"
	if label == "" {
		panic(text)
	}
	needed("Strength", label, "score", score)
	if o.Words == ([4]string{}) {
		o.Words = [4]string{"Weak", "Fair", "Good", "Strong"}
	}
	at := upTo(score, 4, text)
	word := func() string { return append([]string{""}, o.Words[:]...)[at.Get()] }
	tints := [5]s.Color{s.Palette.Border, s.Palette.Danger, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}
	root := ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Role(ui.RoleMeter).Label(label).Value(word).
		Range(0, 4, func() float64 { return float64(at.Get()) })
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(4)).Style(s.Grow(1)).Children(func() {
			for i := range 4 {
				a := ui.Animation{Duration: 160 * time.Millisecond, Delay: time.Duration(i) * 40 * time.Millisecond}
				ui.Box().BaseStyle(s.Height(4)).Style(s.Grow(1), s.Basis(0), s.Radius(kit.Space(0.5)),
					ui.Animate(&ui.Transition{Animation: a, Colors: true}), s.Background(func() s.Color {
						if n := at.Get(); i < n {
							return tints[n]
						}
						return tints[0]
					}))
			}
		})
		ui.Text(word).ContentTransition(ui.ContentTransition{}).BaseStyle(s.Width(56)).
			Style(s.FontSize(kit.Rem(0.85)), s.TextColor(func() s.Color { return tints[at.Get()] }))
	})
}
