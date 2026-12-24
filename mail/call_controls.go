package mail

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CallState is the state of call controls.
type CallState struct {
	Muted, Video, Sharing, Ended bool
}

// CallControlsOptions are the call control labels.
type CallControlsOptions struct{ Mute, Video, Share, End string }

// CallControls toggles call controls; cue Toggle.
func CallControls(state *ui.Signal[CallState], o CallControlsOptions) ui.Element {
	if state == nil {
		panic("mail: CallControls needs state")
	}
	def(&o.Mute, "Mute")
	def(&o.Video, "Video")
	def(&o.Share, "Share")
	def(&o.End, "End")
	root := card(s.Direction(s.Horizontal), s.Gap(20), s.Justify(s.Center), s.Padding(12, 16))
	ended := func() bool { return state.Get().Ended }
	return root.Children(func() {
		controls := []struct {
			label, on, off string
			value          func(*CallState) *bool
			ink            s.Color
			alarm          bool // the value that tints it
		}{
			{o.Mute, "mic-off", "mic", func(v *CallState) *bool { return &v.Muted }, s.Palette.Danger, true},
			{o.Video, "video", "video-off", func(v *CallState) *bool { return &v.Video }, s.Palette.Danger, false},
			{o.Share, "monitor-up", "monitor-up", func(v *CallState) *bool { return &v.Sharing }, s.Palette.Accent, true},
		}
		for i, control := range controls {
			on := func() bool {
				v := state.Get()
				return *control.value(&v)
			}
			look := func() (s.Color, s.Color) {
				if on() == control.alarm {
					return control.ink.Alpha(0.14), control.ink
				}
				return s.Palette.SurfaceHover, s.Palette.Text
			}
			roundAction(control.label, pick(on, control.on, control.off), look, func() {
				v := state.Peek()
				if v.Ended {
					return
				}
				value := control.value(&v)
				*value = !*value
				state.Set(v)
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("CallControls", "toggled", "control", i, "on", *value)
			}).Checked(on).Disabled(ended)
		}
		roundAction(o.End, always("phone-off"), paint(s.Palette.Danger, s.Palette.AccentText), func() {
			v := state.Peek()
			if v.Ended {
				return
			}
			v.Ended = true
			state.Set(v)
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("CallControls", "ended")
		}).Disabled(ended)
	})
}
