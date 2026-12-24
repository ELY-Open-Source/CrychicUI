package layout

import (
	"math"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestRejectsBadLaterValues sets each value after the view shows.
func TestRejectsBadLaterValues(t *testing.T) {
	n, align, active := ui.NewSignal(1.0), ui.NewSignal(s.Start), ui.NewSignal("a")
	list := func() *ui.Signal[[]string] { return ui.NewSignalFunc([]string{"a", "b"}, slices.Equal) }
	rows, weights := list(), ui.NewSignalFunc([]float32{1, 1}, slices.Equal)
	key, nan, side := same[string], func() { n.Set(math.NaN()) }, ui.NewSignal(DockLeft)
	columns := ui.NewSignal(1)
	twins := func() { rows.Set([]string{"a", "a"}) }
	for _, tc := range []struct {
		want string
		view func()
		set  func()
	}{
		{"AspectBox ratio must be finite and positive", func() { AspectBox(n, none) }, nan},
		{"Stack gap must be finite and non-negative", func() { Stack(n, none) }, nan},
		{"Inline gap must be finite and non-negative", func() { Inline(n, none) }, nan},
		{"Stage size must be finite and positive", func() { Stage(n, 1, none) }, nan},
		{"Stage size must be finite and positive", func() { Stage(1, n, none) }, nan},
		{"Masonry needs a column", func() { Masonry(columns.Get, rows, key, label) }, func() { columns.Set(0) }},
		{"Dock side out of range", func() { Dock(side.Get, true, none) }, func() { side.Set(9) }},
		{"Gutter n must be finite and non-negative", func() { Gutter(n) }, nan},
		{"Float offset must be finite", func() { Float(n, 0, none) }, nan},
		{"Float offset must be finite", func() { Float(0, n, none) }, nan},
		{"Container MaxWidth must be finite and non-negative", func() {
			Container(ContainerOptions{MaxWidth: func() float32 { return float32(n.Get()) }}, none)
		}, nan},
		{"AutoGrid minWidth must be finite and positive", func() { AutoGrid(n, rows, key, label) }, nan},
		{"Responsive minWidth must be finite and positive", func() { Responsive(n, rows, key, label) }, nan},
		{"Ratio weights must be finite and non-negative", func() { Ratio(weights, []string{"a", "b"}, key, label) },
			func() { weights.Set([]float32{1, -1}) }},
		{"Ratio needs one weight per item", func() { Ratio(weights, []string{"a", "b"}, key, label) },
			func() { weights.Set([]float32{1}) }},
		{"Cluster align must be Start, Center or End", func() { Cluster(align, rows, key, label) }, func() { align.Set(s.Stretch) }},
		{"Rail needs items and an active index in range", func() {
			Rail([]RailItem{{ID: "a", Icon: "house", Label: "A"}}, active)
		}, func() { active.Set("gone") }},
		{"Columns needs an item", func() { Columns(rows, key, label) }, func() { rows.Set(nil) }},
		{"Layers needs a layer", func() { Layers(rows, key, label) }, func() { rows.Set(nil) }},
		{"Layers duplicate key a (keys must be unique)", func() { Layers(rows, key, label) }, twins},
		{"AutoGrid duplicate key a (keys must be unique)", func() { AutoGrid(10, rows, key, label) }, twins},
		{"Cluster duplicate key a (keys must be unique)", func() { Cluster(s.Start, rows, key, label) }, twins},
		{"Columns duplicate key a (keys must be unique)", func() { Columns(rows, key, label) }, twins},
		{"Masonry duplicate key a (keys must be unique)", func() { Masonry(columns.Get, rows, key, label) }, twins},
		{"Tiles duplicate key a (keys must be unique)", func() { Tiles(10, rows, key, label) }, twins},
		{"Responsive duplicate key a (keys must be unique)", func() { Responsive(10, rows, key, label) }, twins},
		{"Board duplicate key a (keys must be unique)", func() { Board(rows, key, label) }, twins},
		{"Ladder duplicate key a (keys must be unique)", func() { Ladder(rows, key, label) }, twins},
		{"Grouped duplicate key a (keys must be unique)", func() { Grouped(rows, key, label) }, twins},
	} {
		n.Set(1)
		columns.Set(2)
		side.Set(DockLeft)
		align.Set(s.Start)
		active.Set("a")
		rows.Set([]string{"a", "b"})
		weights.Set([]float32{1, 1})
		tt := ui.NewTester(tc.view, 300, 200)
		uitest.Panics(t, "layout: "+tc.want, func() {
			tc.set()
			tt.Frame()
		})
		tt.Close()
	}
}

func TestLayersFollowTheirList(t *testing.T) {
	layers := ui.NewSignalFunc([]string{"Back", "Front"}, slices.Equal)
	var root ui.Element
	tt := uitest.Open(t, func() {
		root = Layers(layers, same[string], func(v string) {
			h := float32(40)
			if v == "Front" {
				h = 60
			}
			ui.Box().Label(v).Style(s.Size(100, s.Length(h)))
		})
	}, 300, 200)
	tt.Advance(time2s)
	if h := root.LayoutBounds().H; h != 40 {
		t.Errorf("height %v, want the first layer's 40", h)
	}
	layers.Set([]string{"Front"})
	tt.Frame()
	tt.Advance(time2s)
	if h := root.LayoutBounds().H; tt.HasText("Back") || h != 60 {
		t.Errorf("height %v, want the 60 of the layer left", h)
	}
}

func TestLadderFollowsItsRows(t *testing.T) {
	rows := ui.NewSignalFunc([]string{"One", "Two"}, slices.Equal)
	tt := uitest.Open(t, func() { Ladder(rows, same[string], label) }, 300, 200)
	tt.Advance(time2s)
	rows.Set([]string{"Zero", "One", "Two"})
	tt.Frame()
	tt.Advance(time2s)
	zero, one, two := uitest.Find(t, tt, "Zero"), uitest.Find(t, tt, "One"), uitest.Find(t, tt, "Two")
	if zero.X+zero.W >= one.X || two.X+two.W >= one.X || !(zero.Y < one.Y && one.Y < two.Y) {
		t.Errorf("rows did not alternate: %v %v %v", zero, one, two)
	}
}
