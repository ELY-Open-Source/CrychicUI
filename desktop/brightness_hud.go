package desktop

import "github.com/egoist/mygo/ui"

// BrightnessHUDOptions name the overlay.
type BrightnessHUDOptions struct{ Label string }

// BrightnessHUD shows brightness, fading after a change.
func BrightnessHUD[V ui.FloatValue](level V, o BrightnessHUDOptions) ui.Element {
	def(&o.Label, "Brightness")
	at := shared("BrightnessHUD", o.Label, level)
	return hud(o.Label, pick(func() bool { return at.Get() < 0.5 }, "sun", "sun-medium"), at)
}
