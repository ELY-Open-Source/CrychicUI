package social

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LiveData is one live stream card.
type LiveData struct {
	ID, Title, Streamer string
	Viewers             int
	Cover               ui.ImageSource
}

// LiveOptions word the badge; Viewers formats the grouped count.
type LiveOptions struct{ Live, Viewers string }

var badgeBase = s.Of(across, s.Padding(2, 8))

// Live shows a live stream card with viewers.
func Live(live func() LiveData, o LiveOptions) ui.Element {
	now := datum(live, func(d LiveData) {
		if d.ID == "" || d.Title == "" || d.Streamer == "" || d.Viewers < 0 || d.Cover == nil {
			panic(fmt.Sprintf("social: Live %q needs id, streamer, viewers and cover", d.Title))
		}
	})
	def(&o.Live, "LIVE")
	def(&o.Viewers, "%s watching")
	number := numbers()
	streamer := func() string { return now.Get().Streamer }
	return kit.Lift(card()).Children(func() {
		ui.Box().Style(filled, s.AspectRatio(16.0/9), clipped, s.Background(s.Palette.SurfaceHover)).Children(func() {
			cover(func() ui.ImageSource { return now.Get().Cover })
			badge := s.Of(s.Position(s.Absolute), s.Top(kit.Space(2.5)), s.Radius(kit.Radius(1)))
			ui.Box().BaseStyle(badgeBase, s.Gap(6)).Style(badge, s.Left(kit.Space(2.5)), s.Background(s.Palette.Danger),
				s.TextColor(s.Palette.AccentText)).Children(func() {
				beat := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: 1200 * time.Millisecond, Value: 0.35, Ease: ui.EaseInOut}},
					ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
				ui.Box().BaseStyle(s.Size(6)).Style(kept, round, s.Background(s.Palette.AccentText), ui.LiveOpacity(beat))
				ui.Text(o.Live).Style(size(0.7), bold, kept)
			})
			ui.Box().BaseStyle(badgeBase, s.Gap(4)).Style(badge, s.Right(kit.Space(2.5)), s.Background(s.Palette.Text.Alpha(0.55)),
				s.TextColor(s.Palette.Background)).Children(func() {
				glyph("eye", 12)
				kit.Numeric(func() string { return fmt.Sprintf(o.Viewers, number(now.Get().Viewers)) }).Style(size(0.7), bold, kept)
			})
		})
		ui.Box().BaseStyle(across, s.Gap(10), s.Padding(12)).Style(filled).Children(func() {
			ui.Box().BaseStyle(s.Padding(2)).Style(kept, round, s.BorderWidth(kit.Space(0.5)), s.BorderColor(s.Palette.Danger)).
				Children(func() { avatar(func() User { return User{ID: streamer(), Name: streamer()} }, 9) })
			ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
				ui.Text(func() string { return now.Get().Title }).Style(size(0.9), bold, fullLine)
				kit.Muted(streamer).Style(size(0.75), fullLine)
			})
		})
	})
}
