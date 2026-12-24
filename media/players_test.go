package media

import (
	"bytes"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func still(d time.Duration) func() time.Duration { return func() time.Duration { return d } }

func TestSeekBar(t *testing.T) {
	pos := ui.NewSignal(30 * time.Second)
	tt := uitest.Open(t, uitest.Padded(func() {
		SeekBar("Seek", pos, still(time.Minute), 2*time.Minute, SeekBarOptions{})
	}), 420, 200)
	uitest.Rests(t, tt, "seek bar")
	r := uitest.Find(t, tt, "Seek")
	if !shows(tt, "0:30") || !shows(tt, "2:00") {
		t.Errorf("times %q", tt.Texts())
	}
	if !at(tt, r.X+r.W*0.12, r.Y+r.H/2, accent()) || at(tt, r.X+r.W*0.6, r.Y+r.H/2, accent()) {
		t.Error("played part should end near a quarter")
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if pos.Peek() != 35*time.Second || !shows(tt, "0:35") {
		t.Errorf("pos %v after Right, want 35s", pos.Peek())
	}
	p := ui.Point{X: r.X + r.W*0.75, Y: r.Y + r.H/2}
	tt.Press(p, 0)
	tt.Frame()
	tt.Release(p)
	tt.Frame()
	if d := pos.Peek() - 90*time.Second; d < -6*time.Second || d > 6*time.Second {
		t.Errorf("pos %v after a press at three quarters", pos.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	bad := `media: SeekBar "x" needs a total above 0 with pos and buffered within it`
	rejects(t, bad, func() { SeekBar("x", ui.NewSignal(3*time.Minute), still(0), time.Minute, SeekBarOptions{}) })
	rejects(t, bad, func() { SeekBar("x", ui.NewSignal(time.Duration(0)), still(0), 0, SeekBarOptions{}) })
}

func TestAudioPlayer(t *testing.T) {
	clip := Clip{Notes: []float64{440, 0, 523.25}, Beat: 500 * time.Millisecond}
	pos, playing, changed := ui.NewSignal(time.Duration(0)), ui.NewSignal(false), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		AudioPlayer("Tune", clip, pos, playing, AudioPlayerOptions{}).OnChange(func() { changed++ })
	}), 500, 200)
	tt.Frame()
	before, start := uitest.Baseline(), tt.Now()
	click(t, tt, "Play")
	if !playing.Peek() {
		t.Fatal("Play did not start")
	}
	tt.Advance(600 * time.Millisecond)
	if d := pos.Peek() - tt.Now().Sub(start); d < -40*time.Millisecond || d > 40*time.Millisecond {
		t.Errorf("pos %v after %v", pos.Peek(), tt.Now().Sub(start))
	}
	uitest.Cues(t, before, sound.Toggle, sound.Note)
	tt.Advance(500 * time.Millisecond)
	uitest.Cues(t, before, sound.Toggle, sound.Note, sound.Note)
	tt.Advance(time.Second)
	if playing.Peek() || pos.Peek() != 1500*time.Millisecond {
		t.Errorf("playing %v at %v, want stopped at the end", playing.Peek(), pos.Peek())
	}
	uitest.Rests(t, tt, "player")
	if changed != 2 {
		t.Errorf("changed %d times, want play and end", changed)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Note, sound.Note)
	rejects(t, `media: AudioPlayer "x" notes must be 0 or 20–20000 Hz`, func() {
		AudioPlayer("x", Clip{Notes: []float64{5}, Beat: time.Second}, ui.NewSignal(time.Duration(0)), ui.NewSignal(false), AudioPlayerOptions{})
	})
	rejects(t, `media: AudioPlayer "x" needs a label, notes, a beat and state`, func() {
		AudioPlayer("x", Clip{Notes: []float64{440}}, ui.NewSignal(time.Duration(0)), ui.NewSignal(false), AudioPlayerOptions{})
	})
}

func TestAudioPlayerOutsidePause(t *testing.T) {
	clip := Clip{Notes: []float64{440, 0, 523.25, 0, 440, 0}, Beat: 500 * time.Millisecond}
	pos, playing := ui.NewSignal(time.Duration(0)), ui.NewSignal(false)
	tt := uitest.Open(t, uitest.Padded(func() { AudioPlayer("Tune", clip, pos, playing, AudioPlayerOptions{}) }), 500, 200)
	tt.Frame()
	click(t, tt, "Play")
	tt.Advance(400 * time.Millisecond)
	playing.Set(false)
	tt.Frame()
	paused := pos.Peek()
	tt.Advance(2 * time.Second)
	if pos.Peek() != paused {
		t.Fatalf("pos moved from %v to %v while paused", paused, pos.Peek())
	}
	playing.Set(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if d := pos.Peek() - paused - 100*time.Millisecond; d < -40*time.Millisecond || d > 40*time.Millisecond {
		t.Errorf("pos %v after resuming at %v for 100 ms", pos.Peek(), paused)
	}
}

func TestWaveform(t *testing.T) {
	levels := []float64{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}
	played := ui.NewSignal(0.5)
	tt := uitest.Open(t, uitest.Padded(func() { Waveform("Clip", levels, played, WaveformOptions{}) }), 420, 200)
	tt.Frame()
	uitest.Settles(t, tt, "waveform")
	r := uitest.Find(t, tt, "Clip")
	if !at(tt, r.X+r.W*0.25, r.Y+r.H/2, accent()) || at(tt, r.X+r.W*0.85, r.Y+r.H/2, accent()) {
		t.Error("played half should be accent, the rest not")
	}
	played.Set(1)
	tt.Frame()
	uitest.Rests(t, tt, "waveform")
	if !at(tt, r.X+r.W*0.85, r.Y+r.H/2, accent()) {
		t.Error("the tint does not follow played")
	}
	rejects(t, `media: Waveform "x" levels must be from 0 to 1`, func() { Waveform("x", []float64{2}, 0, WaveformOptions{}) })
	rejects(t, `media: Waveform "x" needs a label, levels and played from 0 to 1`, func() { Waveform("x", levels, -0.1, WaveformOptions{}) })
}

func TestSpectrum(t *testing.T) {
	playing := ui.NewSignal(true)
	tt := uitest.Open(t, uitest.Padded(func() { Spectrum("Spec", playing, SpectrumOptions{}) }), 420, 200)
	tt.Advance(200 * time.Millisecond)
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(a, tt.Image().Pix) || !stirs(tt) {
		t.Error("bars do not move while playing")
	}
	playing.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, "stopped spectrum")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	playing.Set(true)
	tt.Frame()
	uitest.Rests(t, tt, "spectrum under reduced motion")
}

func TestPlayerControls(t *testing.T) {
	playing, shuffle, rep := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(RepeatOff)
	changed, prevs, nexts := 0, 0, 0
	tt := uitest.Open(t, func() {
		PlayerControls("Player", playing, shuffle, rep, PlayerControlsOptions{
			OnPrevious: func() { prevs++ }, OnNext: func() { nexts++ },
		}).OnChange(func() { changed++ })
	}, 500, 200)
	tt.Frame()
	before := uitest.Baseline()
	click(t, tt, "Shuffle")
	if !shuffle.Peek() {
		t.Error("Shuffle did not turn on")
	}
	for _, want := range []Repeat{RepeatAll, RepeatOne, RepeatOff} {
		click(t, tt, "Repeat")
		if rep.Peek() != want {
			t.Errorf("repeat %d, want %d", rep.Peek(), want)
		}
	}
	click(t, tt, "Previous")
	click(t, tt, "Next")
	click(t, tt, "Play")
	if !playing.Peek() || prevs != 1 || nexts != 1 || changed != 5 {
		t.Errorf("playing %v, prev %d, next %d, changed %d", playing.Peek(), prevs, nexts, changed)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle, sound.Toggle, sound.Toggle, sound.Toggle, sound.Toggle)
	rejects(t, `media: PlayerControls "x" needs a label and play, shuffle and repeat state`, func() {
		PlayerControls("x", playing, shuffle, ui.NewSignal(Repeat(7)), PlayerControlsOptions{})
	})
}

func TestVolume(t *testing.T) {
	level := ui.NewSignal(60.0)
	tt := uitest.Open(t, uitest.Padded(func() { Volume("Volume", level, VolumeOptions{}) }), 420, 200)
	tt.Frame()
	before := uitest.Baseline()
	click(t, tt, "Mute")
	if level.Peek() != 0 {
		t.Fatalf("level %v after Mute", level.Peek())
	}
	click(t, tt, "Unmute")
	if level.Peek() != 60 {
		t.Fatalf("level %v after Unmute, want 60", level.Peek())
	}
	// The click left focus on the speaker button.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if level.Peek() != 61 {
		t.Errorf("level %v after Right, want 61", level.Peek())
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Tick)
}

