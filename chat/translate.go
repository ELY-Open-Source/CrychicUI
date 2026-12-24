package chat

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TranslateOptions name the toggle.
type TranslateOptions struct {
	Show, Hide string
}

var (
	crossing = s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}}),
		s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
	toggleBase = s.Of(across, kept, s.Gap(4), s.Padding(2, 6))
	toggleLook = s.Of(pill, muted, s.Hover(s.Background(s.Palette.Text.Alpha(0.08))))
)

// Translate toggles original and translation; it cross-fades.
func Translate(original, translated string, showTranslation *ui.Signal[bool], o TranslateOptions) ui.Element {
	if original == "" || translated == "" || showTranslation == nil {
		panic("chat: Translate needs an original, a translation and a toggle")
	}
	def(&o.Show, "Show translation")
	def(&o.Hide, "Show original")
	label := pick(showTranslation.Get, o.Hide, o.Show)
	root := shell(false)
	return kit.Arrive(root, rising, 0).Children(func() {
		ui.Show(showTranslation, func() { ui.Text(translated).Style(crossing) }, func() { ui.Text(original).Style(crossing) })
		ui.Box().BaseStyle(across, s.Justify(s.End)).Style(filled).Children(func() {
			pressable(toggleBase, label, toggleLook).Tooltip(label).OnClick(func() {
				showTranslation.Set(!showTranslation.Peek())
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Translate", "translated", "on", showTranslation.Peek())
			}).Children(func() {
				glyph("languages")
				fading(label).Style(rem(0.75))
			})
		})
	})
}
