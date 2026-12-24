package kit

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type (
	textFunc   = func() string
	textSignal = *ui.Signal[string]
	textMemo   = *ui.Memo[string]
	textAsync  = *ui.Async[string]

	title string
)

// rejects checks that every call panics with want.
func rejects(t *testing.T, want string, calls ...func()) {
	t.Helper()
	for _, call := range calls {
		uitest.Panics(t, want, func() { ui.NewTester(call, 200, 100).Close() })
	}
}

func TestDeadElementsPanic(t *testing.T) {
	for want, call := range map[string]func(e ui.Element){
		"kit: OnClick requires live e element":   func(e ui.Element) { OnClick(e, sound.Tap, func() {}) },
		"kit: OnChange requires live e element":  func(e ui.Element) { OnChange(e, sound.Tap) },
		"kit: Press requires live e element":     func(e ui.Element) { Press(e) },
		"kit: Lift requires live e element":      func(e ui.Element) { Lift(e) },
		"kit: Arrive requires live e element":    func(e ui.Element) { Arrive(e, From{Fade: 1}, 0) },
		"kit: Stagger requires live row element": func(e ui.Element) { Stagger()(e) },
		"kit: Resting requires live e element": func(e ui.Element) {
			Resting(e, ui.NewSignal(ui.Point{}), ui.DraggableOptions{})
		},
	} {
		rejects(t, want, func() { call(ui.Element{}) }, func() {
			e := ui.Box()
			e.Remove()
			call(e)
		})
	}
}

func TestUnknownCuesPanic(t *testing.T) {
	next := sound.Cue(len(sound.Cues()))
	rejects(t, "kit: OnClick unknown cue 17 (0 to 16)", func() { OnClick(ui.Box(), next, func() {}) })
	rejects(t, "kit: OnChange unknown cue 17 (0 to 16)", func() { OnChange(ui.Box(), next) })
	uitest.Open(t, func() {
		for _, cue := range sound.Cues() {
			OnClick(ui.Box(), cue, func() {})
			OnChange(ui.Box(), cue)
		}
	}, 200, 100)
}

func TestNilFuncsPanic(t *testing.T) {
	rejects(t, "kit: OnClick requires non-nil fn", func() { OnClick(ui.Box(), sound.Tap, nil) })
	rejects(t, "kit: Inside requires non-nil fn", func() { Inside(4, nil) })
	rejects(t, "kit: Slide requires non-nil key", func() { Slide(nil, func(int) {}) })
	rejects(t, "kit: Slide requires non-nil content", func() { Slide(func() int { return 1 }, nil) })
}

func TestNilTextsPanic(t *testing.T) {
	rejects(t, "kit: Muted requires non-nil text",
		func() { Muted(textFunc(nil)) }, func() { Muted(textSignal(nil)) },
		func() { Muted(textMemo(nil)) }, func() { Muted(textAsync(nil)) })
	rejects(t, "kit: Numeric requires non-nil text",
		func() { Numeric(textFunc(nil)) }, func() { Numeric(textSignal(nil)) },
		func() { Numeric(textMemo(nil)) }, func() { Numeric(textAsync(nil)) })
	rejects(t, "kit: CardHead requires non-nil title",
		func() { CardHead("file", textFunc(nil), nil) }, func() { CardHead("file", textSignal(nil), nil) },
		func() { CardHead("file", textMemo(nil), nil) }, func() { CardHead("file", textAsync(nil), nil) })
	ink := s.Palette.Accent
	rejects(t, "kit: Chip requires non-nil text",
		func() { Chip(textFunc(nil), ink) }, func() { Chip(textSignal(nil), ink) },
		func() { Chip(textMemo(nil), ink) }, func() { Chip(textAsync(nil), ink) })
}

func TestInsideRejectsItsRadius(t *testing.T) {
	paint := func(*ui.Painter, ui.Rect) {}
	rejects(t, "kit: Inside invalid radius -1 (>=0)", func() { Inside(-1, paint) })
	rejects(t, "kit: Inside invalid radius NaN (>=0)", func() { Inside(float32(math.NaN()), paint) })
	for _, radius := range []float32{0, 999, float32(math.Inf(1))} {
		Inside(radius, paint)
	}
}