func TestPlaylist(t *testing.T) {
	tracks := []Track{{ID: "a", Title: "First", Artist: "A", Length: 200 * time.Second}, {ID: "b", Title: "Second", Artist: "B", Length: 3 * time.Minute}}
	playing := ui.NewSignal("")
	tt := uitest.Open(t, func() { Playlist("Queue", tracks, playing, PlaylistOptions{}) }, 500, 300)
	uitest.Rests(t, tt, "playlist")
	before := uitest.Baseline()
	click(t, tt, "Second")
	click(t, tt, "Second")
	if playing.Peek() != "b" {
		t.Fatalf("playing %q, want b", playing.Peek())
	}
	uitest.Cues(t, before, sound.Select)
	tt.Advance(time.Second)
	if !stirs(tt) || shows(tt, "2") || !shows(tt, "1") {
		t.Errorf("the playing row should show moving bars for its number: %q", tt.Texts())
	}
	rejects(t, "media: Playlist tracks need a title and a length", func() {
		Playlist("x", []Track{{ID: "a", Title: "a"}}, ui.NewSignal(""), PlaylistOptions{})
	})
}

func TestNowPlaying(t *testing.T) {
	track, pos := Track{Title: "Blue Hour", Artist: "Kai", Length: 3 * time.Minute}, ui.NewSignal(time.Minute)
	fixed := func() Track { return track }
	tt := uitest.Open(t, uitest.Padded(func() { NowPlaying(fixed, pos.Get, NowPlayingOptions{}) }), 500, 300)
	tt.Frame()
	uitest.Settles(t, tt, "now playing")
	for _, text := range []string{"Blue Hour", "Kai", "1:00", "3:00"} {
		if !shows(tt, text) {
			t.Errorf("%q missing from %q", text, tt.Texts())
		}
	}
	pos.Set(90 * time.Second)
	tt.Frame()
	if !shows(tt, "1:30") {
		t.Errorf("the time does not follow pos: %q", tt.Texts())
	}
	rejects(t, `media: NowPlaying "Blue Hour" needs a position within the track`, func() {
		NowPlaying(fixed, still(4*time.Minute), NowPlayingOptions{})
	})
}

