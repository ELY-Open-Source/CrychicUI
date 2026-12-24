package chart

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Screen readers hear a named button at every stop.
func TestStopsAreNamedButtons(t *testing.T) {
	runAll(t, append(markCases(), drawnCases()...), chartCase.title, func(t *testing.T, k chartCase) {
		tt := uitest.Open(t, func() { k.view(none()) }, 600, 400)
		uitest.Settles(t, tt, "chart")
		stops := 0
		for _, a := range tt.AccessAll() {
			if !a.Focusable {
				continue
			}
			stops++
			if a.Role != ui.RoleButton || a.Name == "" {
				t.Errorf("stop %q has role %v, want a named button", a.Name, a.Role)
			}
		}
		if stops == 0 {
			t.Error("no stop")
		}
	})
}

// The chart keeps its name while a point is highlighted.
func TestPlotKeepsName(t *testing.T) {
	runAll(t, drawnCases(), chartCase.title, func(t *testing.T, k chartCase) {
		tt := uitest.Open(t, func() {
			k.view(none())
			ui.Button("Next")
		}, 500, 400)
		uitest.Settles(t, tt, "chart")
		named := func(when string) {
			t.Helper()
			if _, ok := tt.AccessNamed("x"); !ok {
				t.Errorf("no chart named x %s", when)
			}
		}
		named("at rest")
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyRight)
		if _, ok := tt.AccessByRole(ui.RoleButton, k.tip); !ok {
			t.Errorf("keys do not name the point %q", k.tip)
		}
		named("on a point")
		if err := tt.Focus("Next"); err != nil {
			t.Fatal(err)
		}
		named("after the focus left")
	})
}

// A button hides its texts, so the plot describes them.
func TestPlotSaysItsWords(t *testing.T) {
	limit, notes := ui.NewSignal(6.0), followed([]Note{{At: 0, Text: "Launch"}, {At: 2, Text: "Sale"}})
	tt := uitest.Open(t, func() {
		Annotated("a", months, []Series{web}, notes, none(), AnnotatedOptions{})
		Threshold("t", months, web.Values, limit, none(), ThresholdOptions{})
	}, 500, 700)
	says := func(name, want string) {
		t.Helper()
		if a, _ := tt.AccessByRole(ui.RoleButton, name); a.Description != want {
			t.Errorf("%s says %q, want %q", name, a.Description, want)
		}
	}
	says("a", "Launch, Sale")
	says("t", "Limit 6")
	limit.Set(4)
	notes.Set([]Note{{At: 1, Text: "Move"}})
	tt.Frame()
	says("a", "Move")
	says("t", "Limit 4")
}

func TestShrinkDropsHighlight(t *testing.T) {
	names, n := []string{"Jan", "Feb", "Mar", "Apr"}, ui.NewSignal(4)
	cut := func(vs []float64) []float64 { return vs[:n.Get()] }
	labels := func() []string { return names[:n.Get()] }
	type at = *ui.Signal[int]
	runAll(t, []chartCase{
		{"Line", func(a at) ui.Element {
			return Line("x", labels, func() []Series { return []Series{{Name: "s", Values: cut([]float64{1, 4, 2, 5})}} }, a, LineOptions{})
		}, "Apr: s 5", 0},
		{"RangeBand", func(a at) ui.Element {
			return RangeBand("x", labels, func() []float64 { return cut([]float64{1, 4, 2, 5}) },
				func() []float64 { return cut([]float64{0, 3, 1, 4}) }, func() []float64 { return cut([]float64{2, 5, 3, 6}) }, a, RangeBandOptions{})
		}, "Apr: 5 (4–6)", 0},
	}, chartCase.title, func(t *testing.T, k chartCase) {
		n.Set(4)
		tt := uitest.Open(t, func() { k.view(none()) }, 500, 340)
		uitest.Settles(t, tt, "chart")
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnd)
		if !tt.HasExactText(k.tip) {
			t.Fatalf("no tip %q in %q", k.tip, tt.Texts())
		}
		for _, size := range []int{3, 4} {
			n.Set(size)
			tt.Frame()
			tt.Advance(time.Second)
			for _, text := range tt.Texts() {
				if strings.Contains(text, ": ") {
					t.Errorf("tip %q with %d points", text, size)
				}
			}
		}
	})
}

// A YearHeat is as wide as its days.
func TestYearHeatHugsItsDays(t *testing.T) {
	var root ui.Element
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(500), s.Align(s.Center)).Children(func() {
			root = YearHeat("x", time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), make([]float64, 60), none(), YearHeatOptions{})
		})
	}, 500, 300)
	uitest.Settles(t, tt, "grid")
	grid, box := uitest.Find(t, tt, "x"), root.LayoutBounds()
	if math.Abs(float64(box.W-grid.W)) > 0.5 || math.Abs(float64(grid.X+grid.W/2-250)) > 0.5 {
		t.Errorf("root %v around grid %v, want it as wide and centered", box, grid)
	}
}
