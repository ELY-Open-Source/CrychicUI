package desktop

import "github.com/egoist/mygo/ui"

// VolumeHUDOptions mute the sound and name the overlay.
type VolumeHUDOptions struct {
	// Muted follows; nil is not muted.
	Muted func() bool
	Label string
}

// VolumeHUD shows the volume, fading after a change.
func VolumeHUD[V ui.FloatValue](level V, o VolumeHUDOptions) ui.Element {
	def(&o.Label, "Volume")
	set, muted := shared("VolumeHUD", o.Label, level), optional(o.Muted)
	heard := ui.NewMemo(func() float32 {
		if v := set.Get(); !muted() {
			return v
		}
		return 0
	})
	return hud(o.Label, func() string {
		switch v := heard.Get(); {
		case v == 0:
			return "volume-x"
		case v < 0.5:
			return "volume-1"
		}
		return "volume-2"
	}, heard)
}
