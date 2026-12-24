package media

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Track is one song or episode; Cover may be nil.
type Track struct {
	// ID keys it in a list.
	ID, Title, Artist string
	Length            time.Duration
	Cover             *ui.Bitmap
}

// PlaylistOptions tune a Playlist.
type PlaylistOptions struct{}

// Playlist lists tracks; the playing one shows moving bars.
func Playlist[V ui.ListValue[Track]](label string, tracks V, playing *ui.Signal[string], o PlaylistOptions) ui.Element {
	read, id := kit.List[Track](tracks), func(k Track) string { return k.ID }
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 {
		panic(fmt.Sprintf("media: Playlist %q needs a label and tracks", label))
	}
	all := listed("Playlist", label, read, id, func(now []Track) {
		for _, k := range now {
			tracked("Playlist", k)
		}
	})
	chosen("Playlist", label, all, id, playing, true)
	root := group(ui.Column(), label).BaseStyle(s.Gap(2)).Style(wide).FocusGroup(ui.Vertical)
	return root.Children(func() {
		ui.For(all, id, func(k Track) {
			on := func() bool { return playing.Get() == k.ID }
			index := func() int { return place(all(), id, k.ID) }
			row(k.Title, on, ui.Untrack(index)).OnClick(func() {
				if playing.Peek() == k.ID {
					return
				}
				playing.Set(k.ID)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Playlist", "played", "index", index())
			}).Children(func() {
				ui.Box().BaseStyle(center, s.Width(20)).Children(func() {
					ui.Show(on, dancing, func() { kit.Numeric(func() string { return fmt.Sprint(index() + 1) }).Style(quiet) })
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(k.Title).Style(single, bold, snappy, s.When(on, s.TextColor(s.Palette.Accent)))
					kit.Muted(k.Artist).Style(single, s.FontSize(kit.Rem(0.8)))
				})
				kit.Numeric(clock(k.Length)).Style(quiet)
			})
		})
	})
}

// dancing is three bars moving in turn.
func dancing() {
	ph, tall := ui.Loop(900*time.Millisecond, ui.Linear), kit.Space(4)
	ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Height(16), s.Gap(2)).Children(func() {
		for k := range 3 {
			ui.Box().BaseStyle(s.Width(3)).Style(pill, s.Background(s.Palette.Accent), s.Height(func() float32 {
				return tall() * float32(0.3+0.7*math.Abs(math.Sin(2*math.Pi*(float64(ph.Get())+float64(k)/3))))
			}))
		}
	})
}
