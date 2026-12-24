package media

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NowPlayingOptions tune a NowPlaying.
type NowPlayingOptions struct{}

// NowPlaying shows a track's cover, title, artist and progress.
func NowPlaying(track func() Track, pos func() time.Duration, o NowPlayingOptions) ui.Element {
	now := playhead("NowPlaying", track, pos, "media: NowPlaying %q needs a position within the track", false)
	title := func() string { return now.Get().Title }
	root := group(ui.Box(), "").Label(title).BaseStyle(line, s.Gap(16), s.Padding(16)).Style(wide, s.Radius(kit.Radius(1)), edged)
	return kit.Arrive(root, kit.From{Fade: 1, Y: 8}, 0).Children(func() {
		type art struct {
			title string
			cover *ui.Bitmap
		}
		ui.DynamicOn(func() art { return art{now.Get().Title, now.Get().Cover} }, func(a art) {
			kit.Arrive(cover(a.cover, kit.Space(20)), kit.From{Fade: 1, Scale: 0.9}, 0)
		})
		ui.Column().BaseStyle(s.Gap(4)).Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).ContentTransition(ui.ContentTransition{}).Style(single, bold, s.FontSize(kit.Rem(1.1)))
			kit.Muted(func() string { return now.Get().Artist }).ContentTransition(ui.ContentTransition{}).Style(single)
			feedback.ProgressBar(title, func() float64 { return now.Get().done() }).Style(s.MarginTop(kit.Space(1)))
			between(func() string { return clock(now.Get().at) }, func() string { return clock(now.Get().Length) })
		})
	})
}

// between shows two times at the ends of a row.
func between(from, to func() string) {
	ui.Row().Style(wide, s.Justify(s.SpaceBetween)).Children(func() {
		for _, text := range []func() string{from, to} {
			kit.Numeric(text).Style(quiet, s.FontSize(kit.Rem(0.75)))
		}
	})
}
