package media

import (
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VolumeOptions tune a Volume.
type VolumeOptions struct {
	Mute, Unmute string
}

// Volume is a mute speaker and a 0–100 slider.
func Volume(label string, level *ui.Signal[float64], o VolumeOptions) ui.Element {
	def(&o.Mute, "Mute")
	def(&o.Unmute, "Unmute")
	given("Volume", label, "level", level)
	root := ui.Row().Style(wide, s.Gap(kit.Space(2)))
	keep := 50.0
	name := func() string {
		if level.Get() == 0 {
			return o.Unmute
		}
		return o.Mute
	}
	icon := func() string {
		switch v := level.Get(); {
		case v == 0:
			return "volume-x"
		case v < 34:
			return "volume"
		case v < 67:
			return "volume-1"
		}
		return "volume-2"
	}
	return root.Children(func() {
		round(name, kit.Space(9), icon).OnClick(func() {
			if v := level.Peek(); v > 0 {
				keep = v
				level.Set(0)
			} else {
				level.Set(keep)
			}
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Volume", "muted", "on", level.Peek() == 0)
		})
		choice.ValueSlider(label, level, 0, 100, choice.ValueSliderOptions{Step: 1, Format: "%.0f%%"}).Style(s.Grow(1)).
			OnChange(func() { root.SetChanged() })
	})
}
