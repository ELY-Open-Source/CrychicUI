package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var modeLook = s.Of(pill, quiet, hoverable, s.Checked(s.TextColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.12))))

// Repeat is a player's repeat mode.
type Repeat uint8

const (
	RepeatOff Repeat = iota
	RepeatAll
	RepeatOne
	repeatCount
)

// PlayerControlsOptions tune a PlayerControls.
type PlayerControlsOptions struct {
	Previous, Next, Shuffle, Repeat, Play string
	// OnPrevious and OnNext run as the user skips.
	OnPrevious, OnNext func()
}

// PlayerControls has previous, play, next, shuffle and repeat.
func PlayerControls(label string, playing, shuffle *ui.Signal[bool], repeat *ui.Signal[Repeat], o PlayerControlsOptions) ui.Element {
	bad := fmt.Sprintf("media: PlayerControls %q needs a label and play, shuffle and repeat state", label)
	if label == "" || playing == nil || shuffle == nil || repeat == nil {
		panic(bad)
	}
	needs(func() bool { return repeat.Get() < repeatCount }, bad)
	def(&o.Previous, "Previous")
	def(&o.Next, "Next")
	def(&o.Shuffle, "Shuffle")
	def(&o.Repeat, "Repeat")
	def(&o.Play, "Play")
	root := group(ui.Row(), label).Style(s.Gap(kit.Space(2)))
	mode := func(name string, on func() bool, icon func() string, flip func()) {
		b := kit.Press(ui.ButtonBase().BaseStyle(center, s.Size(36, 36)).Label(name).Tooltip(name)).Checked(on).Style(modeLook)
		b.OnClick(func() {
			flip()
			root.SetChanged()
			sound.Play(sound.Toggle)
		}).Children(func() { swapping(icon) })
	}
	skip := func(name, icon, event string, fn func()) {
		kit.OnClick(round(name, kit.Space(9), fixed(icon)), sound.Toggle, func() {
			kit.Log("PlayerControls", event)
			if fn != nil {
				fn()
			}
		})
	}
	return root.Children(func() {
		mode(o.Shuffle, shuffle.Get, fixed("shuffle"), func() {
			shuffle.Set(!shuffle.Peek())
			kit.Log("PlayerControls", "shuffle", "on", shuffle.Peek())
		})
		skip(o.Previous, "skip-back", "previous", o.OnPrevious)
		button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(s.AlignSelf(s.Center)).OnChange(func() { root.SetChanged() })
		skip(o.Next, "skip-forward", "next", o.OnNext)
		mode(o.Repeat, func() bool { return repeat.Get() != RepeatOff }, func() string {
			if repeat.Get() == RepeatOne {
				return "repeat-1"
			}
			return "repeat"
		}, func() {
			repeat.Set((repeat.Peek() + 1) % repeatCount)
			kit.Log("PlayerControls", "repeat", "mode", int(repeat.Peek()))
		})
	})
}
