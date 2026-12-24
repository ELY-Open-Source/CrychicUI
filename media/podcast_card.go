package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PodcastCardOptions tune a PodcastCard.
type PodcastCardOptions struct {
	// Minutes writes the length; "%d min" by default.
	Minutes, Play string
}

// PodcastCard shows an episode with its show, length and play.
func PodcastCard(episode Track, playing *ui.Signal[bool], o PodcastCardOptions) ui.Element {
	tracked("PodcastCard", episode)
	if playing == nil {
		panic(fmt.Sprintf("media: PodcastCard %q needs state", episode.Title))
	}
	def(&o.Minutes, "%d min")
	def(&o.Play, "Play")
	root := kit.Lift(group(kit.Card(), episode.Title).BaseStyle(line, s.Gap(12), s.Padding(12)))
	return kit.Arrive(root, kit.From{Fade: 1, Y: 8}, 0).Children(func() {
		cover(episode.Cover, kit.Space(18))
		ui.Column().BaseStyle(s.Gap(4)).Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			kit.Muted(episode.Artist).Style(single, bold, s.FontSize(kit.Rem(0.75)))
			ui.Text(episode.Title).Style(bold, s.MaxLines(2))
			kit.Muted(fmt.Sprintf(o.Minutes, int(episode.Length.Minutes()+0.5))).Style(s.FontSize(kit.Rem(0.8)))
		})
		button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(s.AlignSelf(s.Center)).OnChange(func() { root.SetChanged() })
	})
}
