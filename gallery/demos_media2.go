package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/media"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mediaEntries2 = []Entry{
	{794, "Metronome", "media", "A tempo with a swinging arm; ticks play.", demoMetronome},
	{795, "Equalizer", "media", "Band sliders under a redrawn curve.", demoEqualizer},
	{796, "PhotoGrid", "media", "Photos in mixed sizes; tiles lift.", demoPhotoGrid},
	{797, "AlbumCard", "media", "A cover whose play button rises on hover.", demoAlbumCard},
	{798, "CoverFlow", "media", "Covers turned in 3D around the chosen one.", demoCoverFlow},
	{799, "Stories", "media", "Slides under segment bars; a tap skips.", demoStories},
	{800, "Collage", "media", "One large image beside the rest.", demoCollage},
	{801, "Polaroids", "media", "Tilted prints; the top one lifts.", demoPolaroids},
	{802, "Filmstrip", "media", "Frames on film under a playhead.", demoFilmstrip},
	{803, "Scrubber", "media", "A timeline with a preview frame.", demoScrubber},
	{804, "Captions", "media", "Caption lines timed to a clock.", demoCaptions},
	{805, "Chapters", "media", "Chapters that jump the clock.", demoChapters},
	{806, "SpeedMenu", "media", "Playback speeds in a menu.", demoSpeedMenu},
	{807, "QualityMenu", "media", "Quality choices with a check.", demoQualityMenu},
	{808, "Tuner", "media", "A dial over a sliding band.", demoTuner},
	{809, "VideoFrame", "media", "A 16:9 poster with play and controls.", demoVideoFrame},
	{810, "Turntable", "media", "A record that spins; the arm swings on.", demoTurntable},
	{811, "Cassette", "media", "A tape whose reels turn.", demoCassette},
	{812, "Visualizer", "media", "Bars ringed around a cover.", demoVisualizer},
	{813, "MediaGrid", "media", "Photos and clips with type badges.", demoMediaGrid},
	{814, "ImageStack", "media", "Fanned images; a click brings the next.", demoImageStack},
	{815, "AvatarUpload", "media", "An avatar framed in a circle with zoom.", demoAvatarUpload},
}

func init() { register(mediaEntries2...) }

func demoMetronome(log func(string)) {
	bpm, playing := ui.NewSignal(96.0), ui.NewSignal(false)
	media.Metronome("Metronome", bpm, playing, media.MetronomeOptions{}).
		OnChange(func() { log(fmt.Sprintf("%.0f BPM, playing %v", bpm.Peek(), playing.Peek())) })
}

func demoEqualizer(log func(string)) {
	var bands []media.Band
	gains := []float64{3, 1, 0, -2, 4}
	for i, name := range []string{"60 Hz", "250 Hz", "1 kHz", "4 kHz", "12 kHz"} {
		bands = append(bands, media.Band{ID: name, Name: name, Gain: ui.NewSignal(gains[i])})
	}
	mediaWidth(420, func() {
		media.Equalizer("Equalizer", bands, media.EqualizerOptions{}).OnChange(func() {
			for i, b := range bands {
				gains[i] = b.Gain.Peek()
			}
			log(fmt.Sprintf("gains %v dB", gains))
		})
	})
}

func demoPhotoGrid(log func(string)) {
	mediaWidth(420, func() { media.PhotoGrid("Trip photos", mediaPhotos(7), media.PhotoGridOptions{}) })
}

func demoAlbumCard(log func(string)) {
	ui.Row().Style(s.Gap(16)).Children(func() {
		for _, k := range mediaTracks()[:2] {
			on := ui.NewSignal(false)
			media.AlbumCard(k.Title, k.Artist, k.Cover, on, media.AlbumCardOptions{}).
				OnChange(func() { log(fmt.Sprintf("%s playing %v", k.Title, on.Peek())) })
		}
	})
}

func demoCoverFlow(log func(string)) {
	at, p := ui.NewSignal("2"), mediaPhotos(5)
	mediaWidth(480, func() {
		media.CoverFlow("Albums", p, at, media.CoverFlowOptions{}).
			OnChange(func() { log(fmt.Sprintf("cover %d", mediaPlace(p, at.Peek())+1)) })
	})
}

func demoStories(log func(string)) {
	at, p := ui.NewSignal("0"), mediaPhotos(3)
	mediaWidth(260, func() {
		media.Stories("Stories", p, mediaPhotoID, at, mediaSlide, media.StoriesOptions{}).
			OnChange(func() { log(fmt.Sprintf("story %d", mediaPlace(p, at.Peek())+1)) })
	})
}

func demoCollage(log func(string)) {
	mediaWidth(420, func() { media.Collage("Moodboard", mediaPhotos(3), media.CollageOptions{}) })
}

func demoPolaroids(log func(string)) {
	p := photos()
	media.Polaroids("Prints", []media.Print{
		{ID: "dunes", Image: p[0], Caption: "Dunes"}, {ID: "harbor", Image: p[1], Caption: "Harbor"}, {ID: "ferns", Image: p[2], Caption: "Ferns"},
	}, media.PolaroidsOptions{})
}

func demoFilmstrip(log func(string)) {
	pos := ui.NewSignal(4 * time.Second)
	mediaWidth(420, func() {
		media.Filmstrip("Reel", mediaPhotos(6), pos.Get, 12*time.Second, media.FilmstripOptions{})
		button.Outline("Advance 2 s", func() {
			pos.Set((pos.Peek() + 2*time.Second) % (12 * time.Second))
			log(fmt.Sprintf("at %v", pos.Peek()))
		})
	})
}

