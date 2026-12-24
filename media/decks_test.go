package media

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// moves reports whether the frame changes over d.
func moves(tt *ui.Tester, d time.Duration) bool {
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(d)
	return !bytes.Equal(a, tt.Image().Pix)
}

func TestMetronome(t *testing.T) {
	bpm, playing := ui.NewSignal(120.0), ui.NewSignal(false)
	tt := uitest.Open(t, uitest.Padded(func() { Metronome("Click", bpm, playing, MetronomeOptions{}) }), 500, 300)
	tt.Frame()
	before := uitest.Baseline()
	click(t, tt, "Play")
	tt.Advance(1100 * time.Millisecond)
	uitest.Cues(t, before, sound.Toggle, sound.Tick, sound.Tick)
	if !moves(tt, 120*time.Millisecond) {
		t.Error("arm does not swing")
	}
	playing.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, "stopped metronome")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	before = uitest.Baseline()
	playing.Set(true)
	tt.Frame()
	// The play button's own fade ends first.
	tt.Advance(900 * time.Millisecond)
	if stirs(tt) || moves(tt, 50*time.Millisecond) {
		t.Error("arm swings under reduced motion")
	}
	tt.Advance(150 * time.Millisecond)
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	bad := `media: Metronome "x" needs a label, state and a tempo within 0 < Min < Max`
	rejects(t, bad, func() { Metronome("x", ui.NewSignal(10.0), ui.NewSignal(false), MetronomeOptions{}) })
	rejects(t, bad, func() { Metronome("x", ui.NewSignal(60.0), ui.NewSignal(false), MetronomeOptions{Min: 90, Max: 50}) })
}

func TestEqualizer(t *testing.T) {
	curve := ui.LightTheme().Space(16)
	gain, changed := ui.NewSignal(0.0), 0
	bands := []Band{{"60", "60 Hz", gain}, {"1k", "1 kHz", ui.NewSignal(0.0)}, {"8k", "8 kHz", ui.NewSignal(0.0)}}
	tt := uitest.Open(t, uitest.Padded(func() {
		Equalizer("EQ", bands, EqualizerOptions{}).OnChange(func() { changed++ })
	}), 420, 400)
	tt.Frame()
	uitest.Rests(t, tt, "equalizer")
	r := uitest.Find(t, tt, "EQ")
	x0, mid := r.X+r.W/6, r.Y+curve/2
	if !inkNear(tt, x0, mid, accent()) {
		t.Error("flat curve not on the middle line")
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	for range 6 {
		tt.Key(0, ui.KeyUp)
	}
	tt.Frame()
	if gain.Peek() != 6 || changed != 6 {
		t.Fatalf("gain %v changed %d after six Ups", gain.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	uitest.Settles(t, tt, "curve")
	if lift := float32(6) / 12 * curve * 0.42; !inkNear(tt, x0, mid-lift, accent()) {
		t.Error("curve did not rise at the first band")
	}
	rejects(t, `media: Equalizer "x" needs a label and one gain per band`, func() {
		Equalizer("x", []Band{{"a", "a", ui.NewSignal(0.0)}, {ID: "b", Name: "b"}}, EqualizerOptions{})
	})
	rejects(t, `choice: VerticalSlider "a" needs a label, finite lo < hi, a value within and a finite step`, func() { Equalizer("x", []Band{{"a", "a", ui.NewSignal(20.0)}}, EqualizerOptions{}) })
}

func TestTuner(t *testing.T) {
	f, changed := ui.NewSignal(98.0), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		Tuner("Radio", f, 87.5, 108, TunerOptions{}).OnChange(func() { changed++ })
	}), 500, 300)
	tt.Frame()
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if math.Abs(f.Peek()-98.1) > 1e-9 || changed != 1 {
		t.Fatalf("freq %v changed %d after Right", f.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick)
	if !shows(tt, "98.1 MHz") {
		t.Errorf("texts %q, want the readout", tt.Texts())
	}
	uitest.Settles(t, tt, "band")
	rejects(t, `choice: Knob "x" needs a label, finite lo < hi, a value within and a finite step`, func() { Tuner("x", ui.NewSignal(120.0), 87.5, 108, TunerOptions{}) })
}

// spins checks a deck turns, then rests.
func spins(t *testing.T, name string, deck func(playing *ui.Signal[bool])) {
	t.Helper()
	playing := ui.NewSignal(false)
	tt := uitest.Open(t, uitest.Padded(func() { deck(playing) }), 500, 420)
	tt.Frame()
	uitest.Rests(t, tt, name)
	playing.Set(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !moves(tt, 200*time.Millisecond) {
		t.Errorf("%s does not turn while playing", name)
	}
	playing.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, name)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	playing.Set(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if stirs(tt) {
		t.Errorf("%s turns under reduced motion", name)
	}
}

func TestTurntable(t *testing.T) {
	spins(t, "turntable", func(on *ui.Signal[bool]) { Turntable("Deck", red, on, TurntableOptions{}) })
	rejects(t, `media: Turntable "" needs a label`, func() { Turntable("", nil, false, TurntableOptions{}) })
}

func TestCassette(t *testing.T) {
	spins(t, "cassette", func(on *ui.Signal[bool]) { Cassette("Tape", "Side A", on, CassetteOptions{}) })
	rejects(t, `media: Cassette "x" sizes must be finite and not negative`, func() { Cassette("x", "", false, CassetteOptions{Width: -1}) })
}

func TestVisualizer(t *testing.T) {
	spins(t, "visualizer", func(on *ui.Signal[bool]) { Visualizer("Bars", blue, on, VisualizerOptions{}) })
	rejects(t, `media: Visualizer "x" needs a label and bars not negative`, func() { Visualizer("x", nil, false, VisualizerOptions{Bars: -1}) })
}