func TestMiniBar(t *testing.T) {
	track := func() Track { return Track{Title: "Blue Hour", Artist: "Kai", Length: 4 * time.Minute} }
	playing, changed := ui.NewSignal(false), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		MiniBar(track, playing, still(2*time.Minute), MiniBarOptions{}).OnChange(func() { changed++ })
	}), 500, 200)
	uitest.Rests(t, tt, "mini bar")
	r := uitest.Find(t, tt, "Blue Hour")
	y := r.Y + r.H - 2
	if !at(tt, r.X+r.W*0.25, y, accent()) || at(tt, r.X+r.W*0.75, y, accent()) {
		t.Error("progress line should end at half")
	}
	before := uitest.Baseline()
	click(t, tt, "Play")
	if !playing.Peek() || changed != 1 {
		t.Errorf("playing %v, changed %d", playing.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestLyrics(t *testing.T) {
	var lines []Line
	for i := range 12 {
		name := string(rune('A' + i))
		lines = append(lines, Line{name, time.Duration(i) * 2 * time.Second, "Line " + name})
	}
	pos := ui.NewSignal(time.Duration(0))
	tt := uitest.Open(t, uitest.Padded(func() { Lyrics("Song", lines, pos.Get, LyricsOptions{}) }), 420, 300)
	uitest.Rests(t, tt, "lyrics")
	view := uitest.Find(t, tt, "Song")
	if r, ok := tt.Find("Line L"); ok && r.Y+r.H > view.Y && r.Y < view.Y+view.H && r.H > 1 {
		t.Fatalf("last line visible at the start: %v in %v", r, view)
	}
	pos.Set(23 * time.Second)
	tt.Frame()
	uitest.Rests(t, tt, "lyrics")
	if r := uitest.Find(t, tt, "Line L"); r.Y < view.Y || r.Y+r.H > view.Y+view.H+1 {
		t.Errorf("lit line %v not scrolled into %v", r, view)
	}
	rejects(t, `media: Lyrics "x" lines need text and rising times`, func() {
		Lyrics("x", []Line{{"a", time.Second, "a"}, {"b", 0, "b"}}, still(0), LyricsOptions{})
	})
}

func TestPodcastCard(t *testing.T) {
	ep := Track{Title: "Episode 9", Artist: "Night Talk", Length: 41*time.Minute + 40*time.Second}
	playing := ui.NewSignal(false)
	tt := uitest.Open(t, uitest.Padded(func() { PodcastCard(ep, playing, PodcastCardOptions{Minutes: "%d Min."}) }), 500, 300)
	uitest.Rests(t, tt, "podcast card")
	if !shows(tt, "42 Min.") {
		t.Errorf("length missing from %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Play")
	if !playing.Peek() {
		t.Error("Play did not start")
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestRecorder(t *testing.T) {
	state, changed := ui.NewSignal(Idle), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		Recorder("Memo", state, 0.6, RecorderOptions{}).OnChange(func() { changed++ })
	}), 500, 300)
	tt.Frame()
	before := uitest.Baseline()
	want := func(text string) {
		t.Helper()
		if !shows(tt, text) {
			t.Errorf("want %q in %q", text, tt.Texts())
		}
	}
	click(t, tt, "Record")
	tt.Advance(2100 * time.Millisecond)
	want("0:02")
	click(t, tt, "Pause")
	tt.Advance(3 * time.Second)
	want("0:02")
	click(t, tt, "Resume")
	tt.Advance(1000 * time.Millisecond)
	want("0:03")
	click(t, tt, "Stop")
	want("0:00")
	_ = tt.Click("Stop")
	tt.Frame()
	if state.Peek() != Idle || changed != 4 {
		t.Errorf("state %d, changed %d", state.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle, sound.Toggle)
	rejects(t, `media: Recorder "x" needs a label, a known state and a level from 0 to 1`, func() {
		Recorder("x", ui.NewSignal(Idle), 2, RecorderOptions{})
	})
}
