package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	wideTrack = s.Of(s.Size(60, 26), s.NoShrink(true))
	wideKnob  = s.Size(20, 20)
	trackText = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
)

// LabeledSwitchOptions tune a LabeledSwitch.
type LabeledSwitchOptions struct {
	// On and Off show inside the track; "On", "Off".
	On, Off string
}

// LabeledSwitch is a switch whose inner text cross-fades.
func LabeledSwitch(label string, on *ui.Signal[bool], o LabeledSwitchOptions) ui.Element {
	if label == "" || on == nil {
		panic("choice: LabeledSwitch needs a label and state")
	}
	if o.On == "" {
		o.On = "On"
	}
	if o.Off == "" {
		o.Off = "Off"
	}
	in, side := kit.Space(0.75), kit.Space(2)
	root := ui.SwitchBase(on).Label(label).BaseStyle(line, s.Gap(8)).Children(func() {
		ui.Box().BaseStyle(wideTrack).Style(snappy, s.Radius(999), s.Overflow(s.Clip), trackColor(on.Get)).Children(func() {
			ui.Box().BaseStyle(trackText).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(side), s.Right(side),
				s.Justify(func() s.Alignment {
					if on.Get() {
						return s.Start
					}
					return s.End
				})).Children(func() {
				ui.Text(func() string {
					if on.Get() {
						return o.On
					}
					return o.Off
				}).ContentTransition(ui.ContentTransition{}).Style(s.FontSize(kit.Rem(0.75)), bold, s.TextColor(s.Palette.AccentText))
			})
			ui.Box().BaseStyle(wideKnob).Style(knobLook, s.Top(in), s.Left(in), slid(on.Get, kit.Space(8.5)))
		})
		ui.Text(label)
	})
	return edited(root, sound.Toggle, func() { kit.Log("LabeledSwitch", "toggled", "on", on.Peek()) })
}
