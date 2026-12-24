package motion

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// moves checks measure changes within 600 ms, then loops.
func moves(t *testing.T, tt *ui.Tester, what string, measure func() float32) {
	t.Helper()
	a := measure()
	changed := false
	for range 6 {
		tt.Advance(100 * time.Millisecond)
		changed = changed || measure() != a
	}
	if !changed {
		t.Errorf("%s: did not move", what)
	}
	loops(t, tt, what)
}

// stillUnderReduceMotion checks a loop stops when asked for less motion.
func stillUnderReduceMotion(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	if inMotion(tt) {
		t.Errorf("%s: loops under reduced motion", what)
	}
}

func TestBob(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Bob(dot) }), 200, 200)
	moves(t, tt, "bob", func() float32 { return uitest.Find(t, tt, "dot").Y })
	stillUnderReduceMotion(t, tt, "bob")
	panics(t, "motion: Bob needs content", func() { Bob(nil) })
}

func TestBobFollowsSpacing(t *testing.T) {
	for _, spacing := range []float32{4, 8} {
		tt := uitest.Open(t, spaced(ui.NewSignal(spacing), func() { Bob(dot) }), 200, 200)
		y := uitest.Find(t, tt, "dot").Y
		tt.Advance(1200 * time.Millisecond)
		if up := y - uitest.Find(t, tt, "dot").Y; abs(up-1.5*spacing) > 0.5 {
			t.Errorf("spacing %v: rose %v, want %v", spacing, up, 1.5*spacing)
		}
	}
}

func TestBreathe(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Breathe(dot) }), 200, 200)
	r := uitest.Find(t, tt, "dot")
	moves(t, tt, "breathe", func() float32 { return float32(tt.Image().RGBAAt(int(r.X+20), int(r.Y+20)).G) })
	stillUnderReduceMotion(t, tt, "breathe")
	panics(t, "motion: Breathe needs content", func() { Breathe(nil) })
}

func TestBeat(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Beat(dot) }), 200, 200)
	moves(t, tt, "beat", func() float32 { return uitest.Find(t, tt, "dot").W })
	stillUnderReduceMotion(t, tt, "beat")
	panics(t, "motion: Beat needs content", func() { Beat(nil) })
}

func TestSpinning(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Spinning(dot) }), 200, 200)
	moves(t, tt, "spin", func() float32 { return uitest.Find(t, tt, "dot").W })
	stillUnderReduceMotion(t, tt, "spin")
	panics(t, "motion: Spinning needs content", func() { Spinning(nil) })
}

func TestOrbit(t *testing.T) {
	names := ui.NewSignalFunc([]string{"p0", "p1", "p2"}, nil)
	text := func(name string) { ui.Text(name) }
	tt := uitest.Open(t, func() { Orbit(names, same[string], text, OrbitOptions{}) }, 200, 200)
	moves(t, tt, "orbit", func() float32 { return uitest.Find(t, tt, "p0").X })
	names.Set([]string{"p1", "p3"})
	tt.Frame()
	if a, b := uitest.Find(t, tt, "p1").Center(), uitest.Find(t, tt, "p3").Center(); abs(a.X+b.X-128) > 1 || abs(a.Y+b.Y-128) > 1 {
		t.Errorf("two items at %v and %v, want opposite each other around 64,64", a, b)
	}
	const want = "motion: Orbit needs n ≥ 1 and an item"
	panics(t, want, func() { Orbit([]string{}, same[string], text, OrbitOptions{}) })
	panics(t, want, func() { Orbit([]string{"a"}, same[string], nil, OrbitOptions{}) })
	panics(t, "motion: Orbit needs finite numbers", func() {
		Orbit([]string{"a"}, same[string], text, OrbitOptions{Radius: float32(nan())})
	})
	panics(t, "motion: Orbit duplicate key a (keys must be unique)", func() {
		Orbit([]string{"a", "a"}, same[string], text, OrbitOptions{})
	})
	var none func() []string
	panics(t, "motion: Orbit requires non-nil items", func() { Orbit(none, same[string], text, OrbitOptions{}) })
}

// kicks checks run changes start motion; first builds rest.
func kicks(t *testing.T, run *ui.Signal[uint64], tt *ui.Tester, what string, measure func() float32) {
	t.Helper()
	if inMotion(tt) {
		t.Errorf("%s: moves on first build", what)
	}
	a := measure()
	run.Set(1)
	tt.Frame()
	changed := false
	for range 8 {
		tt.Advance(40 * time.Millisecond)
		changed = changed || measure() != a
	}
	if !changed {
		t.Errorf("%s: run change did not move it", what)
	}
	tt.Advance(time.Second)
	if inMotion(tt) || measure() != a {
		t.Errorf("%s: did not come to rest where it started", what)
	}
}

func TestShake(t *testing.T) {
	run := ui.NewSignal[uint64](0)
	tt := uitest.Open(t, padded(func() { Shake(run.Get, dot) }), 200, 200)
	kicks(t, run, tt, "shake", func() float32 { return uitest.Find(t, tt, "dot").X })
	panics(t, "motion: Shake needs content", func() { Shake(never, nil) })
	panics(t, "motion: Shake requires non-nil run", func() { Shake(nil, dot) })
}

func TestWiggle(t *testing.T) {
	run := ui.NewSignal[uint64](0)
	tt := uitest.Open(t, padded(func() { Wiggle(run.Get, dot) }), 200, 200)
	kicks(t, run, tt, "wiggle", func() float32 { return uitest.Find(t, tt, "dot").W })
	panics(t, "motion: Wiggle needs content", func() { Wiggle(never, nil) })
	panics(t, "motion: Wiggle requires non-nil run", func() { Wiggle(nil, dot) })
}

func TestJump(t *testing.T) {
	run := ui.NewSignal[uint64](0)
	tt := uitest.Open(t, padded(func() { Jump(run.Get, dot) }), 200, 200)
	kicks(t, run, tt, "jump", func() float32 { return uitest.Find(t, tt, "dot").Y })
	panics(t, "motion: Jump needs content", func() { Jump(never, nil) })
	panics(t, "motion: Jump requires non-nil run", func() { Jump(nil, dot) })
}
