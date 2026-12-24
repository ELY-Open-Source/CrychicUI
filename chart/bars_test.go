package chart

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var months = []string{"Jan", "Feb", "Mar"}

func TestBars(t *testing.T) {
	vs, at, changed := followed([]float64{4, 8, 2}), none(), 0
	var accent s.Color
	tt := uitest.Open(t, func() {
		themed(&accent, func(t *ui.Theme) s.Color { return t.Accent })
		Bars("Sales", months, vs, at, BarsOptions{}).OnChange(func() { changed++ })
	}, 500, 300)
	whole := ui.Rect{W: 500, H: 300}
	tt.Advance(150 * time.Millisecond)
	early := inkedIn(tt, whole, accent)
	uitest.Settles(t, tt, "bars")
	full := inkedIn(tt, whole, accent)
	if full == 0 || float64(early) > 0.8*float64(full) {
		t.Errorf("bars at 150 ms have %d of %d pixels; they should grow", early, full)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Feb: 8")
	if at.Peek() != 1 || changed != 1 {
		t.Fatalf("at %d, changed %d", at.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "dim")
	old := uitest.Find(t, tt, "Mar: 2")
	vs.Set([]float64{4, 8, 6})
	tt.Frame()
	if now := uitest.Find(t, tt, "Mar: 6"); now.H > old.H+4 {
		t.Errorf("bar jumped from %v to %v", old, now)
	}
	tt.Advance(40 * time.Millisecond)
	uitest.Settles(t, tt, "spring")
	if now := uitest.Find(t, tt, "Mar: 6"); now.H < 2.5*old.H {
		t.Errorf("bar rests at %v from %v", now, old)
	}
	uitest.Click(t, tt, "Feb: 8")
	if changed != 1 {
		t.Errorf("the chosen bar told %d changes", changed)
	}
	panics(t, "chart: Bars \"x\" values must be finite", func() { Bars("x", months, []float64{1, math.NaN(), 2}, none(), BarsOptions{}) })
	panics(t, "chart: Bars \"x\" needs a value per label", func() { Bars("x", months, []float64{1}, none(), BarsOptions{}) })
	panics(t, "chart: Bars \"x\" needs a choice from -1 to 2", func() { Bars("x", months, []float64{1, 2, 3}, nil, BarsOptions{}) })
}

func TestLineHoverAndPick(t *testing.T) {
	at, changed := none(), 0
	tt := uitest.Open(t, func() {
		Line("Visits", months, []Series{{Name: "Web", Values: []float64{1, 5, 3}}}, at, LineOptions{}).OnChange(func() { changed++ })
	}, 500, 300)
	uitest.Settles(t, tt, "line")
	feb := uitest.Find(t, tt, "Feb")
	tt.MoveTo(pt(feb.X+feb.W/2, 150))
	tt.Frame()
	if !tt.HasText("Feb: Web 5") {
		t.Fatalf("no tip: %q", tt.Texts())
	}
	before := uitest.Baseline()
	tt.ClickAt(pt(feb.X+feb.W/2, 150))
	if at.Peek() != 1 || changed != 1 {
		t.Fatalf("at %d, changed %d", at.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
}

func TestLaterBadValuesPanic(t *testing.T) {
	names, vs, at := followed(months), followed([]float64{1, 2, 3}), none()
	uitest.Open(t, func() { Bars("x", names, vs, at, BarsOptions{}) }, 500, 300)
	uitest.Panics(t, "chart: Bars \"x\" needs a choice from -1 to 2", func() { at.Set(3) })
	at.Set(-1)
	uitest.Panics(t, "chart: Bars \"x\" needs a value per label", func() { vs.Set([]float64{1}) })
}
