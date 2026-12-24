package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniPlayerOptions tune a MiniPlayer.
type MiniPlayerOptions struct {
	Play, Pause string
}

// MiniPlayer is a floating play bar with progress.
func MiniPlayer[T, A ui.StringValue, P ui.FloatValue](title T, artist A, playing *ui.Signal[bool], progress P, o MiniPlayerOptions) ui.Element {
	bad := func() string {
		return fmt.Sprintf("overlay: MiniPlayer %q needs playing and progress in 0..1", current(title))
	}
	if blank(title) || playing == nil || kit.IsNil(progress) {
		panic(bad())
	}
	nonNil("MiniPlayer", "artist", artist)
	def(&o.Play, "Play")
	def(&o.Pause, "Pause")
	read, by := num(progress), str(artist)
	done := func() float32 {
		p := read()
		if !(p >= 0 && p <= 1) {
			panic(bad())
		}
		return float32(p)
	}
	// Only a followed progress has anywhere to move.
	if follow[float64](progress) != nil {
		done = ui.AnimateTo(done, ui.Smooth).Get
	}
	pick := func(off, on string) func() string {
		return func() string {
			if playing.Get() {
				return on
			}
			return off
		}
	}
	root := ui.Column().BaseStyle(s.MaxWidth(440)).Style(filled, popped, s.Radius(kit.Radius(1.5)), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(title)
	return kit.Arrive(root, kit.From{Y: 24, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(line, s.Gap(12), s.Padding(8, 12)).Style(filled).Children(func() {
			badge("music", 40, s.Radius(kit.Radius(1)))
			ui.Column().Style(growing).Children(func() {
				ui.Text(title).Style(bold, single)
				ui.Show(func() bool { return by() != "" }, func() { kit.Muted(artist).Style(single, s.FontSize(kit.Rem(0.8))) })
			})
			square(pick(o.Play, o.Pause), 40).Style(round, inked(accent)).OnClick(func() {
				playing.Set(!playing.Peek())
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("MiniPlayer", "playing", playing.Peek())
			}).Children(func() { swapping(pick("play", "pause")) })
		})
		ui.Box().BaseStyle(s.Height(2)).Style(filled, s.Background(s.Palette.Border)).Children(func() {
			ui.Box().Style(s.Height(s.Fill), s.Background(s.Palette.Accent), s.Width(func() s.Length { return s.Percent(100 * done()) }))
		})
	})
}
