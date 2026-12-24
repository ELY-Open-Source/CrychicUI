package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Track is what plays; nil Art shows a note.
type Track struct {
	Title, Artist string
	Art           *ui.Bitmap
}

// SpeakerOptions word the speaker controls.
type SpeakerOptions struct{ Room, Play, Pause, Volume string }

var artBase = s.Of(middle, s.Size(56, 56))

// Speaker plays a track and sets volume; cue Tick.
func Speaker(name string, tr func() Track, playing *ui.Signal[bool], volume *ui.Signal[float64], o SpeakerOptions) ui.Element {
	text := fmt.Sprintf("home: Speaker %q needs a track title, a playing state and a volume of 0 to 1", name)
	if strings.TrimSpace(name) == "" || tr == nil || playing == nil || volume == nil {
		panic(text)
	}
	def(&o.Play, "Play")
	def(&o.Pause, "Pause")
	def(&o.Volume, "Volume")
	now := valid(tr, func(v Track) bool { return strings.TrimSpace(v.Title) != "" }, text)
	loud := valid(volume.Get, func(v float64) bool { return v >= 0 && v <= 1 }, text)
	root := card(cardBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled, muted).Children(func() {
			glyph("speaker", 14)
			line(name, 0.72).Style(bold, s.Grow(1))
			if o.Room != "" {
				line(o.Room, 0.72)
			}
		})
		ui.Row().BaseStyle(lineBase).Style(filled).Children(func() {
			trackArt(now)
			heading(func() string { return now.Get().Title }, 0.92, 2, func() {
				line(func() string { return now.Get().Artist }, 0.76).Style(muted, filled).
					Hidden(func() bool { return now.Get().Artist == "" })
			})
			equalizer(playing.Get)
			b := round(pick(playing.Get, o.Pause, o.Play), pick(playing.Get, "pause", "play"), s.Palette.Accent, s.Palette.AccentText)
			kit.OnClick(b, sound.Tap, func() {
				playing.Set(!playing.Peek())
				root.SetChanged()
				kit.Log("Speaker", "playing", "on", playing.Peek())
			})
		})
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			ui.Icon(func() *ui.SVG {
				switch v := loud.Get(); {
				case v == 0:
					return icon.Must("volume-x")
				case v < 0.5:
					return icon.Must("volume-1")
				}
				return icon.Must("volume-2")
			}).Style(s.Size(16, 16), kept, muted)
			stepped(volume, o.Volume, func() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Speaker", "volume", "percent", percent(volume.Peek()))
			}).Style(rest)
		})
	})
}

// trackArt is the cover, or a note without one.
func trackArt(now *ui.Memo[Track]) {
	ui.Box().BaseStyle(artBase).Style(kept, s.Radius(kit.Radius(1)), s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(0.12)),
		s.TextColor(s.Palette.Accent)).Children(func() {
		ui.DynamicOn(func() *ui.Bitmap { return now.Get().Art }, func(art *ui.Bitmap) {
			if art == nil {
				glyph("music", 22)
				return
			}
			ui.Image(art).Fit(ui.Cover).Style(whole)
		})
	})
}

// equalizer beats while on.
func equalizer(playing func() bool) {
	beat := spin(pick(playing, 900*time.Millisecond, 0))
	on := ui.AnimateTo(func() float32 { return unit(playing()) }, ui.Smooth)
	eq := ui.Box().BaseStyle(s.Size(20, 20)).Style(kept)
	eq.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w := r.W / 5
		for i := range 3 {
			h := 0.25 + 0.75*on.Peek()*float32(math.Abs(math.Sin(math.Pi*(float64(beat.Peek())+float64(i)/3))))
			p.Fill(ui.Rect{X: r.X + float32(i)*2*w, Y: r.Y + r.H*(1-h), W: w, H: r.H * h}, s.Palette.Accent, w/2)
		}
	}))
	repaint(eq, beat.Get)
	repaint(eq, on.Get)
}
