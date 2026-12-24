package media

import (
	"image/color"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func press(name string) func(*testing.T, *ui.Tester) {
	return func(t *testing.T, tt *ui.Tester) { click(t, tt, name) }
}

func keyed(key ui.Key) func(*testing.T, *ui.Tester) {
	return func(_ *testing.T, tt *ui.Tester) {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, key)
		tt.Frame()
	}
}

// TestOnChangeIsTheUsers sets each value outside, then edits it once.
func TestOnChangeIsTheUsers(t *testing.T) {
	flag, text := func() *ui.Signal[bool] { return ui.NewSignal(false) }, func(v string) *ui.Signal[string] { return ui.NewSignal(v) }
	num, dur := func(v float64) *ui.Signal[float64] { return ui.NewSignal(v) }, func() *ui.Signal[time.Duration] { return ui.NewSignal(time.Duration(0)) }
	pics, three := shots(red, green, blue), []int{0, 1, 2}
	song := Track{ID: "a", Title: "Song", Length: time.Minute}
	type part struct {
		name string
		view func() ui.Element
		set  func()
		act  func(*testing.T, *ui.Tester)
	}
	var parts []part
	add := func(name string, view func() ui.Element, set func(), act func(*testing.T, *ui.Tester)) {
		parts = append(parts, part{name, view, set, act})
	}
	seek, scrub, tune, film, chap := dur(), dur(), dur(), dur(), dur()
	add("SeekBar", func() ui.Element { return SeekBar("X", seek, still(0), time.Minute, SeekBarOptions{}) }, func() { seek.Set(9 * time.Second) }, keyed(ui.KeyRight))
	add("Scrubber", func() ui.Element { return Scrubber("X", pics, scrub, time.Minute, ScrubberOptions{}) }, func() { scrub.Set(9 * time.Second) }, keyed(ui.KeyRight))
	add("AudioPlayer", func() ui.Element {
		return AudioPlayer("X", Clip{[]float64{440}, time.Minute}, tune, flag(), AudioPlayerOptions{})
	}, func() { tune.Set(9 * time.Second) }, press("Play"))
	add("VideoFrame", func() ui.Element { return VideoFrame("X", red, film, time.Minute, flag(), VideoFrameOptions{}) }, func() { film.Set(9 * time.Second) }, press("Play"))
	add("Chapters", func() ui.Element {
		return Chapters("X", []Chapter{{"a", "One", 0}, {"b", "Two", time.Minute}}, chap, ChaptersOptions{})
	}, func() { chap.Set(9 * time.Second) }, press("Two"))
	split, zoom, freq, bpm, gain, vol := num(0.5), num(1), num(98), num(100), num(0), num(50)
	add("Compare", func() ui.Element { return Compare("X", red, blue, split, CompareOptions{}) }, func() { split.Set(0.2) }, keyed(ui.KeyRight))
	add("ZoomImage", func() ui.Element { return ZoomImage("X", red, zoom, ZoomImageOptions{}) }, func() { zoom.Set(2) }, press("Zoom in"))
	add("Tuner", func() ui.Element { return Tuner("X", freq, 87.5, 108, TunerOptions{}) }, func() { freq.Set(90) }, keyed(ui.KeyRight))
	add("Metronome", func() ui.Element { return Metronome("X", bpm, flag(), MetronomeOptions{}) }, func() { bpm.Set(90) }, press("Play"))
	add("Equalizer", func() ui.Element { return Equalizer("X", []Band{{"a", "A", gain}}, EqualizerOptions{}) }, func() { gain.Set(4) }, keyed(ui.KeyUp))
	add("Volume", func() ui.Element { return Volume("X", vol, VolumeOptions{}) }, func() { vol.Set(20) }, press("Mute"))
	crop, frame := ui.NewSignal(Crop{0.2, 0.2, 0.4, 0.4}), ui.NewSignal(Framing{Zoom: 2})
	add("Cropper", func() ui.Element { return Cropper("X", red, crop, CropperOptions{}) }, func() { crop.Set(Crop{0, 0, 0.5, 0.5}) }, keyed(ui.KeyRight))
	add("AvatarUpload", func() ui.Element { return AvatarUpload("X", red, frame, AvatarUploadOptions{}) }, func() { frame.Set(Framing{Zoom: 1.5}) }, keyed(ui.KeyRight))
	turn, show, story := ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	add("Carousel", func() ui.Element { return Carousel("X", three, self, turn, body, CarouselOptions{}) }, func() { turn.Set(1) }, press("Next"))
	add("Slideshow", func() ui.Element { return Slideshow("X", three, self, show, body, SlideshowOptions{}) }, func() { show.Set(1) },
		func(_ *testing.T, tt *ui.Tester) { tt.Advance(4100 * time.Millisecond) })
	add("Stories", func() ui.Element { return Stories("X", three, self, story, body, StoriesOptions{}) }, func() { story.Set(1) }, keyed(ui.KeyRight))
	strip, wall, flow, stack, grid, queue := text("1"), text(""), text("1"), text("1"), text(""), text("")
	add("ThumbStrip", func() ui.Element { return ThumbStrip("X", pics, strip, ThumbStripOptions{}) }, func() { strip.Set("2") }, press("Photo 3"))
	add("Gallery", func() ui.Element { return Gallery("X", pics, wall, GalleryOptions{}) }, func() { wall.Set("2") },
		func(_ *testing.T, tt *ui.Tester) { tt.Key(0, ui.KeyEscape); tt.Frame() })
	add("CoverFlow", func() ui.Element { return CoverFlow("X", pics, flow, CoverFlowOptions{}) }, func() { flow.Set("2") }, keyed(ui.KeyRight))
	add("ImageStack", func() ui.Element { return ImageStack("X", pics, stack, ImageStackOptions{}) }, func() { stack.Set("2") }, press("X"))
	add("MediaGrid", func() ui.Element {
		return MediaGrid("X", []MediaItem{{"a", "A", red, 0}, {"b", "B", blue, 0}}, grid, MediaGridOptions{})
	}, func() { grid.Set("a") }, press("B, Photo"))
	add("Playlist", func() ui.Element {
		return Playlist("X", []Track{song, {ID: "b", Title: "Tune", Length: time.Minute}}, queue, PlaylistOptions{})
	}, func() { queue.Set("a") }, press("Tune"))
	looks, take, note, hit := ui.NewSignal(Original), ui.NewSignal(Idle), ui.NewSignal(-1), text("")
	add("ImageFilters", func() ui.Element { return ImageFilters("X", red, looks, ImageFiltersOptions{}) }, func() { looks.Set(Warm) }, press("Mono"))
	add("Recorder", func() ui.Element { return Recorder("X", take, 0, RecorderOptions{}) }, func() { take.Set(Recording) }, press("Pause"))
	add("Piano", func() ui.Element { return Piano("X", note, PianoOptions{}) }, func() { note.Set(64) }, keyed(ui.KeyEnter))
	add("DrumPad", func() ui.Element {
		return DrumPad("X", []Pad{{"a", "A", sound.Kick}, {"b", "B", sound.Hat}}, hit, DrumPadOptions{})
	}, func() { hit.Set("b") }, keyed(ui.KeySpace))
	controls, bar, album, cast := flag(), flag(), flag(), flag()
	add("PlayerControls", func() ui.Element {
		return PlayerControls("X", controls, flag(), ui.NewSignal(RepeatOff), PlayerControlsOptions{})
	}, func() { controls.Set(true) }, press("Shuffle"))
	add("MiniBar", func() ui.Element {
		return MiniBar(func() Track { return song }, bar, still(0), MiniBarOptions{Play: "Go"})
	}, func() { bar.Set(true) }, press("Go"))
	add("AlbumCard", func() ui.Element { return AlbumCard("X", "Y", red, album, AlbumCardOptions{Play: "Go"}) }, func() { album.Set(true) }, press("Go"))
	add("PodcastCard", func() ui.Element { return PodcastCard(song, cast, PodcastCardOptions{Play: "Go"}) }, func() { cast.Set(true) }, press("Go"))
	speed, quality, open := num(1), text("a"), flag()
	add("SpeedMenu", func() ui.Element { return SpeedMenu("X", []float64{1, 2}, speed, flag(), SpeedMenuOptions{}) }, func() { speed.Set(2) }, press("X: 2×"))
	add("QualityMenu", func() ui.Element {
		return QualityMenu("X", []string{"a", "b"}, quality, open, QualityMenuOptions{})
	}, func() { quality.Set("b"); open.Set(true) }, press("a"))
	for _, p := range parts {
		t.Run(p.name, func(t *testing.T) {
			changed := 0
			tt := uitest.Open(t, uitest.Padded(func() { p.view().OnChange(func() { changed++ }) }), 520, 640)
			tt.Advance(time.Second)
			before := uitest.Baseline()
			p.set()
			tt.Advance(time.Second)
			if changed != 0 {
				t.Fatalf("an outside Set told OnChange %d times", changed)
			}
			uitest.Cues(t, before)
			p.act(t, tt)
			if changed != 1 {
				t.Errorf("one edit told OnChange %d times", changed)
			}
		})
	}
}

