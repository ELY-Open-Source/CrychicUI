package overlay

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoachmarkOptions tune a Coachmark.
type CoachmarkOptions struct {
	// GotIt names the dismiss button.
	GotIt string
}

// beat is one pulse of the dot at the anchor.
const beat = 1400 * time.Millisecond

// Coachmark is one tip at a pulsing anchor.
func Coachmark[B ui.StringValue](anchor ui.Element, title string, text B, open *ui.Signal[bool], o CoachmarkOptions) ui.Element {
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: Coachmark %q needs open", title))
	}
	nonNil("Coachmark", "anchor", anchor)
	nonNil("Coachmark", "text", text)
	def(&o.GotIt, "Got it")
	shut := closer(open, func() { anchor.SetChanged() })
	moved(open.Get, "Coachmark")
	ui.Watch(open.Get, func(on, was bool) {
		if was && !on {
			sound.Play(sound.Close)
		}
	})
	c := ui.Current()
	pressing := func() bool { return c.KeyDown(ui.KeyEnter) || c.KeyDown(ui.KeySpace) }
	// Space clicks as it lifts, its key no longer held.
	lifted, cancel := false, func() {}
	ui.Watch(pressing, func(on, was bool) {
		if was && !on {
			cancel()
			lifted, cancel = true, c.After(0, func() { lifted = false })
		}
	})
	ui.OnCleanup(func() { cancel() })
	ui.Show(open, func() {
		// Only a key that opened the tip brings the focus.
		keyed := (lifted || ui.Untrack(pressing)) && !c.FocusTakesText()
		corner := s.End
		if ui.Untrack(c.Direction) == ui.RightToLeft {
			corner = s.Start
		}
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideTop, Align: corner, EdgeMargin: -1}, func(spot ui.Element) {
			spot.IgnoreInput(true)
			pulse()
		})
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 12}, func(card ui.Element) {
			card.Role(ui.RoleDialog).Label(title).BaseStyle(s.Width(272), s.Padding(16), s.Gap(8)).
				Style(s.Radius(kit.Radius(1)), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).
				OverlayShortcut(0, ui.KeyEscape, shut)
			ignoreHeld(card)
			kit.Arrive(card, kit.From{Y: -8, Fade: 1}, 0)
			ui.Text(title).Style(bold)
			ui.Text(text).Style(s.FontSize(kit.Rem(0.9)))
			ui.Box().BaseStyle(atEnd).Style(filled).Children(func() {
				ink := s.Palette.AccentText
				b := kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(6, 12)).Label(o.GotIt)).
					Style(s.Radius(kit.Radius(1)), s.Background(ink.Alpha(0.16)), s.Hover(s.Background(ink.Alpha(0.26)))).
					OnClick(shut)
				b.Children(func() { ui.Text(o.GotIt).Style(bold) })
				if keyed {
					b.AutoFocus()
				}
			})
		})
	})
	return anchor
}

// pulse is a dot growing as its edge fades.
func pulse() {
	k := ui.Keyframes([]ui.Keyframe{{}, {At: beat, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
	grow := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: beat, Value: 2, Ease: ui.EaseOut}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
	half := kit.Space(1.5)
	out := func() float32 { return -half() }
	ui.Box().Children(func() {
		ui.Box().BaseStyle(s.Size(12, 12)).Style(s.Position(s.Absolute), s.Left(out), s.Top(out), round, s.Background(s.Palette.Accent),
			s.BorderWidth(kit.Space(0.5)), s.BorderColor(func() s.Color { return s.Palette.Accent.Alpha(0.5 * (1 - k.Get())) }),
			ui.LivePose(ui.AnimatedPose{Scale: grow}))
	})
}
