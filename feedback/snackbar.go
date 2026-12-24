package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	snackBase = s.Of(across, s.Gap(16), s.Padding(8, 8, 8, 16))
	snackLook = s.Of(s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: kit.Shade(0.2)}), leaving(gone, s.Y(24), s.Opacity(0)))
)

// Snackbar is a dark action bar that slides up.
func Snackbar(message, action string, onAction func(), open *ui.Signal[bool]) ui.Element {
	if message == "" || open == nil {
		panic("feedback: Snackbar needs a message and open state")
	}
	if action != "" {
		needed("Snackbar", message, "onAction", onAction)
	}
	root := ui.Column().Style(filled, s.Align(s.Center))
	return root.Children(func() {
		ui.Show(open, func() {
			sound.Play(sound.Notify)
			kit.Log("Snackbar", "shown")
			bar := ui.Box().BaseStyle(snackBase).Style(snackLook, s.Radius(kit.Radius(1))).Role(ui.RoleStatus).Label(message)
			kit.Arrive(bar, kit.From{Y: 24, Fade: 1}, 0).Children(func() {
				ui.Text(message)
				if action == "" {
					return
				}
				b := ui.ButtonBase().BaseStyle(across, s.Justify(s.Center), s.Padding(4, 8)).
					Style(s.NoShrink(true), s.Radius(kit.Radius(1)), s.TextColor(mix(s.Palette.Accent, s.Palette.InverseText, 0.35)),
						s.Hover(s.Background(s.Palette.InverseText.Alpha(0.12)))).Label(action)
				kit.OnClick(kit.Press(b), sound.Tap, func() {
					open.Set(false)
					kit.Log("Snackbar", "action")
					root.SetChanged()
					onAction()
				}).Children(func() { ui.Text(action).Style(bold) })
			})
		})
	})
}
