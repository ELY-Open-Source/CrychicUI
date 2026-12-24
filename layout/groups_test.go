package layout

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestShelf(t *testing.T) {
	clicked := 0
	tt := uitest.Open(t, func() { Shelf("Recent", ShelfOptions{OnAction: func() { clicked++ }}, text("Album")) }, 400, 200)
	uitest.Rests(t, tt, "Shelf")
	before := uitest.Baseline()
	if err := tt.Hover("See all"); err != nil {
		t.Fatal(err)
	}
	uitest.Settles(t, tt, "Shelf hover")
	uitest.Click(t, tt, "See all")
	if clicked != 1 {
		t.Errorf("clicked %d", clicked)
	}
	uitest.Cues(t, before, sound.Tap)
	uitest.Find(t, tt, "Album")
}

func TestShelfTitleFollows(t *testing.T) {
	title := ui.NewSignal("Recent")
	tt := uitest.Open(t, func() { Shelf(title, ShelfOptions{}, none) }, 400, 200)
	title.Set("Popular")
	tt.Frame()
	if tt.HasText("Recent") || !tt.HasExactText("Popular") {
		t.Errorf("texts %q after a new title", tt.Texts())
	}
	if !slices.ContainsFunc(tt.AccessAll(), func(n ui.AccessInfo) bool { return n.Name == "Popular" && n.Focusable }) {
		t.Error("the scroll area kept its old name")
	}
}

func TestIsland(t *testing.T) {
	two := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			Island(func() {
				ui.Text("One")
				ui.Show(two, text("Two"))
			})
		})
	}, 300, 200)
	uitest.Rests(t, tt, "Island")
	two.Set(true)
	tt.Frame()
	uitest.Settles(t, tt, "Island resize")
	if uitest.Find(t, tt, "Two").X <= uitest.Find(t, tt, "One").X {
		t.Error("new content did not join the pill")
	}
}

func TestBoard(t *testing.T) {
	tt := uitest.Open(t, func() { Board([]string{"Backlog", "Doing"}, same[string], label) }, 400, 200)
	uitest.Settles(t, tt, "Board columns")
	backlog, doing := uitest.Find(t, tt, "Backlog"), uitest.Find(t, tt, "Doing")
	if doing.X <= backlog.X || doing.Y != backlog.Y {
		t.Errorf("columns at %v %v", backlog, doing)
	}
}

func TestLadder(t *testing.T) {
	tt := uitest.Open(t, func() { Ladder([]string{"One", "Two"}, same[string], label) }, 300, 200)
	uitest.Settles(t, tt, "Ladder rows")
	one, two := uitest.Find(t, tt, "One"), uitest.Find(t, tt, "Two")
	if one.X+one.W >= two.X || two.Y <= one.Y {
		t.Errorf("rows did not alternate: %v %v", one, two)
	}
}

func TestGrouped(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"First", "Second"}, slices.Equal)
	var root ui.Element
	tt := uitest.Open(t, func() { root = Grouped(rows, same[string], label) }, 300, 200)
	uitest.Rests(t, tt, "Grouped")
	two := root.LayoutBounds().H
	rows.Set([]string{"First", "Second", "Third"})
	tt.Frame()
	if h := root.LayoutBounds().H; h > two+10 {
		t.Errorf("height jumped from %v to %v", two, h)
	}
	uitest.Settles(t, tt, "Grouped enter")
	uitest.Find(t, tt, "Third")
	three := root.LayoutBounds().H
	if three < two+20 {
		t.Errorf("height %v after a third row, was %v", three, two)
	}
	rows.Set([]string{"First"})
	tt.Frame()
	if h := root.LayoutBounds().H; h < three-30 {
		t.Errorf("height jumped from %v to %v", three, h)
	}
	uitest.Settles(t, tt, "Grouped exit")
	if tt.HasText("Second") || tt.HasText("Third") {
		t.Errorf("removed rows remain: %q", tt.Texts())
	}
}

func TestGroupedLines(t *testing.T) {
	rows, th := ui.NewSignalFunc([]string{"First", "Second", "Third"}, slices.Equal), ui.LightTheme()
	tt := uitest.Open(t, func() {
		Grouped(rows, same[string], func(string) { ui.Box().Style(s.Height(20)) })
	}, 300, 200)
	// Rows are 36 high, under a border of 1.
	check := func(want ...int) {
		t.Helper()
		tt.Advance(time2s)
		img := tt.Image()
		var got []int
		for y := range 200 {
			if near(img, 150, y, th.Resolve(th.Border)) {
				got = append(got, y)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("lines at %v, want %v", got, want)
		}
	}
	check(0, 37, 74, 111)
	rows.Set([]string{"Second", "Third"})
	tt.Frame()
	check(0, 37, 74)
}

func TestSheet(t *testing.T) {
	tt := uitest.Open(t, func() { Sheet(text("Letter")) }, 500, 300)
	uitest.Settles(t, tt, "Sheet arrival")
	uitest.Find(t, tt, "Letter")
}
