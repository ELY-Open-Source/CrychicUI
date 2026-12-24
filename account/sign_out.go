package account

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignOutOptions word the card; Farewell takes the name.
type SignOutOptions struct{ Title, Farewell, SignIn string }

// SignOut shows the signed-out state with sign in; cue Tap.
func SignOut(name string, onSignIn func(), o SignOutOptions) ui.Element {
	if name == "" {
		panic("account: SignOut needs a name")
	}
	needs("SignOut", "onSignIn", onSignIn)
	def(&o.Title, "You're signed out")
	def(&o.Farewell, "See you soon, %s.")
	def(&o.SignIn, "Sign in again")
	return card(noticeBase).Role(ui.RoleGroup).Children(func() {
		kit.Arrive(disc(16, 0.1, s.Palette.Accent), kit.From{X: -16, Fade: 1}, 0).Children(func() {
			kit.Arrive(glyph("log-out", 28), kit.From{X: -12}, 120*time.Millisecond)
		})
		ui.Text(o.Title).Style(size(1.1), bold, center)
		kit.Muted(fmt.Sprintf(o.Farewell, name)).Style(size(0.85), center)
		kit.OnClick(primary(o.SignIn, "log-in"), sound.Tap, func() {
			kit.Log("SignOut", "signIn")
			onSignIn()
		})
	})
}
