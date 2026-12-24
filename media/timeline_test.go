package media

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCaptions(t *testing.T) {
	lines := []Caption{{"h", 0, time.Second, "Hello"}, {"w", 2 * time.Second, 3 * time.Second, "World"}}
	pos := ui.NewSignal(500 * time.Millisecond)
	tt := uitest.Open(t, uitest.Padded(func() { Captions("Subs", lines, pos.Get, CaptionsOptions{}) }), 400, 200)
	tt.Frame()
	if !shows(tt, "Hello") {
		t.Fatalf("texts %q, want Hello", tt.Texts())
	}
	pos.Set(1500 * time.Millisecond)
	tt.Frame()
	uitest.Rests(t, tt, "gap")
	if shows(tt, "Hello") || shows(tt, "World") {
		t.Errorf("texts %q in the gap", tt.Texts())
	}
	pos.Set(2500 * time.Millisecond)
	tt.Frame()
	uitest.Settles(t, tt, "caption")
	if !shows(tt, "World") {
		t.Errorf("texts %q, want World", tt.Texts())
	}
	for _, bad := range [][]Caption{
		{{"a", 0, 2 * time.Second, "a"}, {"b", time.Second, 3 * time.Second, "b"}},
		{{"a", 0, time.Second, ""}},
		{{"a", time.Second, time.Second, "a"}},
	} {
		rejects(t, `media: Captions "x" lines need text and must run in order without overlap`, func() {
			Captions("x", bad, still(0), CaptionsOptions{})
		})
	}
}

func TestChapters(t *testing.T) {
	chs := []Chapter{{"i", "Intro", 0}, {"v", "Verse", 30 * time.Second}, {"c", "Chorus", time.Minute}}
	pos, changed := ui.NewSignal(45*time.Second), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		Chapters("Parts", chs, pos, ChaptersOptions{}).OnChange(func() { changed++ })
	}), 400, 300)
	tt.Frame()
	before := uitest.Baseline()
	click(t, tt, "Chorus")
	if pos.Peek() != time.Minute || changed != 1 {
		t.Errorf("pos %v changed %d after Chorus", pos.Peek(), changed)
	}
	click(t, tt, "Chorus")
	if changed != 1 {
		t.Error("picking the current start reported a change")
	}
	uitest.Cues(t, before, sound.Select)
	rejects(t, `media: Chapters "x" chapters need titles and rising starts`, func() {
		Chapters("x", []Chapter{{"a", "a", time.Second}, {"b", "b", 0}}, ui.NewSignal(time.Duration(0)), ChaptersOptions{})
	})
}

