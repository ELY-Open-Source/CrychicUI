package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UpdatePromptOptions word the prompt; Title formats the app name.
type UpdatePromptOptions struct{ Icon, Title, Version, Install, Later string }

var (
	updateBase  = s.Of(s.Gap(12), s.Padding(20))
	newsBase    = s.Of(s.Gap(6), s.Padding(12))
	newsRow     = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8))
	updateRow   = s.Of(across, s.Justify(s.End), s.Gap(8))
	updateBtn   = s.Of(middle, s.Padding(8, 16))
	installBase = s.Of(updateBtn, s.Gap(6))
)

// UpdatePrompt offers a new version; Install cues Success, Later Tap.
func UpdatePrompt[V ui.ListValue[string]](app, version string, notes V, onInstall, onLater func(), o UpdatePromptOptions) ui.Element {
	def(&o.Icon, "download")
	def(&o.Title, "A new version of %s is ready")
	def(&o.Version, "Version %s")
	def(&o.Install, "Install update")
	def(&o.Later, "Later")
	if blank(app) || blank(version) {
		panic(fmt.Sprintf("desktop: UpdatePrompt %q needs an app and a version", app))
	}
	read := listed("UpdatePrompt", "notes", notes, func([]string) {})
	needs("UpdatePrompt", "onInstall", onInstall)
	needs("UpdatePrompt", "onLater", onLater)
	title := fmt.Sprintf(o.Title, app)
	return card(updateBase).Role(ui.RoleAlertDialog).Label(title).Children(func() {
		ui.Row().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			kit.Arrive(tile(o.Icon, s.Palette.Accent, 11).Style(rounded(2)), kit.From{Y: -4, Scale: 0.8, Fade: 1}, 0)
			ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
				ui.Text(title).Style(rem(0.92), bold, filled)
				ui.Text(fmt.Sprintf(o.Version, version)).Style(mono, rem(0.72), s.TextColor(s.Palette.Accent), fullLine)
			})
		})
		ui.Show(func() bool { return len(read()) > 0 }, func() {
			ui.Column().BaseStyle(newsBase).Style(filled, rounded(1), bar).Children(func() {
				stagger := kit.Stagger()
				lines(read, func(note func() string) {
					stagger(ui.Box().BaseStyle(newsRow).Style(filled)).Children(func() {
						glyph("check", 14).Style(s.TextColor(s.Palette.Success), s.AlignSelf(s.Start))
						ui.Text(note).Style(rem(0.8), rest)
					})
				})
			})
		})
		ui.Box().BaseStyle(updateRow).Style(filled, s.Wrap(true)).Children(func() {
			later := kit.Press(ui.ButtonBase().BaseStyle(updateBtn).Label(o.Later).Style(outlined))
			kit.OnClick(later, sound.Tap, func() {
				kit.Log("UpdatePrompt", "later")
				onLater()
			}).Children(func() { ui.Text(o.Later).BaseStyle(s.MaxWidth(144)).Style(rem(0.8), bold, hugging) })
			install := kit.Press(ui.ButtonBase().BaseStyle(installBase).Label(o.Install).Style(pill, accented))
			kit.OnClick(install, sound.Success, func() {
				kit.Log("UpdatePrompt", "install")
				onInstall()
			}).Children(func() {
				glyph("download", 14)
				ui.Text(o.Install).BaseStyle(s.MaxWidth(176)).Style(rem(0.8), bold, hugging)
			})
		})
	})
}
