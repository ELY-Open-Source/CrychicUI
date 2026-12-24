package choice

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestKnob(t *testing.T) {
	v := num(50)
	changes, changed := count()
	var el ui.Element
	tt := uitest.Open(t, uitest.Padded(func() { el = Knob("Gain", v, 0, 100, KnobOptions{Step: 5}).OnChange(changed) }), 200, 200)
	r := el.LayoutBounds()
	uitest.Find(t, tt, "50")
	before := uitest.Baseline()
	top := ui.Point{X: r.X + r.W/2, Y: r.Y}
	tt.Press(point(r, 0.5, 0.5), 0)
	tt.MoveTo(top)
	if v.Peek() != 75 {
		t.Fatalf("drag up half a size gave %v, want 75", v.Peek())
	}
	tt.Release(top)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyDown)
	if v.Peek() != 95 || *changes != 3 {
		t.Errorf("End then Down gave %v, changes %d", v.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	uitest.Settles(t, tt, "Knob arc")
	uitest.Find(t, tt, "95")
}

// The arc follows a value whose text stays the same.
func TestKnobArcFollowsAlone(t *testing.T) {
	v := num(1)
	tt := uitest.Open(t, uitest.Padded(func() { Knob("Gain", v, 0, 10, KnobOptions{}) }), 200, 200)
	old := tt.Image()
	v.Set(1.4)
	tt.Frame()
	uitest.Settles(t, tt, "Knob arc")
	uitest.Find(t, tt, "1")
	if n := differ(old, tt.Image()); n < 40 {
		t.Errorf("a new arc changes %d pixels", n)
	}
}

func TestNumberStepper(t *testing.T) {
	v := num(0.8)
	changes, changed := count()
	tt := uitest.Open(t, func() { NumberStepper("Opacity", v, 0, 1, 0.1, NumberStepperOptions{Format: "%.1f"}).OnChange(changed) }, 240, 80)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Increase Opacity")
	uitest.Click(t, tt, "Increase Opacity")
	if v.Peek() != 1 {
		t.Fatalf("value %v, want 1", v.Peek())
	}
	if a, ok := tt.AccessNamed("Increase Opacity"); !ok || !a.Disabled {
		t.Errorf("found %v, plus stays on at the top", ok)
	}
	uitest.Click(t, tt, "Decrease Opacity")
	if v.Peek() != 0.9 || *changes != 3 {
		t.Errorf("value %v, changes %d, want 0.9 and 3", v.Peek(), *changes)
	}
	tt.Key(0, ui.KeyDown)
	if v.Peek() != 0.8 {
		t.Errorf("Down gave %v, want 0.8", v.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	uitest.Settles(t, tt, "NumberStepper digits")
	uitest.Find(t, tt, "0.8")
}

// The focused button keeps the keys at a limit.
func TestNumberStepperKeepsFocusAtTheLimit(t *testing.T) {
	v := num(2)
	changes, changed := count()
	tt := uitest.Open(t, func() { NumberStepper("Guests", v, 0, 3, 1, NumberStepperOptions{}).OnChange(changed) }, 240, 80)
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != 3 || *changes != 1 || !tt.Focused("Increase Guests") {
		t.Fatalf("at the top %v, changes %d, plus focused %v", v.Peek(), *changes, tt.Focused("Increase Guests"))
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if v.Peek() != 2 || !tt.Focused("Decrease Guests") {
		t.Errorf("Down gave %v, minus focused %v", v.Peek(), tt.Focused("Decrease Guests"))
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
}

// Keys follow the side the element's own lines start.
func TestDialKeysMirror(t *testing.T) {
	ran := 0
	for _, p := range []struct {
		name          string
		box, window   ui.Direction
		knob, starred float64
	}{
		{"left to right", ui.LeftToRight, ui.LeftToRight, 40, 2},
		{"a right-to-left part", ui.RightToLeft, ui.LeftToRight, 60, 4},
		{"a left-to-right part", ui.LeftToRight, ui.RightToLeft, 40, 2},
	} {
		ran++
		k, stars := num(50), ui.NewSignal(3)
		tt := uitest.Open(t, func() {
			ui.Column().Direction(p.box).Style(s.Width(s.Fill)).Children(func() {
				Knob("Gain", k, 0, 100, KnobOptions{Step: 10})
				StarRating("Stars", stars, StarRatingOptions{})
			})
		}, 300, 200)
		tt.SetDirection(p.window)
		tt.Frame()
		for _, name := range []string{"Gain", "Stars"} {
			if err := tt.Focus(name); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyLeft)
		}
		if k.Peek() != p.knob || float64(stars.Peek()) != p.starred {
			t.Errorf("%s: Left gave %v and %v, want %v and %v", p.name, k.Peek(), stars.Peek(), p.knob, p.starred)
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestWheel(t *testing.T) {
	months, sel, spacing := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}, ui.NewSignal("Jan"), ui.NewSignal(float32(4))
	changes, changed := count()
	var el ui.Element
	tt := uitest.Open(t, func() {
		c := ui.Current()
		ui.Effect(func() {
			th := *ui.LightTheme()
			th.Spacing = spacing.Get()
			c.SetTheme(&th)
		})
		uitest.Padded(func() { el = Wheel("Month", months, sel).OnChange(changed) })()
	}, 300, 300)
	before := uitest.Baseline()
	r := el.LayoutBounds()
	row, mid := r.H/5, point(r, 0.5, 0.5)
	up := func(rows float32) ui.Point { return ui.Point{X: mid.X, Y: mid.Y - row*rows} }
	tt.Press(mid, 0)
	for i := 1; i <= 6; i++ {
		tt.MoveTo(up(float32(i) / 2))
		tt.Advance(16 * time.Millisecond)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Release(up(3))
	tt.Advance(2 * time.Second)
	if sel.Peek() != "Apr" || *changes != 1 {
		t.Fatalf("drag three rows gave %s, changes %d", sel.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	tt.Key(0, ui.KeyDown)
	tt.Advance(2 * time.Second)
	if sel.Peek() != "May" {
		t.Errorf("Down gave %s", sel.Peek())
	}
	all := []sound.Cue{sound.Tick, sound.Tick, sound.Tick, sound.Tick}
	uitest.Cues(t, before, all...)
	tt.Scroll(mid, 0, row*2)
	tt.Advance(2 * time.Second)
	if sel.Peek() != "Jun" {
		t.Errorf("scrolling two rows from May gave %s, want Jun at the end", sel.Peek())
	}
	all = append(all, sound.Tick)
	uitest.Cues(t, before, all...)
	spacing.Set(5)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if h := el.LayoutBounds().H; h != 200 {
		t.Errorf("roomier theme gave height %v, want 200", h)
	}
	centered(t, tt, el, "Jun")
	if sel.Peek() != "Jun" || *changes != 3 {
		t.Errorf("roomier theme moved the wheel to %s, changes %d", sel.Peek(), *changes)
	}
	sel.Set("Jan")
	tt.Frame()
	tt.Advance(2 * time.Second)
	centered(t, tt, el, "Jan")
	uitest.Cues(t, before, all...)
	if *changes != 3 {
		t.Errorf("app change ran OnChange, %d in all", *changes)
	}
}

// centered checks that item rests in the wheel's middle.
func centered(t *testing.T, tt *ui.Tester, wheel ui.Element, item string) {
	t.Helper()
	want, got := wheel.Bounds().Center().Y, uitest.Find(t, tt, item).Center().Y
	if d := got - want; d < -1 || d > 1 {
		t.Errorf("%s rests at %v, want %v", item, got, want)
	}
}

// The day list of a date wheel grows and shrinks.
func TestWheelFollowsItems(t *testing.T) {
	days, sel := texts("28", "29", "30", "31"), ui.NewSignal("31")
	changes, changed := count()
	var el ui.Element
	february := func() {
		days.Set([]string{"28"})
		sel.Set("28")
	}
	tt := uitest.Open(t, uitest.Padded(func() {
		ui.ButtonBase().Label("February").Style(s.Size(80, 20)).OnClick(february)
		el = Wheel("Day", days, sel).OnChange(changed)
	}), 300, 300)
	centered(t, tt, el, "31")
	before := uitest.Baseline()
	uitest.Click(t, tt, "February")
	tt.Advance(2 * time.Second)
	centered(t, tt, el, "28")
	days.Set([]string{"26", "27", "28"})
	tt.Frame()
	tt.Advance(2 * time.Second)
	centered(t, tt, el, "28")
	if *changes != 0 || sel.Peek() != "28" {
		t.Errorf("a new list gave %s, changes %d", sel.Peek(), *changes)
	}
	uitest.Cues(t, before)
	tt.Focus("Day")
	tt.Key(0, ui.KeyUp)
	if sel.Peek() != "27" {
		t.Errorf("Up in the new list gave %s", sel.Peek())
	}
	rejects(t, "choice: Wheel needs a label and a valid selection", func() { Wheel("Day", []string{"1"}, ui.NewSignal("2")) })
	rejects(t, "choice: Wheel needs distinct, non-empty items", func() { Wheel("Day", []string{"1", "1"}, ui.NewSignal("1")) })
	later(t, "choice: Wheel needs a label and a valid selection", func() { Wheel("Day", days, sel) }, func() { sel.Set("9") })
}

func TestRanking(t *testing.T) {
	items := texts("Speed", "Price", "Support")
	changes, changed := count()
	tt := uitest.Open(t, func() { Ranking("Priorities", items).OnChange(changed) }, 300, 200)
	before := uitest.Baseline()
	a, b := uitest.Find(t, tt, "Speed"), uitest.Find(t, tt, "Support")
	tt.Press(a.Center(), 0)
	for i := 1; i <= 8; i++ {
		tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2 + (b.Y-a.Y)*float32(i)/8})
	}
	tt.Release(b.Center())
	if want := []string{"Price", "Support", "Speed"}; !slices.Equal(items.Peek(), want) || *changes != 1 {
		t.Fatalf("drag gave %v, changes %d", items.Peek(), *changes)
	}
	uitest.Settles(t, tt, "Ranking slide")
	uitest.Click(t, tt, "Support")
	tt.Key(ui.Alt, ui.KeyUp)
	if want := []string{"Support", "Price", "Speed"}; !slices.Equal(items.Peek(), want) {
		t.Fatalf("Alt+Up gave %v", items.Peek())
	}
	tt.Key(ui.Alt, ui.KeyDown)
	if want := []string{"Price", "Support", "Speed"}; !slices.Equal(items.Peek(), want) || *changes != 3 {
		t.Fatalf("Alt+Down on the moved row gave %v, changes %d", items.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Drop, sound.Drop, sound.Drop)
	items.Set([]string{"Speed", "Care"})
	tt.Frame()
	uitest.Rests(t, tt, "Ranking")
	if x, y := uitest.Find(t, tt, "Speed"), uitest.Find(t, tt, "Care"); x.Y >= y.Y || tt.HasText("Price") || *changes != 3 {
		t.Errorf("an app change shows %q, changes %d", tt.Texts(), *changes)
	}
	rejects(t, "choice: Ranking needs a label and items", func() { Ranking("x", nil) })
	later(t, "choice: Ranking needs distinct, non-empty items", func() { Ranking("x", items) }, func() { items.Set([]string{"A", "A"}) })
}
