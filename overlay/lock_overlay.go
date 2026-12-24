package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// LockOverlayOptions tune a LockOverlay.
type LockOverlayOptions struct {
	Text, Unlock string
}

// LockOverlay blurs content under a locked panel until unlocked.
func LockOverlay(title string, locked *ui.Signal[bool], o LockOverlayOptions, content func()) ui.Element {
	if title == "" || locked == nil || content == nil {
		panic(fmt.Sprintf("overlay: LockOverlay %q needs locked and content", title))
	}
	def(&o.Unlock, "Unlock")
	moved(locked.Get, "LockOverlay")
	root := ui.Box()
	return root.Children(func() {
		cover(locked.Get, kit.Space(1), content, func() {
			card(title, o.Text, "lock", func() {
				primary(o.Unlock, accent, func() {
					locked.Set(false)
					root.SetChanged()
					sound.Play(sound.Success)
				})
			})
		})
	})
}
