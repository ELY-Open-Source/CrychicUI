package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	playLook = s.Of(s.Background(kit.Shade(0.45)), s.Hover(s.Background(kit.Shade(0.6))))
	bursting = s.Of(ui.Animate(&ui.Transition{Pose: true, Opacity: true, Animation: ui.Animation{Duration: 200 * time.Millisecond}}),
		s.Exit(s.Opacity(0), s.Scale(1.2)))
)

// VideoFrameOptions tune a VideoFrame.
type VideoFrameOptions struct {
	Play, Seek string
}

// VideoFrame is a poster with play and controls.
func VideoFrame(label string, poster *ui.Bitmap, pos *ui.Signal[time.Duration], total time.Duration, playing *ui.Signal[bool], o VideoFrameOptions) ui.Element {
	picture("VideoFrame", label, poster)
	bad := fmt.Sprintf("media: VideoFrame %q needs a total above 0, a pos within it and state", label)
	if pos == nil || playing == nil || total <= 0 {
		panic(bad)
	}
	needs(func() bool { return pos.Get() >= 0 && pos.Get() <= total }, bad)
	def(&o.Play, "Play")
	def(&o.Seek, "Position")
	root := group(ui.Column(), label).BaseStyle(s.Gap(8)).Style(wide)
	advance(root, "VideoFrame", pos, total, playing, nil)
	return root.Children(func() {
		ui.Box().Style(layers, wide, s.AspectRatio(16.0/9), s.Radius(kit.Radius(1)), clip, s.Background(kit.Shade(0.9))).Children(func() {
			shot(poster).Style(cell, smooth, s.When(playing, s.Scale(1.03)))
			ui.Show(func() bool { return !playing.Get() }, func() {
				wrap := ui.Box().BaseStyle(center).Style(cell, fill, bursting)
				kit.Arrive(wrap, kit.From{Fade: 1, Scale: 0.8}, 0).Children(func() {
					round(o.Play, kit.Space(16), fixed("play")).Style(playLook, s.TextColor(ink())).OnClick(func() {
						if playing.Peek() {
							return
						}
						playing.Set(true)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("VideoFrame", "played")
					})
				})
			})
		})
		ui.Row().Style(wide, s.Gap(kit.Space(3))).Children(func() {
			button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(s.AlignSelf(s.Center)).OnChange(func() { root.SetChanged() })
			SeekBar(o.Seek, pos, func() time.Duration { return total }, total, SeekBarOptions{}).Style(s.Grow(1)).
				OnChange(func() { root.SetChanged() })
		})
	})
}
