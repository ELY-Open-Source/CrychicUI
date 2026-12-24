package layout

import (
	"fmt"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// lines shows n lines, n followed.
func lines(n *ui.Signal[int]) func() {
	return func() {
		ui.For(func() []int {
			all := make([]int, n.Get())
			for i := range all {
				all[i] = i
			}
			return all
		}, same[int], func(i int) { ui.Text(fmt.Sprintf("Line %d", i)).Style(s.Padding(4)) })
	}
}

func TestScrollAreaEdges(t *testing.T) {
	tt := uitest.Open(t, func() { ScrollArea(lines(ui.NewSignal(60))).Style(s.Size(300, 200)) }, 300, 200)
	tt.Advance(time2s)
	top, bottom := lum(tt.Image(), 290, 1), lum(tt.Image(), 290, 198)
	if bottom >= top {
		t.Fatal("no bottom shadow while content continues")
	}
	tt.Scroll(at(150, 100), 0, 200)
	tt.Advance(time2s)
	if lum(tt.Image(), 290, 1) >= top {
		t.Error("no top shadow once scrolled")
	}
}

func TestScrollerPages(t *testing.T) {
	back, forward := 0, 0
	tt := uitest.Open(t, func() {
		Scroller(ScrollerOptions{OnBack: func() { back++ }, OnForward: func() { forward++ }}, func() {
			for i := range 12 {
				ui.Column().Style(s.Size(90, 40), s.NoShrink(true)).Children(text(fmt.Sprintf("Tile %d", i)))
			}
		})
	}, 400, 100)
	before := uitest.Baseline()
	uitest.Rests(t, tt, "Scroller")
	b := uitest.Find(t, tt, "Scroll back")
	tt.ClickAt(at(b.X+b.W/2, b.Y+b.H/2))
	uitest.Cues(t, before)
	x5 := uitest.Find(t, tt, "Tile 5").X
	uitest.Click(t, tt, "Scroll forward")
	tt.Advance(time2s)
	if back != 0 || forward != 1 {
		t.Errorf("caller heard %d back, %d forward", back, forward)
	}
	uitest.Cues(t, before, sound.Tap)
	if x := uitest.Find(t, tt, "Tile 5").X; x > x5-200 {
		t.Errorf("Tile 5 moved from %v to %v, less than a page", x5, x)
	}
	uitest.Click(t, tt, "Scroll back")
	tt.Advance(time2s)
	if x := uitest.Find(t, tt, "Tile 5").X; back != 1 || abs(x-x5) > 0.5 {
		t.Errorf("back %d: Tile 5 at %v, want %v", back, x, x5)
	}
}

func TestScrollerHandsTheFocusOn(t *testing.T) {
	tt := uitest.Open(t, func() {
		Scroller(ScrollerOptions{}, func() { ui.Box().Style(s.Size(500, 40), s.NoShrink(true)) })
	}, 400, 100)
	uitest.Rests(t, tt, "Scroller")
	if err := tt.Focus("Scroll forward"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time2s)
	if !tt.Focused("Scroll back") {
		t.Error("the arrow turned off and dropped the focus")
	}
}

func TestStickyHeaderStays(t *testing.T) {
	tt := uitest.Open(t, func() { StickyHeader(text("Head"), lines(ui.NewSignal(60))).Style(s.Size(300, 200)) }, 300, 200)
	tt.Advance(time2s)
	y, below := uitest.Find(t, tt, "Head").Y, uitest.Find(t, tt, "Line 0")
	shade := lum(tt.Image(), 290, int(below.Y)+2)
	tt.Scroll(at(150, 150), 0, 300)
	tt.Advance(time2s)
	if uitest.Find(t, tt, "Head").Y != y {
		t.Error("header moved with the scroll")
	}
	if lum(tt.Image(), 290, int(below.Y)+2) >= shade {
		t.Error("no header shadow once scrolled")
	}
}

func TestScrollAreaEdgeFollowsContent(t *testing.T) {
	n := ui.NewSignal(3)
	tt := uitest.Open(t, func() { ScrollArea(lines(n)).Style(s.Size(300, 200)) }, 300, 200)
	tt.Advance(time2s)
	flat := lum(tt.Image(), 290, 198)
	n.Set(60)
	tt.Frame()
	tt.Advance(time2s)
	if lum(tt.Image(), 290, 198) >= flat {
		t.Error("no bottom shadow once content overflows")
	}
}

func TestKeyboardScrolls(t *testing.T) {
	wide := func() { ui.Box().Style(s.Size(900, 40), s.NoShrink(true)) }
	long, ran := lines(ui.NewSignal(60)), 0
	for _, tc := range []struct {
		name string
		tabs int
		key  ui.Key
		view func()
	}{
		{"ScrollArea", 1, ui.KeyDown, func() { ScrollArea(long).Style(s.Size(300, 200)) }},
		{"StickyHeader", 1, ui.KeyDown, func() { StickyHeader(text("Head"), long).Style(s.Size(300, 200)) }},
		{"Shelf", 2, ui.KeyRight, func() {
			Shelf("Recent", ShelfOptions{}, func() {
				ui.Text("Line 0")
				wide()
			})
		}},
		{"Scroller", 1, ui.KeyRight, func() {
			Scroller(ScrollerOptions{}, func() {
				ui.Text("Line 0")
				wide()
			})
		}},
		{"Board", 1, ui.KeyRight, func() { Board([]string{"Line 0", "b", "c"}, same[string], label) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt := uitest.Open(t, tc.view, 300, 200)
			tt.Advance(time2s)
			before := uitest.Find(t, tt, "Line 0")
			for range tc.tabs {
				tt.Key(0, ui.KeyTab)
			}
			tt.Key(0, tc.key)
			tt.Advance(time2s)
			if after, _ := tt.Find("Line 0"); after == before {
				t.Error("the key scrolled nothing")
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestScrollersShowTheirFocus(t *testing.T) {
	long, ran := lines(ui.NewSignal(60)), 0
	for _, tc := range []struct {
		name string
		view func() ui.Element
	}{
		{"ScrollArea", func() ui.Element { return ScrollArea(long) }},
		{"StickyHeader", func() ui.Element { return StickyHeader(text("Head"), long) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt := uitest.Open(t, uitest.Padded(func() { tc.view().Style(s.Size(200, 150)) }), 300, 200)
			tt.Advance(time2s)
			inside := ui.Rect{X: 10, Y: 100, W: 3, H: 10}
			before := crop(tt.Image(), inside)
			tt.Key(0, ui.KeyTab)
			tt.Advance(time2s)
			if crop(tt.Image(), inside) == before {
				t.Error("no focus ring inside the clipped edge")
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestScrollersHaveAName(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name string
		view func()
	}{
		{"ScrollArea", func() { ScrollArea(none) }},
		{"Scroller", func() { Scroller(ScrollerOptions{}, none) }},
		{"Board", func() { Board([]string{}, same[string], label) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			// Empty: both arrows are off, the area has no text.
			all := uitest.Open(t, tc.view, 300, 200).AccessAll()
			if !slices.ContainsFunc(all, func(n ui.AccessInfo) bool { return n.Name != "" && n.Focusable }) {
				t.Errorf("no named scroll area in %+v", all)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestScrollersAreNamed(t *testing.T) {
	tt := uitest.Open(t, func() {
		StickyHeader(text("Head"), none).Style(s.Size(300, 60))
		Shelf("Recent", ShelfOptions{}, none)
	}, 300, 200)
	for _, name := range []string{"Head", "Recent"} {
		if !slices.ContainsFunc(tt.AccessAll(), func(n ui.AccessInfo) bool { return n.Name == name && n.Focusable }) {
			t.Errorf("no focusable scroll area named %q", name)
		}
	}
}
