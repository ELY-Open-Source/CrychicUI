package media

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestPiano(t *testing.T) {
	note, changed := ui.NewSignal(-1), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		Piano("Keys", note, PianoOptions{Keys: 7}).OnChange(func() { changed++ })
	}), 500, 300)
	uitest.Rests(t, tt, "piano")
	before := uitest.Baseline()
	k := uitest.Find(t, tt, "C4")
	p := ui.Point{X: k.X + k.W/2, Y: k.Y + k.H*0.85}
	tt.Press(p, 0)
	tt.Frame()
	if note.Peek() != 60 {
		t.Fatalf("note %d on pressing C4, want 60", note.Peek())
	}
	uitest.Cues(t, before, sound.Note)
	tt.Advance(40 * time.Millisecond)
	if !stirs(tt) {
		t.Error("the key does not press down")
	}
	tt.Release(p)
	tt.Frame()
	uitest.Cues(t, before, sound.Note)
	b := uitest.Find(t, tt, "C#4")
	p = ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.Press(p, 0)
	tt.Frame()
	tt.Release(p)
	tt.Frame()
	if note.Peek() != 61 {
		t.Errorf("note %d on pressing C#4, want 61", note.Peek())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	uitest.Cues(t, before, sound.Note, sound.Note, sound.Note)
	if changed != 3 {
		t.Errorf("changed %d times, want 3", changed)
	}
	bad := `media: Piano "x" needs a label, a white lowest key from 16 and two keys`
	rejects(t, bad, func() { Piano("x", ui.NewSignal(-1), PianoOptions{From: 61}) })
	rejects(t, bad, func() { Piano("x", ui.NewSignal(-1), PianoOptions{Keys: 1}) })
	rejects(t, `media: Piano "x" note must be -1 or on the keys`, func() { Piano("x", ui.NewSignal(30), PianoOptions{}) })
}

func TestPitchAndNames(t *testing.T) {
	if p := pitch(69); p != 440 {
		t.Errorf("A4 = %v Hz", p)
	}
	if p := pitch(60); p < 261.6 || p > 261.7 {
		t.Errorf("C4 = %v Hz", p)
	}
	for m, want := range map[int]string{60: "C4", 61: "C#4", 69: "A4", 72: "C5"} {
		if got := named(m); got != want {
			t.Errorf("named(%d) = %s, want %s", m, got, want)
		}
	}
}

func TestDrumPad(t *testing.T) {
	hit := ui.NewSignal("")
	named := []Pad{{"k", "Boom", sound.Kick}, {"s", "Tss", sound.Snare}, {"h", "Tick", sound.Hat}}
	tt := uitest.Open(t, uitest.Padded(func() { DrumPad("Pads", named, hit, DrumPadOptions{}) }), 500, 300)
	uitest.Rests(t, tt, "drum pad")
	r := uitest.Find(t, tt, "Tss")
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H*0.8}
	rest := tt.Image().RGBAAt(int(p.X), int(p.Y))
	before := uitest.Baseline()
	tt.Press(p, 0)
	tt.Frame()
	if hit.Peek() != "s" {
		t.Fatalf("hit %q, want s", hit.Peek())
	}
	tt.Advance(30 * time.Millisecond)
	lit := tt.Image().RGBAAt(int(p.X), int(p.Y))
	tt.Release(p)
	uitest.Rests(t, tt, "drum pad")
	if absDiff(lit.R, rest.R)+absDiff(lit.G, rest.G)+absDiff(lit.B, rest.B) < 30 {
		t.Errorf("pad did not flash: %v at rest, %v struck", rest, lit)
	}
	// The press focused Tss; Tab moves to Tick.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if hit.Peek() != "h" {
		t.Errorf("hit %q after Tab and Space, want h", hit.Peek())
	}
	uitest.Cues(t, before, sound.Drum, sound.Drum)
	bare := []Pad{{ID: "k", Piece: sound.Kick}, {ID: "s", Piece: sound.Snare}, {ID: "h", Piece: sound.Hat}}
	tt2 := uitest.Open(t, uitest.Padded(func() { DrumPad("Pads", bare, hit, DrumPadOptions{}) }), 500, 300)
	tt2.Frame()
	if !shows(tt2, "Snare") {
		t.Errorf("default names missing: %q", tt2.Texts())
	}
	rejects(t, `media: DrumPad "x" has unknown piece(9)`, func() { DrumPad("x", []Pad{{ID: "a", Piece: 9}}, ui.NewSignal(""), DrumPadOptions{}) })
	rejects(t, `media: DrumPad "x" needs a label, pads, a name each or none and columns not negative`, func() {
		DrumPad("x", []Pad{{"a", "a", sound.Kick}, {ID: "b"}, {ID: "c"}}, ui.NewSignal(""), DrumPadOptions{})
	})
}
