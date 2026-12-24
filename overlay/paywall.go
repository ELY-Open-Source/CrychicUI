package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// PaywallOptions tune a Paywall.
type PaywallOptions struct {
	Upgrade string
}

// Paywall blurs content under an upgrade card.
func Paywall[B ui.StringValue](title string, text B, onUpgrade func(), o PaywallOptions, content func()) ui.Element {
	if title == "" || content == nil {
		panic(fmt.Sprintf("overlay: Paywall %q needs content", title))
	}
	nonNil("Paywall", "text", text)
	nonNil("Paywall", "onUpgrade", onUpgrade)
	def(&o.Upgrade, "Upgrade")
	return ui.Box().Children(func() {
		cover(func() bool { return true }, kit.Space(1), content, func() {
			card(title, text, "sparkles", func() {
				primary(o.Upgrade, accent, func() {
					sound.Play(sound.Open)
					kit.Log("Paywall", "upgrade")
					onUpgrade()
				})
			})
		})
	})
}
