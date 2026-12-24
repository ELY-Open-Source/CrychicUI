package account

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasskeyOptions word the prompt.
type PasskeyOptions struct{ Title, Description, Add, Added string }

// Passkey adds a passkey; cue Success.
func Passkey(added *ui.Signal[bool], o PasskeyOptions) ui.Element {
	if added == nil {
		panic("account: Passkey needs state")
	}
	def(&o.Title, "Add a passkey")
	def(&o.Description, "Sign in with your fingerprint, face or screen lock. No password to remember.")
	def(&o.Add, "Add passkey")
	def(&o.Added, "Added")
	root := card(noticeBase)
	return root.Children(func() {
		ui.DynamicOn(added.Get, func(added bool) {
			ink, mark := s.Palette.Accent, "fingerprint"
			if added {
				ink, mark = s.Palette.Success, "circle-check"
			}
			kit.Arrive(disc(18, 0.08, ink), kit.From{Scale: 0.7, Fade: 1}, 0).Children(func() {
				kit.Arrive(disc(12, 0.16, ink), kit.From{Scale: 0.5}, 120*time.Millisecond).Children(func() { glyph(mark, 28) })
			})
		})
		ui.Text(o.Title).Style(size(1.1), bold, kept)
		kit.Muted(o.Description).BaseStyle(s.MaxWidth(320)).Style(size(0.85), center)
		primary(pick(added.Get, o.Added, o.Add), pick(added.Get, "check", "key-round")).Disabled(added).OnClick(func() {
			added.Set(true)
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("Passkey", "added")
		})
	})
}