func TestStories(t *testing.T) {
	idx, changed := ui.NewSignal(0), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		Stories("Story", []int{0, 1, 2}, self, idx, func(i int) { ui.Text(fmt.Sprintf("Slide %d", i+1)) }, StoriesOptions{Every: time.Second}).
			OnChange(func() { changed++ })
	}), 400, 420)
	tt.Frame()
	before := uitest.Baseline()
	tt.Advance(1100 * time.Millisecond)
	if idx.Peek() != 1 {
		t.Fatalf("at %d after one slide's time, want 1", idx.Peek())
	}
	r := uitest.Find(t, tt, "Story")
	tap := func(part float32) {
		tt.ClickAt(ui.Point{X: r.X + r.W*part, Y: r.Y + r.H/2})
		tt.Frame()
	}
	tap(0.8)
	tap(0.8)
	if idx.Peek() != 2 {
		t.Errorf("at %d after two taps on the right, want 2", idx.Peek())
	}
	tap(0.1)
	if idx.Peek() != 1 {
		t.Errorf("at %d after a tap on the left, want 1", idx.Peek())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Advance(3 * time.Second)
	if idx.Peek() != 2 {
		t.Errorf("at %d, want it to stop on the last slide", idx.Peek())
	}
	if changed != 4 {
		t.Errorf("changed %d times, want timer, tap, tap and key", changed)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	tf := uitest.Open(t, uitest.Padded(func() {
		Stories("Photos", []int{0, 1}, self, ui.NewSignal(0), func(int) { ui.Image(red).Fit(ui.Cover).Style(fill) }, StoriesOptions{})
	}), 400, 420)
	tf.Advance(500 * time.Millisecond)
	if f := uitest.Find(t, tf, "Photos"); !at(tf, f.X+f.W/2, f.Y+f.H*0.9, redInk) {
		t.Error("slide does not fill its frame")
	}
	rejects(t, `media: Stories "x" needs a label, slides, a builder and a time not negative`, func() {
		Stories("x", nil, self, ui.NewSignal(0), func(int) {}, StoriesOptions{})
	})
}

func TestFilmstrip(t *testing.T) {
	pos, frames := ui.NewSignal(5*time.Second), shots(red, red, red, red)
	tt := uitest.Open(t, uitest.Padded(func() { Filmstrip("Reel", frames, pos.Get, 10*time.Second, FilmstripOptions{}) }), 500, 200)
	tt.Frame()
	uitest.Rests(t, tt, "film")
	r := uitest.Find(t, tt, "Reel")
	y := r.Y + r.H/2
	if !inkNear(tt, r.X+r.W/2, y, accent()) {
		t.Error("no playhead at the middle")
	}
	pos.Set(8 * time.Second)
	tt.Frame()
	uitest.Rests(t, tt, "playhead")
	if !inkNear(tt, r.X+r.W*0.8, y, accent()) || inkNear(tt, r.X+r.W/2, y, accent()) {
		t.Error("playhead did not move to 80%")
	}
	rejects(t, `media: Filmstrip "x" needs a total above 0 and pos within it`, func() {
		Filmstrip("x", frames, still(11*time.Second), 10*time.Second, FilmstripOptions{})
	})
}

func TestScrubber(t *testing.T) {
	pos, changed, frames := ui.NewSignal(time.Duration(0)), 0, shots(red, green, blue)
	tt := uitest.Open(t, uitest.Padded(func() {
		Scrubber("Scrub", frames, pos, 30*time.Second, ScrubberOptions{}).OnChange(func() { changed++ })
	}), 500, 300)
	tt.Frame()
	r := uitest.Find(t, tt, "Scrub")
	previews := func(c color.RGBA) bool {
		img := tt.Image()
		for y := r.Y - 100; y < r.Y; y += 2 {
			for x := r.X; x < r.X+r.W; x += 2 {
				if p := img.RGBAAt(int(x), int(y)); near(p.R, c.R) && near(p.G, c.G) && near(p.B, c.B) {
					return true
				}
			}
		}
		return false
	}
	tt.MoveTo(ui.Point{X: r.X + r.W*0.85, Y: r.Y + r.H/2})
	tt.Frame()
	uitest.Rests(t, tt, "preview")
	if !previews(blueInk) || previews(greenInk) {
		t.Error("hover at 85% should preview the last frame")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W*0.45, Y: r.Y + r.H/2})
	tt.Frame()
	uitest.Rests(t, tt, "preview")
	if !previews(greenInk) {
		t.Error("hover at 45% should preview the middle frame")
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if pos.Peek() != time.Second || changed != 1 {
		t.Errorf("pos %v changed %d after Right", pos.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick)
	rejects(t, `media: Scrubber "x" needs a total above 0, a pos within it and a step not negative`, func() {
		Scrubber("x", frames, ui.NewSignal(31*time.Second), 30*time.Second, ScrubberOptions{})
	})
}

func TestSpeedMenu(t *testing.T) {
	speed, open, changed := ui.NewSignal(1.0), ui.NewSignal(false), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		SpeedMenu("Speed", []float64{0.5, 1, 1.5, 2}, speed, open, SpeedMenuOptions{}).OnChange(func() { changed++ })
	}), 400, 400)
	tt.Frame()
	before := uitest.Baseline()
	click(t, tt, "Speed: 1×")
	if !open.Peek() {
		t.Fatal("menu did not open")
	}
	tt.Advance(300 * time.Millisecond)
	click(t, tt, "1.5×")
	if speed.Peek() != 1.5 || open.Peek() {
		t.Errorf("speed %v open %v after 1.5×", speed.Peek(), open.Peek())
	}
	click(t, tt, "Speed: 1.5×")
	tt.Advance(300 * time.Millisecond)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if speed.Peek() != 2 {
		t.Errorf("speed %v after Down, Enter from 1.5×; the checked row should take focus", speed.Peek())
	}
	if changed != 4 {
		t.Errorf("changed %d, want 4", changed)
	}
	uitest.Cues(t, before, sound.Open, sound.Select, sound.Open, sound.Select)
	for _, speeds := range [][]float64{{0, 1}, {1, 1}} {
		rejects(t, `media: SpeedMenu "x" speeds must be distinct, finite and above 0`, func() {
			SpeedMenu("x", speeds, ui.NewSignal(1.0), ui.NewSignal(false), SpeedMenuOptions{})
		})
	}
	rejects(t, `media: SpeedMenu "x" speed must be one of its speeds`, func() {
		SpeedMenu("x", []float64{1, 2}, ui.NewSignal(3.0), ui.NewSignal(false), SpeedMenuOptions{})
	})
}