// TestProgressRestarts checks each slide's bar starts empty.
func TestProgressRestarts(t *testing.T) {
	blank := func(int) {}
	for name, view := range map[string]func(){
		"Slideshow": func() {
			Slideshow("Bar", []int{0, 1, 2}, self, ui.NewSignal(0), blank, SlideshowOptions{Every: time.Second})
		},
		"Stories": func() {
			Stories("Bar", []int{0, 1, 2}, self, ui.NewSignal(0), blank, StoriesOptions{Every: time.Second})
		},
	} {
		tt := uitest.Open(t, uitest.Padded(view), 420, 420)
		tt.Advance(1200 * time.Millisecond)
		r := uitest.Find(t, tt, "Bar")
		var early, late color.RGBA
		// Stories' second segment is its middle third.
		x, y := r.X+r.W*0.6, r.Y+r.H-2
		if name == "Stories" {
			x, y = r.X+r.W/2, r.Y+9
		}
		early = tt.Image().RGBAAt(int(x), int(y))
		tt.Advance(650 * time.Millisecond)
		late = tt.Image().RGBAAt(int(x), int(y))
		if early == late {
			t.Errorf("%s: the second slide's bar does not run: %v", name, early)
		}
	}
}

func TestSizesFollowSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, uitest.Padded(func() {
		c = ui.Current()
		Recorder("Memo", ui.NewSignal(Idle), 0, RecorderOptions{})
		Piano("Keys", ui.NewSignal(-1), PianoOptions{})
		Waveform("Clip", []float64{1}, 0, WaveformOptions{})
		Cassette("Tape", "", false, CassetteOptions{})
		Visualizer("Fixed", nil, false, VisualizerOptions{Size: 100})
	}), 700, 1400)
	uitest.Rests(t, tt, "views")
	wide := *ui.LightTheme()
	was := map[string]float32{"Record": 44, "Keys": 144, "Clip": 64, "Tape": 256 * 0.62, "Fixed": 100}
	for _, spacing := range []float32{4, 6} {
		wide.Spacing = spacing
		th := wide
		c.SetTheme(&th)
		tt.Frame()
		uitest.Rests(t, tt, "views")
		for name, h := range was {
			want := h * spacing / 4
			if name == "Fixed" {
				want = h
			}
			if got := uitest.Find(t, tt, name).H; abs(got-want) > 0.5 {
				t.Errorf("%s is %v high at Spacing %v, want %v", name, got, spacing, want)
			}
		}
	}
}
