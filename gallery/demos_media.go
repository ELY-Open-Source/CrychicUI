package gallery

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/media"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mediaEntries = []Entry{
	{771, "ImageView", "media", "An image that fades in over a placeholder.", demoImageView},
	{772, "Gallery", "media", "A grid of images opening a lightbox.", demoMediaGallery},
	{773, "Carousel", "media", "Slides with arrows, dots and drags.", demoCarousel},
	{774, "Slideshow", "media", "Slides on a timer with a progress bar.", demoSlideshow},
	{775, "ThumbStrip", "media", "Thumbnails choosing the main image.", demoThumbStrip},
	{776, "ZoomImage", "media", "An image zoomed by wheel and dragged.", demoZoomImage},
	{777, "Compare", "media", "Before and after at a dragged divider.", demoCompare},
	{778, "Cropper", "media", "A crop box dragged and resized.", demoCropper},
	{779, "ImageFilters", "media", "Filter presets on a thumbnail strip.", demoImageFilters},
	{780, "AudioPlayer", "media", "Play and seek a synthesized tune.", demoAudioPlayer},
	{781, "Waveform", "media", "A clip's bars; the played part tinted.", demoWaveform},
	{782, "Spectrum", "media", "Bars moving like a spectrum.", demoSpectrum},
	{783, "PlayerControls", "media", "Previous, play, next, shuffle, repeat.", demoPlayerControls},
	{784, "SeekBar", "media", "A track with buffered and played parts.", demoSeekBar},
	{785, "Volume", "media", "A speaker that mutes and a slider.", demoVolume},
	{786, "Playlist", "media", "Tracks; the playing one moves.", demoPlaylist},
	{787, "NowPlaying", "media", "Cover, title, artist and progress.", demoNowPlaying},
	{788, "MiniBar", "media", "A compact player row.", demoMiniBar},
	{789, "Lyrics", "media", "Lines lit in time; scroll follows.", demoLyrics},
	{790, "PodcastCard", "media", "An episode with length and play.", demoPodcastCard},
	{791, "Recorder", "media", "Record, pause and stop with a timer.", demoRecorder},
	{792, "Piano", "media", "Keys that play notes.", demoPiano},
	{793, "DrumPad", "media", "Pads that play drums and flash.", demoDrumPad},
}

func init() { register(mediaEntries...) }

// mediaPhotos gives n gallery photos, each its place as ID.
func mediaPhotos(n int) []media.Photo {
	p, out := photos(), make([]media.Photo, n)
	for i := range out {
		out[i] = media.Photo{ID: strconv.Itoa(i), Image: p[i%len(p)]}
	}
	return out
}

func mediaPhotoID(p media.Photo) string { return p.ID }

// mediaPlace is where photo id stands, or -1.
func mediaPlace(all []media.Photo, id string) int {
	return slices.IndexFunc(all, func(p media.Photo) bool { return p.ID == id })
}

