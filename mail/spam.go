package mail

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpamOptions word the banner and its button.
type SpamOptions struct{ Warning, Detail, NotSpam string }

var spamLook = s.Of(filled, s.Background(s.Palette.Warning.Alpha(0.1)), s.BorderWidth(1), s.BorderColor(s.Palette.Warning.Alpha(0.5)))

// Spam marks a message as not spam; cue Tap.
func Spam(spam *ui.Signal[bool], o SpamOptions) ui.Element {
	if spam == nil {
		panic("mail: Spam needs state")
	}
	def(&o.Warning, "This message looks like spam")
	def(&o.Detail, "Be careful with its links and attachments.")
	def(&o.NotSpam, "Not spam")
	root := bar(s.Gap(10), s.Padding(10, 12)).Style(spamLook, s.Radius(kit.Radius(1))).Role(ui.RoleGroup)
	return slip(root, -2, spam.Get).Children(func() {
		tile("shield-alert", always(s.Palette.Warning))
		ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
			text(o.Warning, 0.85, bold, filled)
			quiet(o.Detail, 0.75, filled)
		})
		b := kit.Press(ui.ButtonBase().BaseStyle(s.Padding(6, 12)).Style(chipLook).Label(o.NotSpam))
		b.Disabled(func() bool { return !spam.Get() }).OnClick(turnOff(root, spam, sound.Tap, "Spam", "notSpam")).Children(func() {
			bar(s.Gap(6)).Children(func() {
				glyph("check", 14).Style(s.TextColor(s.Palette.Success))
				text(o.NotSpam, 0.8, bold, kept)
			})
		})
	})
}