func TestQualityMenu(t *testing.T) {
	picked, open := ui.NewSignal("Auto"), ui.NewSignal(false)
	tt := uitest.Open(t, uitest.Padded(func() {
		QualityMenu("Quality", []string{"Auto", "1080p", "720p"}, picked, open, QualityMenuOptions{})
	}), 400, 400)
	tt.Frame()
	before := uitest.Baseline()
	click(t, tt, "Quality: Auto")
	tt.Advance(300 * time.Millisecond)
	click(t, tt, "720p")
	if picked.Peek() != "720p" || open.Peek() {
		t.Errorf("at %q open %v after 720p", picked.Peek(), open.Peek())
	}
	click(t, tt, "Quality: 720p")
	click(t, tt, "Quality: 720p")
	if open.Peek() {
		t.Error("second trigger click did not close")
	}
	uitest.Cues(t, before, sound.Open, sound.Select, sound.Open, sound.Close)
	rejects(t, `media: QualityMenu "x" names must be distinct and not empty`, func() {
		QualityMenu("x", []string{"a", "a"}, ui.NewSignal("a"), ui.NewSignal(false), QualityMenuOptions{})
	})
}

func TestVideoFrame(t *testing.T) {
	pos, playing := ui.NewSignal(time.Duration(0)), ui.NewSignal(false)
	tt := uitest.Open(t, uitest.Padded(func() { VideoFrame("Clip", red, pos, 10*time.Second, playing, VideoFrameOptions{}) }), 500, 400)
	tt.Frame()
	uitest.Rests(t, tt, "frame")
	r := uitest.Find(t, tt, "Clip")
	cx, cy := r.X+r.W/2, r.Y+r.W*9/32
	if at(tt, cx, cy, redInk) {
		t.Error("no play overlay over the poster")
	}
	before, start := uitest.Baseline(), tt.Now()
	click(t, tt, "Play")
	if !playing.Peek() {
		t.Fatal("overlay did not start play")
	}
	tt.Advance(time.Second)
	if d := pos.Peek() - tt.Now().Sub(start); d < -40*time.Millisecond || d > 40*time.Millisecond {
		t.Errorf("pos %v after %v", pos.Peek(), tt.Now().Sub(start))
	}
	if !at(tt, cx, cy, redInk) {
		t.Error("overlay still shown while playing")
	}
	playing.Set(false)
	tt.Frame()
	held := pos.Peek()
	tt.Advance(time.Second)
	if pos.Peek() != held {
		t.Errorf("pos moved from %v to %v while paused", held, pos.Peek())
	}
	uitest.Cues(t, before, sound.Toggle)
	rejects(t, `media: VideoFrame "x" images must not be nil`, func() {
		VideoFrame("x", nil, ui.NewSignal(time.Duration(0)), time.Second, ui.NewSignal(false), VideoFrameOptions{})
	})
}
