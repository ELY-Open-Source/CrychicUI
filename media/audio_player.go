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

// Clip holds one note per beat; zero rests.
type Clip struct {
	Notes []float64
	Beat  time.Duration
}

// AudioPlayerOptions tune an AudioPlayer.
type AudioPlayerOptions struct {
	Play, Seek string
}

// AudioPlayer plays a synthesized clip with play, seek and time.
func AudioPlayer(label string, clip Clip, pos *ui.Signal[time.Duration], playing *ui.Signal[bool], o AudioPlayerOptions) ui.Element {
	if label == "" || len(clip.Notes) == 0 || clip.Beat <= 0 || playing == nil {
		panic(fmt.Sprintf("media: AudioPlayer %q needs a label, notes, a beat and state", label))
	}
	for _, hz := range clip.Notes {
		if hz != 0 && !(hz >= 20 && hz <= 20000) {
			panic(fmt.Sprintf("media: AudioPlayer %q notes must be 0 or 20–20000 Hz", label))
		}
	}
	total := clip.Beat * time.Duration(len(clip.Notes))
	outside := fmt.Sprintf("media: AudioPlayer %q needs a position within the clip", label)
	if pos == nil {
		panic(outside)
	}
	needs(func() bool { return pos.Get() >= 0 && pos.Get() <= total }, outside)
	def(&o.Play, "Play")
	def(&o.Seek, "Position")
	root := group(ui.Box(), label).BaseStyle(line, s.Gap(12), s.Padding(12)).Style(wide, edged, s.Radius(kit.Radius(1)))
	beat := -1
	sing := func(again bool) {
		if again {
			beat = -1
		}
		if i := min(int(pos.Peek()/clip.Beat), len(clip.Notes)-1); i != beat {
			beat = i
			if hz := clip.Notes[i]; hz > 0 {
				sound.PlayNote(hz)
			}
		}
	}
	advance(root, "AudioPlayer", pos, total, playing, sing)
	return kit.Arrive(root, kit.From{Fade: 1}, 0).Children(func() {
		button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).OnChange(func() { root.SetChanged() })
		SeekBar(o.Seek, pos, func() time.Duration { return total }, total, SeekBarOptions{Step: clip.Beat}).Style(s.Grow(1)).OnChange(func() {
			root.SetChanged()
			if playing.Peek() {
				sing(true)
			}
		})
	})
}
