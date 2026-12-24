package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniBarOptions tune a MiniBar.
type MiniBarOptions struct {
	Play string
}

// MiniBar is a compact player row with progress.
func MiniBar(track func() Track, playing *ui.Signal[bool], pos func() time.Duration, o MiniBarOptions) ui.Element {
	now := playhead("MiniBar", track, pos, "media: MiniBar %q needs state and a position within the track", playing == nil)
	def(&o.Play, "Play")
	title := func() string { return now.Get().Title }
	root := group(ui.Column(), "").Label(title).Style(wide, s.Radius(kit.Radius(1)), clip, sunk, edged)
	return kit.Arrive(root, kit.From{Fade: 1, Y: 12}, 0).Children(func() {
		ui.Box().BaseStyle(line, s.Gap(12), s.Padding(8)).Style(wide).Children(func() {
			ui.DynamicOn(func() *ui.Bitmap { return now.Get().Cover }, func(art *ui.Bitmap) { cover(art, kit.Space(10)) })
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(title).ContentTransition(ui.ContentTransition{}).Style(single, bold)
				kit.Muted(func() string { return now.Get().Artist }).Style(single, s.FontSize(kit.Rem(0.8)))
			})
			button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(s.AlignSelf(s.Center)).
				OnChange(func() { root.SetChanged() })
		})
		done := ui.AnimateTo(func() float32 { return float32(now.Get().done()) }, ui.Snappy)
		ui.Box().BaseStyle(s.Height(2)).Style(s.Background(s.Palette.Accent), s.Width(percent(done.Get)))
	})
}

// heard is a track and how far it played.
type heard struct {
	Track
	at time.Duration
}

func (h heard) done() float64 { return h.at.Seconds() / h.Length.Seconds() }

// playhead checks a followed track and its position.
func playhead(component string, track func() Track, pos func() time.Duration, bad string, broken bool) *ui.Memo[heard] {
	given(component, "", "track", track)
	first := ui.Untrack(track)
	tracked(component, first)
	if broken || pos == nil {
		panic(fmt.Sprintf(bad, first.Title))
	}
	m := ui.NewMemo(func() heard {
		h := heard{track(), pos()}
		tracked(component, h.Track)
		if h.at < 0 || h.at > h.Length {
			panic(fmt.Sprintf(bad, h.Title))
		}
		return h
	})
	ui.Untrack(m.Get)
	return m
}