// mediaSlide fills a slide with a photo.
func mediaSlide(p media.Photo) {
	ui.Image(p.Image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
}

// mediaWidth lays content out in a column w wide.
func mediaWidth(w float32, content func()) {
	ui.Column().Style(s.Width(w), s.Gap(12)).Children(content)
}

// mediaTracks are sample songs with gallery photos.
func mediaTracks() []media.Track {
	p := photos()
	return []media.Track{
		{ID: "blue", Title: "Blue Hour", Artist: "Kai Mori", Length: 3*time.Minute + 24*time.Second, Cover: p[1]},
		{ID: "dune", Title: "Dune Road", Artist: "Ana Reyes", Length: 4*time.Minute + 2*time.Second, Cover: p[0]},
		{ID: "green", Title: "Green Room", Artist: "The Ferns", Length: 2*time.Minute + 51*time.Second, Cover: p[2]},
	}
}

func demoImageView(log func(string)) {
	c, img, stop := ui.Current(), ui.NewSignal[*ui.Bitmap](nil), func() {}
	ui.OnCleanup(func() { stop() })
	load := func() { stop = c.After(1200*time.Millisecond, func() { img.Set(photos()[1]) }) }
	load()
	mediaWidth(320, func() {
		media.ImageView("Harbor at dusk", img.Get, media.ImageViewOptions{})
		button.Outline("Reload", func() {
			stop()
			img.Set(nil)
			load()
			log("reloading")
		})
	})
}

func demoMediaGallery(log func(string)) {
	open, p := ui.NewSignal(""), mediaPhotos(6)
	mediaWidth(420, func() {
		media.Gallery("Trip photos", p, open, media.GalleryOptions{}).OnChange(func() {
			log(fmt.Sprintf("open: %d", mediaPlace(p, open.Peek())))
		})
	})
}

func demoCarousel(log func(string)) {
	at, p := ui.NewSignal("0"), mediaPhotos(3)
	mediaWidth(420, func() {
		media.Carousel("Featured", p, mediaPhotoID, at, mediaSlide, media.CarouselOptions{Height: 220}).OnChange(func() {
			log(fmt.Sprintf("slide %d", mediaPlace(p, at.Peek())+1))
		})
	})
}

func demoSlideshow(log func(string)) {
	at, p := ui.NewSignal("0"), mediaPhotos(3)
	mediaWidth(420, func() {
		media.Slideshow("Highlights", p, mediaPhotoID, at, mediaSlide, media.SlideshowOptions{Height: 220}).OnChange(func() {
			log(fmt.Sprintf("slide %d", mediaPlace(p, at.Peek())+1))
		})
	})
}

func demoThumbStrip(log func(string)) {
	at, p := ui.NewSignal("0"), mediaPhotos(3)
	mediaWidth(420, func() {
		media.ThumbStrip("Listing photos", p, at, media.ThumbStripOptions{}).OnChange(func() {
			log(fmt.Sprintf("photo %d", mediaPlace(p, at.Peek())+1))
		})
	})
}

func demoZoomImage(log func(string)) {
	z := ui.NewSignal(1.0)
	mediaWidth(420, func() {
		media.ZoomImage("Site map", photos()[2], z, media.ZoomImageOptions{Height: 240}).
			OnChange(func() { log(fmt.Sprintf("zoom %.2f", z.Peek())) })
	})
}

func demoCompare(log func(string)) {
	split, p := ui.NewSignal(0.5), photos()
	mediaWidth(420, func() {
		media.Compare("Color grade", p[0], p[1], split, media.CompareOptions{}).
			OnChange(func() { log(fmt.Sprintf("split %.2f", split.Peek())) })
	})
}

func demoCropper(log func(string)) {
	crop := ui.NewSignal(media.Crop{X: 0.2, Y: 0.2, W: 0.5, H: 0.5})
	mediaWidth(360, func() {
		media.Cropper("Cover photo", photos()[0], crop, media.CropperOptions{}).OnChange(func() {
			k := crop.Peek()
			log(fmt.Sprintf("crop %.2f, %.2f, %.2f × %.2f", k.X, k.Y, k.W, k.H))
		})
	})
}

func demoImageFilters(log func(string)) {
	f := ui.NewSignal(media.Original)
	mediaWidth(440, func() {
		media.ImageFilters("Photo looks", photos()[1], f, media.ImageFiltersOptions{Height: 200}).
			OnChange(func() { log(fmt.Sprintf("filter %d", f.Peek())) })
	})
}

func demoAudioPlayer(log func(string)) {
	pos, playing := ui.NewSignal(time.Duration(0)), ui.NewSignal(false)
	tune := media.Clip{Notes: []float64{261.63, 261.63, 392, 392, 440, 440, 392, 0}, Beat: 400 * time.Millisecond}
	mediaWidth(420, func() {
		media.AudioPlayer("Lullaby", tune, pos, playing, media.AudioPlayerOptions{}).OnChange(func() {
			log(fmt.Sprintf("playing %v at %s", playing.Peek(), pos.Peek().Round(100*time.Millisecond)))
		})
	})
}

func demoWaveform(log func(string)) {
	played, levels := ui.NewSignal(0.3), make([]float64, 48)
	for i := range levels {
		levels[i] = 0.2 + 0.8*math.Abs(math.Sin(float64(i)*0.45)*math.Cos(float64(i)*0.13))
	}
	mediaWidth(420, func() {
		media.Waveform("Voice memo", levels, played, media.WaveformOptions{})
		button.Outline("Play 10% more", func() {
			// 1.0001 lets the bar fill up.
			played.Set(min(1, math.Mod(played.Peek()+0.1, 1.0001)))
			log(fmt.Sprintf("played %.0f%%", played.Peek()*100))
		})
	})
}

func demoSpectrum(log func(string)) {
	playing := ui.NewSignal(false)
	mediaWidth(420, func() {
		media.Spectrum("Live audio", playing, media.SpectrumOptions{})
		button.PlayButton(playing, button.PlayButtonOptions{}).
			OnChange(func() { log(fmt.Sprintf("playing %v", playing.Peek())) })
	})
}

func demoPlayerControls(log func(string)) {
	playing, shuffle, rep := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(media.RepeatOff)
	media.PlayerControls("Player", playing, shuffle, rep, media.PlayerControlsOptions{
		OnPrevious: func() { log("previous") }, OnNext: func() { log("next") },
	}).OnChange(func() {
		log(fmt.Sprintf("playing %v, shuffle %v, repeat %d", playing.Peek(), shuffle.Peek(), rep.Peek()))
	})
}

func demoSeekBar(log func(string)) {
	pos := ui.NewSignal(42 * time.Second)
	mediaWidth(420, func() {
		media.SeekBar("Episode position", pos, func() time.Duration { return 90 * time.Second }, 3*time.Minute, media.SeekBarOptions{}).
			OnChange(func() { log(fmt.Sprintf("seek %s", pos.Peek())) })
	})
}

func demoVolume(log func(string)) {
	level := ui.NewSignal(60.0)
	mediaWidth(320, func() {
		media.Volume("Volume", level, media.VolumeOptions{}).
			OnChange(func() { log(fmt.Sprintf("volume %.0f", level.Peek())) })
	})
}

func demoPlaylist(log func(string)) {
	playing, tracks := ui.NewSignal(""), mediaTracks()
	mediaWidth(420, func() {
		media.Playlist("Up next", tracks, playing, media.PlaylistOptions{}).OnChange(func() {
			i := slices.IndexFunc(tracks, func(k media.Track) bool { return k.ID == playing.Peek() })
			log(fmt.Sprintf("playing track %d", i+1))
		})
	})
}

func demoNowPlaying(log func(string)) {
	pos, track := ui.NewSignal(72*time.Second), mediaTracks()[0]
	mediaWidth(420, func() {
		media.NowPlaying(func() media.Track { return track }, pos.Get, media.NowPlayingOptions{})
		button.Outline("Skip 30 s", func() {
			pos.Set(min(track.Length, pos.Peek()+30*time.Second))
			log(fmt.Sprintf("at %s", pos.Peek()))
		})
	})
}

func demoMiniBar(log func(string)) {
	playing, track := ui.NewSignal(false), mediaTracks()[1]
	mediaWidth(420, func() {
		media.MiniBar(func() media.Track { return track }, playing, func() time.Duration { return 95 * time.Second }, media.MiniBarOptions{}).
			OnChange(func() { log(fmt.Sprintf("playing %v", playing.Peek())) })
	})
}

func demoLyrics(log func(string)) {
	pos := ui.NewSignal(time.Duration(0))
	words := []string{"The harbor lights are low", "The tide is coming in", "I count the boats by name",
		"And wait for you again", "The gulls have gone to sleep", "The rope is cold and wet",
		"I hum the song you knew", "The one I can't forget"}
	var lines []media.Line
	for i, w := range words {
		lines = append(lines, media.Line{ID: strconv.Itoa(i), At: time.Duration(i) * 4 * time.Second, Text: w})
	}
	mediaWidth(420, func() {
		media.Lyrics("Harbor song", lines, pos.Get, media.LyricsOptions{Height: 180})
		button.Outline("Next line", func() {
			pos.Set((pos.Peek() + 4*time.Second) % (time.Duration(len(lines)) * 4 * time.Second))
			log(fmt.Sprintf("at %s", pos.Peek()))
		})
	})
}

func demoPodcastCard(log func(string)) {
	playing := ui.NewSignal(false)
	ep := media.Track{Title: "How lighthouses kept time", Artist: "Night Talk", Length: 41*time.Minute + 40*time.Second, Cover: photos()[1]}
	mediaWidth(420, func() {
		media.PodcastCard(ep, playing, media.PodcastCardOptions{}).
			OnChange(func() { log(fmt.Sprintf("playing %v", playing.Peek())) })
	})
}

func demoRecorder(log func(string)) {
	state := ui.NewSignal(media.Idle)
	mediaWidth(420, func() {
		media.Recorder("Voice note", state, 0.55, media.RecorderOptions{}).
			OnChange(func() { log(fmt.Sprintf("state %d", state.Peek())) })
	})
}

func demoPiano(log func(string)) {
	note := ui.NewSignal(-1)
	mediaWidth(440, func() {
		media.Piano("Piano", note, media.PianoOptions{}).
			OnChange(func() { log(fmt.Sprintf("note %d", note.Peek())) })
	})
}

func demoDrumPad(log func(string)) {
	hit := ui.NewSignal("")
	var pads []media.Pad
	for _, piece := range []sound.Piece{sound.Kick, sound.Snare, sound.Hat, sound.Clap, sound.Tom} {
		pads = append(pads, media.Pad{ID: piece.String(), Piece: piece})
	}
	mediaWidth(420, func() {
		media.DrumPad("Drums", pads, hit, media.DrumPadOptions{}).OnChange(func() { log("hit " + hit.Peek()) })
	})
}
