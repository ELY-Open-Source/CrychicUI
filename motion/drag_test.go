package motion

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// drag presses, then moves by dx, dy in eight steps.
func drag(tt *ui.Tester, x, y, dx, dy float32) {
	tt.Press(at(x, y), 0)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(at(x+dx*float32(i)/8, y+dy*float32(i)/8))
	}
	tt.Release(at(x+dx, y+dy))
}

// middle is the mean position of pixels exactly k.
func middle(tt *ui.Tester, k s.Color) (float32, float32) {
	img, n := tt.Image(), float32(0)
	var sx, sy float32
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if p := img.RGBAAt(x, y); p.R == k.R && p.G == k.G && p.B == k.B {
				sx, sy, n = sx+float32(x), sy+float32(y), n+1
			}
		}
	}
	return sx / max(n, 1), sy / max(n, 1)
}

var (
	cards = []string{"Card 0", "Card 1", "Card 2"}
	pair  = []Item{{"a", "Archive"}, {"d", "Delete"}}
)

func card(name string) { ui.Box().Style(s.Size(160, 80)).Label(name) }

func row() { ui.Box().Style(s.Size(300, 48), s.Background(s.Palette.Accent)).Label("row") }

func TestCardStack(t *testing.T) {
	top, changes := ui.NewSignal(0), 0
	tt := uitest.Open(t, padded(func() {
		CardStack(cards, same[string], top, card, CardStackOptions{}).OnChange(func() { changes++ })
	}), 400, 300)
	r := uitest.Find(t, tt, "Card 0")
	drag(tt, r.X+80, r.Y+40, 20, 0)
	tt.Advance(2 * time.Second)
	if top.Peek() != 0 {
		t.Fatal("a short drag dismissed the card")
	}
	before := uitest.Baseline()
	drag(tt, r.X+80, r.Y+40, 220, 0)
	tt.Advance(2 * time.Second)
	if top.Peek() != 1 || changes != 1 {
		t.Fatalf("top %d, changes %d", top.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Swipe)
	if next := uitest.Find(t, tt, "Card 1"); next != r {
		t.Errorf("next card at %v, want %v", next, r)
	}
	top.Set(3)
	tt.Frame()
	uitest.Find(t, tt, "No more cards")
	top.Set(0)
	tt.Frame()
	if back := uitest.Find(t, tt, "Card 0"); back != r || tt.HasText("No more cards") || changes != 1 {
		t.Errorf("back at %v, texts %q, changes %d", back, tt.Texts(), changes)
	}
	const want = "motion: CardStack needs n ≥ 0, a top from 0 to n and a card"
	uitest.Panics(t, want, func() {
		top.Set(4)
		tt.Frame()
	})
	panics(t, want, func() { CardStack(cards, same[string], nil, card, CardStackOptions{}) })
	panics(t, want, func() { CardStack(cards, same[string], ui.NewSignal(-1), card, CardStackOptions{}) })
	panics(t, "motion: CardStack duplicate key a (keys must be unique)", func() {
		CardStack([]string{"a", "a"}, same[string], ui.NewSignal(0), card, CardStackOptions{})
	})
}

func TestCardStackKeepsACardPutBack(t *testing.T) {
	for name, c := range map[string]struct {
		cards []string
		back  func(cards *ui.Signal[[]string], top *ui.Signal[int])
	}{
		"top set back": {cards, func(_ *ui.Signal[[]string], top *ui.Signal[int]) { top.Set(0) }},
		"only card":    {cards[:1], func(_ *ui.Signal[[]string], top *ui.Signal[int]) { top.Set(0) }},
		"new card before it": {cards, func(all *ui.Signal[[]string], _ *ui.Signal[int]) {
			all.Set(append([]string{"New"}, cards...))
		}},
	} {
		top, all, changes := ui.NewSignal(0), ui.NewSignalFunc(c.cards, nil), 0
		tt := uitest.Open(t, padded(func() {
			CardStack(all, same[string], top, card, CardStackOptions{}).OnChange(func() {
				changes++
				c.back(all, top)
			})
		}), 400, 300)
		r, ink := uitest.Find(t, tt, "Card 0"), inked(tt, ui.Rect{W: 400, H: 300})
		before := uitest.Baseline()
		drag(tt, r.X+80, r.Y+40, 220, 0)
		tt.Advance(4 * time.Second)
		if now := uitest.Find(t, tt, "Card 0"); now != r || inked(tt, ui.Rect{W: 400, H: 300}) != ink || changes != 1 {
			t.Errorf("%s: card at %v, want %v drawn as before, changes %d", name, now, r, changes)
		}
		uitest.Cues(t, before, sound.Swipe)
	}
}

func TestCardStackHoldsLowerCards(t *testing.T) {
	top := ui.NewSignal(0)
	tt := uitest.Open(t, padded(func() { CardStack(cards, same[string], top, card, CardStackOptions{}) }), 400, 300)
	r, low := uitest.Find(t, tt, "Card 0"), uitest.Find(t, tt, "Card 1")
	// The edge of the second card shows below the first.
	drag(tt, r.X+80, r.Y+r.H+18, 200, 0)
	if now := uitest.Find(t, tt, "Card 1"); now != low {
		t.Errorf("a lower card moved from %v to %v", low, now)
	}
	tt.Advance(2 * time.Second)
	if top.Peek() != 0 {
		t.Errorf("dragging a lower card left top %d", top.Peek())
	}
}

func TestSwipeActions(t *testing.T) {
	chosen, changes := ui.NewSignal(""), 0
	tt := uitest.Open(t, padded(func() { SwipeActions(pair, chosen, row).OnChange(func() { changes++ }) }), 400, 200)
	accent := ui.LightTheme().Accent
	r := uitest.Find(t, tt, "row")
	// The row's right end shows the drag.
	covered := func() bool { return tinted(tt, int(r.X+290), int(r.Y+24), accent) }
	before := uitest.Baseline()
	drag(tt, r.X+250, r.Y+24, -200, 0)
	tt.Advance(2 * time.Second)
	if covered() {
		t.Fatal("row did not open")
	}
	uitest.Cues(t, before, sound.Swipe)
	uitest.Click(t, tt, "Delete")
	tt.Advance(2 * time.Second)
	if chosen.Peek() != "d" || changes != 1 || !covered() {
		t.Errorf("chosen %q, changes %d, closed %v", chosen.Peek(), changes, covered())
	}
	uitest.Cues(t, before, sound.Swipe, sound.Tap)
	drag(tt, r.X+250, r.Y+24, -200, 0)
	tt.Advance(2 * time.Second)
	if covered() {
		t.Fatal("row did not open again")
	}
	uitest.Click(t, tt, "Delete")
	tt.Advance(2 * time.Second)
	if chosen.Peek() != "d" || changes != 1 || !covered() {
		t.Errorf("the same action again: chosen %q, changes %d, closed %v", chosen.Peek(), changes, covered())
	}
	const want = "motion: SwipeActions needs actions, a chosen pointer and content"
	panics(t, want, func() { SwipeActions(nil, chosen, row) })
	panics(t, want, func() { SwipeActions(pair, nil, row) })
	panics(t, "motion: SwipeActions actions need labels", func() { SwipeActions([]Item{{"a", ""}}, chosen, row) })
	panics(t, "motion: SwipeActions requires non-empty item ID", func() { SwipeActions([]Item{{"", "x"}}, chosen, row) })
	panics(t, "motion: SwipeActions duplicate key a (keys must be unique)", func() {
		SwipeActions([]Item{{"a", "x"}, {"a", "y"}}, chosen, row)
	})
}

func TestThrowable(t *testing.T) {
	slot, changes := ui.NewSignal(0), 0
	tt := uitest.Open(t, padded(func() { Throwable("Tile", slot, ThrowableOptions{}).OnChange(func() { changes++ }) }), 400, 200)
	r := uitest.Find(t, tt, "Tile")
	before := uitest.Baseline()
	drag(tt, r.X+30, r.Y+30, 150, 0)
	tt.Advance(2 * time.Second)
	if slot.Peek() != 2 || changes != 1 {
		t.Fatalf("slot %d, changes %d", slot.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Drop)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(2 * time.Second)
	if slot.Peek() != 1 || changes != 2 {
		t.Errorf("left arrow left slot %d, changes %d", slot.Peek(), changes)
	}
	slot.Set(0)
	tt.Frame()
	tt.Advance(2 * time.Second)
	uitest.Cues(t, before, sound.Drop, sound.Drop)
	if !tinted(tt, int(r.X+4), int(r.Y+4), ui.LightTheme().Accent) || changes != 2 {
		t.Errorf("app slot 0 did not bring the tile back, or was heard: changes %d", changes)
	}
	const want = "motion: Throwable needs a label, two or more Slots and a slot among them"
	uitest.Panics(t, want, func() {
		slot.Set(3)
		tt.Frame()
	})
	panics(t, want, func() { Throwable("x", ui.NewSignal(3), ThrowableOptions{}) })
	panics(t, want, func() { Throwable("x", nil, ThrowableOptions{}) })
	panics(t, want, func() { Throwable("x", ui.NewSignal(0), ThrowableOptions{Slots: 1}) })
}

func TestThrowableReturnsWhenSetBack(t *testing.T) {
	slot, changes := ui.NewSignal(0), 0
	tt := uitest.Open(t, padded(func() {
		Throwable("Tile", slot, ThrowableOptions{}).OnChange(func() {
			changes++
			slot.Set(0)
		})
	}), 400, 200)
	r := uitest.Find(t, tt, "Tile")
	before := uitest.Baseline()
	for i, move := range []func(){
		func() { drag(tt, r.X+30, r.Y+30, 150, 0) },
		func() { tt.Key(0, ui.KeyRight) },
	} {
		move()
		tt.Advance(4 * time.Second)
		if !tinted(tt, int(r.X+4), int(r.Y+4), ui.LightTheme().Accent) || slot.Peek() != 0 || changes != i+1 {
			t.Errorf("move %d: tile not back in slot 0, or slot %d, changes %d", i, slot.Peek(), changes)
		}
	}
	uitest.Cues(t, before, sound.Drop, sound.Drop)
}

func TestDragsFollowSpacing(t *testing.T) {
	spacing, slot, chosen := ui.NewSignal[float32](4), ui.NewSignal(2), ui.NewSignal("")
	tt := uitest.Open(t, spaced(spacing, func() {
		Throwable("Tile", slot, ThrowableOptions{})
		SwipeActions(pair, chosen, row)
	}), 600, 300)
	accent := ui.LightTheme().Accent
	r := uitest.Find(t, tt, "row")
	drag(tt, r.X+250, r.Y+24, -200, 0)
	tt.Advance(2 * time.Second)
	before := uitest.Baseline()
	spacing.Set(5)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if slot.Peek() != 2 || !tinted(tt, 40+180+76, 40+40, accent) {
		t.Errorf("tile: slot %d, not at the new third slot", slot.Peek())
	}
	if end := int(r.X + 120); tinted(tt, end, 40+80+24, accent) || !tinted(tt, int(r.X+80), 40+80+24, accent) {
		t.Error("open row did not follow the wider actions")
	}
	uitest.Cues(t, before)
}

func TestCardStackSpacingMidFlight(t *testing.T) {
	spacing, top := ui.NewSignal[float32](4), ui.NewSignal(0)
	tt := uitest.Open(t, spaced(spacing, func() { CardStack(cards[:2], same[string], top, card, CardStackOptions{}) }), 400, 300)
	r := uitest.Find(t, tt, "Card 0")
	before := uitest.Baseline()
	drag(tt, r.X+80, r.Y+40, 220, 0)
	tt.Advance(50 * time.Millisecond)
	spacing.Set(5)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if top.Peek() != 1 {
		t.Errorf("spacing change mid-flight left top %d", top.Peek())
	}
	uitest.Cues(t, before, sound.Swipe)
}

func TestThrowableDirectionChange(t *testing.T) {
	slot, changes := ui.NewSignal(2), 0
	tt := uitest.Open(t, padded(func() { Throwable("Tile", slot, ThrowableOptions{}).OnChange(func() { changes++ }) }), 400, 200)
	before := uitest.Baseline()
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if slot.Peek() != 2 || changes != 0 {
		t.Errorf("direction change moved slot to %d with %d changes", slot.Peek(), changes)
	}
	uitest.Cues(t, before)
	if err := tt.Focus("Tile"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Advance(2 * time.Second)
	if slot.Peek() != 1 || changes != 1 {
		t.Errorf("right arrow, right to left: slot %d, changes %d", slot.Peek(), changes)
	}
}

// catch throws by dx, then holds it mid-flight.
func catch(tt *ui.Tester, x, y, dx float32) {
	drag(tt, x, y, dx, 0)
	tt.Advance(16 * time.Millisecond)
	tt.Press(at(x+dx, y), 0)
	tt.Advance(time.Second)
	tt.MoveTo(at(x+dx+1, y))
	tt.Advance(100 * time.Millisecond)
}

func TestCaughtDragsWait(t *testing.T) {
	top, chosen, slot, changes := ui.NewSignal(0), ui.NewSignal(""), ui.NewSignal(0), 0
	tt := uitest.Open(t, padded(func() {
		ui.Column().Style(s.Gap(40)).Children(func() {
			CardStack(cards[:2], same[string], top, card, CardStackOptions{})
			SwipeActions(pair, chosen, row)
			Throwable("Tile", slot, ThrowableOptions{}).OnChange(func() { changes++ })
		})
	}), 500, 500)
	first, line, tile := uitest.Find(t, tt, "Card 0"), uitest.Find(t, tt, "row"), uitest.Find(t, tt, "Tile")
	before := uitest.Baseline()
	for _, p := range []struct{ x, y, dx float32 }{
		{first.X + 80, first.Y + 40, 20}, {line.X + 250, line.Y + 24, -20}, {tile.X + 30, tile.Y + 30, 110},
	} {
		catch(tt, p.x, p.y, p.dx)
		if top.Peek() != 0 || slot.Peek() != 0 || changes != 0 {
			t.Errorf("held at %v: top %d, slot %d, changes %d", p, top.Peek(), slot.Peek(), changes)
		}
		uitest.Cues(t, before)
		tt.Release(at(p.x+p.dx+1, p.y))
		tt.Advance(2 * time.Second)
	}
	if top.Peek() != 0 || slot.Peek() == 0 || changes != 1 {
		t.Errorf("after release: top %d, slot %d, changes %d", top.Peek(), slot.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Drop)
}

func TestPullRefresh(t *testing.T) {
	busy, changes := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		PullRefresh(busy, PullRefreshOptions{}, func() { ui.Box().Style(s.Size(300, 200)).Label("feed") }).OnChange(func() { changes++ })
	}, 300, 300)
	y := func() float32 { return uitest.Find(t, tt, "feed").Y }
	rest := y()
	drag(tt, 150, 100, 0, 30)
	tt.Advance(time.Second)
	if busy.Peek() || abs(y()-rest) > 0.5 {
		t.Fatal("a short pull refreshed or did not spring back")
	}
	before := uitest.Baseline()
	tt.Press(at(150, 100), 0)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(at(150, 100+float32(i)*24))
	}
	if !tt.HasText("Release to refresh") {
		t.Errorf("past the threshold shows %q", tt.Texts())
	}
	tt.Release(at(150, 292))
	tt.Advance(time.Second)
	if !busy.Peek() || changes != 1 || !tt.HasText("Refreshing…") || y() <= rest {
		t.Fatalf("busy %v, changes %d, texts %q", busy.Peek(), changes, tt.Texts())
	}
	uitest.Cues(t, before, sound.Pop)
	busy.Set(false)
	tt.Frame()
	uitest.Settles(t, tt, "spring back when done")
	if abs(y()-rest) > 0.5 || changes != 1 {
		t.Errorf("did not spring back when done: %v from %v, changes %d", y(), rest, changes)
	}
	busy.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if abs(y()-rest-40) > 0.5 || !tt.HasText("Refreshing…") {
		t.Errorf("refreshing by the app holds at %v, texts %q", y(), tt.Texts())
	}
	panics(t, "motion: PullRefresh needs a refreshing pointer and content", func() { PullRefresh(nil, PullRefreshOptions{}, dot) })
}

func TestPullRefreshDoneAtOnce(t *testing.T) {
	busy, changes := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		PullRefresh(busy, PullRefreshOptions{}, func() { ui.Box().Style(s.Size(300, 200)).Label("feed") }).OnChange(func() {
			changes++
			busy.Set(false)
		})
	}, 300, 300)
	rest := uitest.Find(t, tt, "feed").Y
	before := uitest.Baseline()
	drag(tt, 150, 100, 0, 192)
	tt.Advance(3 * time.Second)
	if y := uitest.Find(t, tt, "feed").Y; abs(y-rest) > 0.5 || !tt.HasText("Pull to refresh") || changes != 1 {
		t.Errorf("feed at %v, want %v; texts %q, changes %d", y, rest, tt.Texts(), changes)
	}
	uitest.Cues(t, before, sound.Pop)
}
