package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CameraOptions word the tile; Format lays out the frame time.
type CameraOptions struct{ Room, Live, Offline, Format string }

var (
	tagBase = s.Of(row, s.Gap(6), s.Padding(2, 8))
	corner  = s.Position(s.Absolute)
)

// Camera shows a live frame; nil frame is offline.
func Camera(name string, frame func() *ui.Bitmap, at func() time.Time, o CameraOptions) ui.Element {
	text := fmt.Sprintf("home: Camera %q needs a name and a frame time", name)
	if strings.TrimSpace(name) == "" || frame != nil && at == nil {
		panic(text)
	}
	def(&o.Live, "LIVE")
	def(&o.Offline, "Offline")
	def(&o.Format, "15:04:05")
	if frame == nil {
		frame = always[*ui.Bitmap](nil)
	}
	now := ui.NewMemo(func() *ui.Bitmap {
		f := frame()
		if f != nil && at().IsZero() {
			panic(text)
		}
		return f
	})
	live := func() bool { return now.Get() != nil }
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().Style(filled, s.AspectRatio(16.0/9), s.Overflow(s.Clip), s.Background(mix(s.Palette.Text, s.Palette.Background, 0.15))).
			Children(func() {
				ui.Show(live, func() {
					cameraFrame(now)
					cameraTags(func() string { return at().Format(o.Format) }, o.Live)
				}, func() {
					ui.Column().BaseStyle(middle, s.Gap(6)).Style(whole, s.TextColor(s.Palette.Background.Alpha(0.7))).Children(func() {
						glyph("video-off", 24)
						word(o.Offline, 0.78).Style(bold)
					})
				})
			})
		ui.Row().BaseStyle(row, s.Gap(10), s.Padding(12)).Style(filled).Children(func() {
			tile(pick(live, "cctv", "video-off"), always(s.Palette.Accent), 9, live)
			heading(name, 0.88, 1, func() { place(o.Room) })
		})
	})
}

// cameraFrame shows the newest frame there was.
func cameraFrame(now *ui.Memo[*ui.Bitmap]) {
	last := now.Peek()
	img := ui.Image(func() ui.ImageSource {
		if f := now.Get(); f != nil {
			last = f
		}
		return last
	}).Fit(ui.Cover)
	kit.Arrive(img.Style(whole), kit.From{Scale: 1.04, Fade: 1}, 0)
}

// cameraTags lie over the frame: live dot and time.
func cameraTags(at func() string, live string) {
	inset := kit.Space(2.5)
	ui.Row().BaseStyle(tagBase).Style(corner, s.Left(inset), s.Top(inset), s.Radius(kit.Radius(1)),
		s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText)).Children(func() {
		beat := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: 1200 * time.Millisecond, Value: 0.35, Ease: ui.EaseInOut}},
			ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
		ui.Box().BaseStyle(s.Size(6, 6)).Style(kept, pill, s.Background(s.Palette.AccentText), ui.LiveOpacity(beat))
		word(live, 0.68).Style(bold)
	})
	ui.Row().BaseStyle(tagBase).Style(corner, s.Right(inset), s.Bottom(inset), s.Radius(kit.Radius(1)),
		s.Background(s.Palette.Text.Alpha(0.55)), s.TextColor(s.Palette.Background)).Children(func() {
		kit.Numeric(at).Style(s.Font("monospace"), s.FontSize(kit.Rem(0.68)), bold, kept)
	})
}