func TestArriveRejectsItsStart(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	arrive := func(from From, delay time.Duration) func() { return func() { Arrive(ui.Box(), from, delay) } }
	for _, k := range []struct {
		want  string
		from  From
		delay time.Duration
	}{
		{"kit: Arrive invalid From offset (NaN, 2) (must be finite)", From{X: nan, Y: 2}, 0},
		{"kit: Arrive invalid From offset (1, -Inf) (must be finite)", From{X: 1, Y: -inf}, 0},
		{"kit: Arrive invalid From.Scale -1 (finite >=0)", From{Scale: -1}, 0},
		{"kit: Arrive invalid From.Scale NaN (finite >=0)", From{Scale: nan}, 0},
		{"kit: Arrive invalid From.Scale +Inf (finite >=0)", From{Scale: inf}, 0},
		{"kit: Arrive invalid From.Fade 2 (0 to 1)", From{Fade: 2}, 0},
		{"kit: Arrive invalid From.Fade -0.5 (0 to 1)", From{Fade: -0.5}, 0},
		{"kit: Arrive invalid From.Fade NaN (0 to 1)", From{Fade: nan}, 0},
		{"kit: Arrive invalid delay -40ms (>=0)", From{Fade: 1}, -40 * time.Millisecond},
		{"kit: Arrive invalid delay -1ns (>=0)", From{}, -1},
	} {
		rejects(t, k.want, arrive(k.from, k.delay))
	}
	for _, from := range []From{{}, {X: -20, Y: 10}, {Scale: 2.4}, {Fade: 1}} {
		uitest.Rests(t, uitest.Open(t, arrive(from, 0), 200, 100), "arrival")
	}
}

func TestCardHeadRejectsItsGlyph(t *testing.T) {
	name := ui.NewSignal("Invoices")
	rejects(t, `kit: CardHead "Invoices" unknown glyph "nope"`,
		func() { CardHead("nope", "Invoices", nil) }, func() { CardHead("nope", name, nil) },
		func() { CardHead("nope", name.Get, nil) }, func() { CardHead("nope", ui.NewMemo(name.Get), nil) },
		func() { CardHead("nope", title("Invoices"), nil) }, func() {
			fetched, from := ui.NewAsyncSource[string]()
			from.Resolve("Invoices")
			CardHead("nope", fetched, nil)
		})
	rejects(t, `kit: CardHead "" unknown glyph ""`, func() { CardHead("", "", nil) })
}

func TestChipRejectsItsInk(t *testing.T) {
	name := ui.NewSignal("Paid")
	rejects(t, `kit: Chip "Paid" requires non-nil ink`,
		func() { Chip("Paid", (func() s.Color)(nil)) }, func() { Chip(name, (*ui.Signal[s.Color])(nil)) },
		func() { Chip(name.Get, (*ui.Memo[s.Color])(nil)) })
	unset := ui.NewSignal(s.Color{})
	rejects(t, `kit: Chip "Paid" requires set ink color`,
		func() { Chip("Paid", s.Color{}) }, func() { Chip(name, unset) },
		func() { Chip(name.Get, unset.Get) }, func() { Chip(name, ui.NewMemo(unset.Get)) })
	uitest.Open(t, func() { Chip("", s.Transparent) }, 200, 100)
}

func TestChipRejectsALaterInk(t *testing.T) {
	name, ink := ui.NewSignal("Paid"), ui.NewSignal(s.Palette.Success)
	tt := uitest.Open(t, func() { Chip(name, ink) }, 200, 100)
	name.Set("Overdue")
	ink.Set(s.Transparent)
	tt.Frame()
	uitest.Panics(t, `kit: Chip "Overdue" requires set ink color`, func() {
		ink.Set(s.Color{})
		tt.Frame()
	})
}
