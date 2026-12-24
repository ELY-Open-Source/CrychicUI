package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SaveStatusOptions tune a SaveStatus; empty copy reads English.
type SaveStatusOptions struct {
	Saving, Saved string
}

// SaveStatus cross-fades a saving spinner to a saved check.
func SaveStatus[V ui.BoolValue](saving V, o SaveStatusOptions) ui.Element {
	needed("SaveStatus", "", "saving", saving)
	def(&o.Saving, "Saving…")
	def(&o.Saved, "Saved")
	on := flag(saving)
	text := func() string {
		if on() {
			return o.Saving
		}
		return o.Saved
	}
	root := ui.Box().BaseStyle(across, s.Gap(6)).Style(atStart, s.TextColor(s.Palette.TextMuted)).Role(ui.RoleStatus).Label(text)
	return root.Children(func() {
		ui.Box().BaseStyle(centered).Style(s.Size(16, 16)).Children(func() {
			ui.Show(on, func() {
				Spin(o.Saving, SpinOptions{Size: SpinSmall}).Style(fade)
			}, func() {
				kit.Arrive(glyph("check").Style(s.TextColor(s.Palette.Success), fade), kit.From{Scale: 0.4, Fade: 1}, 0)
			})
		})
		ui.Text(text).ContentTransition(ui.ContentTransition{}).Style(s.FontSize(kit.Rem(0.85)))
	})
}
