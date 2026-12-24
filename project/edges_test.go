package project

import (
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	done := ui.NewSignal(false)
	tt := open(t, func() {
		c = ui.Current()
		TaskRow(testTask, done)
		Estimate(ui.NewSignal(3), EstimateOptions{})
		MindMap("Atlas", branches("Up", "Down"), ui.NewSignal(-1), MindMapOptions{})
	}, 600, 900)
	check := func(at string, want [4]float64) {
		t.Helper()
		one, two := uitest.Find(t, tt, "1"), uitest.Find(t, tt, "2")
		up, down := uitest.Find(t, tt, "Up"), uitest.Find(t, tt, "Down")
		for i, got := range []float32{uitest.Find(t, tt, "Ship UI").W, one.W, two.X - one.X, down.Y - up.Y} {
			if math.Abs(float64(got)-want[i]) > 0.01 {
				t.Errorf("at %s, size %d is %v, want %v", at, i, got, want[i])
			}
		}
	}
	check("4", [4]float64{20, 36, 42, 260})
	theme := ui.LightTheme()
	theme.Spacing = 5
	c.SetTheme(theme)
	uitest.Rests(t, tt, "another spacing")
	check("5", [4]float64{25, 45, 52.5, 325})
}

func TestRemovedUnderPress(t *testing.T) {
	edits := 0
	count := func() { edits++ }
	items := list(Subtask{ID: "a", Title: "Cache"}, Subtask{ID: "b", Title: "Queue"})
	issues := list(Issue{Key: "A-1", Title: "Alpha", Type: "Task"}, Issue{Key: "A-2", Title: "Beta", Type: "Bug"})
	lanes := list(Lane{ID: "1", Title: "Todo", Cards: []Task{{ID: "c", Title: "Card"}}}, Lane{ID: "2", Title: "Doing"})
	tt := open(t, func() {
		Subtasks(items, SubtasksOptions{}).OnChange(count)
		Backlog(issues, BacklogOptions{}).OnChange(count)
		Board(lanes, BoardOptions{}).OnChange(count)
	}, 600, 900)
	before := uitest.Baseline()
	swapUnderPress(t, tt, "Queue", func() { items.Set([]Subtask{{ID: "a", Title: "Cache"}}) })
	// gone drops what is dragged before its release.
	gone := func(name string, to ui.Point, drop func()) {
		at := center(uitest.Find(t, tt, name))
		tt.PressButton(at, 0, 1)
		tt.MoveTo(ui.Point{X: at.X + 10, Y: at.Y})
		drop()
		tt.Frame()
		tt.MoveTo(to)
		tt.ReleaseButton(to, 0)
		tt.Frame()
	}
	gone("Beta", center(uitest.Find(t, tt, "Alpha")), func() { issues.Set(issues.Peek()[:1]) })
	gone("Card", below(uitest.Find(t, tt, "Doing")), func() { lanes.Set([]Lane{{ID: "1", Title: "Todo"}, {ID: "2", Title: "Doing"}}) })
	uitest.Cues(t, before)
	if edits != 0 || len(issues.Peek()) != 1 || len(lanes.Peek()[1].Cards) != 0 {
		t.Errorf("%d edits, issues %v, lanes %v", edits, issues.Peek(), lanes.Peek())
	}
}