func demoScrubber(log func(string)) {
	pos := ui.NewSignal(time.Duration(0))
	mediaWidth(420, func() {
		media.Scrubber("Timeline", mediaPhotos(3), pos, time.Minute, media.ScrubberOptions{}).
			OnChange(func() { log(fmt.Sprintf("at %v", pos.Peek())) })
	})
}

func demoCaptions(log func(string)) {
	pos := ui.NewSignal(time.Second)
	lines := []media.Caption{
		{ID: "tide", From: 0, To: 2 * time.Second, Text: "The tide comes in at dusk."},
		{ID: "boats", From: 2 * time.Second, To: 4 * time.Second, Text: "Boats turn their lamps on."},
		{ID: "quiet", From: 4 * time.Second, To: 6 * time.Second, Text: "Then the harbor goes quiet."},
	}
	mediaWidth(420, func() {
		media.Captions("Captions", lines, pos.Get, media.CaptionsOptions{})
		button.Outline("Next line", func() {
			pos.Set((pos.Peek() + 2*time.Second) % (6 * time.Second))
			log(fmt.Sprintf("at %v", pos.Peek()))
		})
	})
}

func demoChapters(log func(string)) {
	pos := ui.NewSignal(75 * time.Second)
	chs := []media.Chapter{{ID: "open", Title: "Cold open"}, {ID: "harbor", Title: "The harbor", At: time.Minute}, {ID: "night", Title: "Night shift", At: 3 * time.Minute}}
	mediaWidth(360, func() {
		media.Chapters("Chapters", chs, pos, media.ChaptersOptions{}).
			OnChange(func() { log(fmt.Sprintf("jumped to %v", pos.Peek())) })
	})
}

func demoSpeedMenu(log func(string)) {
	speed, open := ui.NewSignal(1.0), ui.NewSignal(false)
	media.SpeedMenu("Speed", []float64{0.5, 0.75, 1, 1.25, 1.5, 2}, speed, open, media.SpeedMenuOptions{}).
		OnChange(func() { log(fmt.Sprintf("speed %g×, open %v", speed.Peek(), open.Peek())) })
}

func demoQualityMenu(log func(string)) {
	at, open := ui.NewSignal("Auto"), ui.NewSignal(false)
	media.QualityMenu("Quality", []string{"Auto", "1080p", "720p", "480p"}, at, open, media.QualityMenuOptions{}).
		OnChange(func() { log(fmt.Sprintf("quality %s, open %v", at.Peek(), open.Peek())) })
}

func demoTuner(log func(string)) {
	freq := ui.NewSignal(98.0)
	mediaWidth(420, func() {
		media.Tuner("Station", freq, 87.5, 108, media.TunerOptions{}).
			OnChange(func() { log(fmt.Sprintf("%.1f MHz", freq.Peek())) })
	})
}

func demoVideoFrame(log func(string)) {
	pos, playing := ui.NewSignal(time.Duration(0)), ui.NewSignal(false)
	mediaWidth(420, func() {
		media.VideoFrame("Harbor at dusk", photos()[1], pos, 90*time.Second, playing, media.VideoFrameOptions{}).
			OnChange(func() { log(fmt.Sprintf("playing %v at %v", playing.Peek(), pos.Peek().Truncate(time.Second))) })
	})
}

// deck shows a deck above a play button.
func deck(log func(string), view func(on *ui.Signal[bool])) {
	on := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		view(on)
		name := func() string {
			if on.Get() {
				return "Stop"
			}
			return "Play"
		}
		button.Outline(name, func() {
			on.Set(!on.Peek())
			log(fmt.Sprintf("playing %v", on.Peek()))
		})
	})
}

func demoTurntable(log func(string)) {
	deck(log, func(on *ui.Signal[bool]) { media.Turntable("Turntable", photos()[2], on, media.TurntableOptions{}) })
}

func demoCassette(log func(string)) {
	deck(log, func(on *ui.Signal[bool]) { media.Cassette("Cassette", "Side A · Summer", on, media.CassetteOptions{}) })
}

func demoVisualizer(log func(string)) {
	deck(log, func(on *ui.Signal[bool]) { media.Visualizer("Visualizer", photos()[0], on, media.VisualizerOptions{}) })
}

func demoMediaGrid(log func(string)) {
	picked, p := ui.NewSignal(""), photos()
	items := []media.MediaItem{
		{ID: "dunes", Name: "Dunes", Image: p[0]}, {ID: "harbor", Name: "Harbor reel", Image: p[1], Length: 42 * time.Second},
		{ID: "ferns", Name: "Ferns", Image: p[2]}, {ID: "drive", Name: "Night drive", Image: p[1], Length: 2*time.Minute + 5*time.Second},
	}
	mediaWidth(420, func() {
		media.MediaGrid("Library", items, picked, media.MediaGridOptions{}).OnChange(func() {
			i := slices.IndexFunc(items, func(it media.MediaItem) bool { return it.ID == picked.Peek() })
			log("picked " + items[i].Name)
		})
	})
}

func demoImageStack(log func(string)) {
	top, p := ui.NewSignal("0"), mediaPhotos(3)
	media.ImageStack("Photo stack", p, top, media.ImageStackOptions{}).
		OnChange(func() { log(fmt.Sprintf("photo %d on top", mediaPlace(p, top.Peek())+1)) })
}

func demoAvatarUpload(log func(string)) {
	f := ui.NewSignal(media.Framing{Zoom: 1.5})
	media.AvatarUpload("Profile photo", photos()[1], f, media.AvatarUploadOptions{OnSave: func() { log("saved") }}).OnChange(func() {
		k := f.Peek()
		log(fmt.Sprintf("zoom %.1f, pan %.2f, %.2f", k.Zoom, k.X, k.Y))
	})
}
