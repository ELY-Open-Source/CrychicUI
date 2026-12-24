package project

import (
	"fmt"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTimeTrackerCarriesFractions(t *testing.T) {
	running, total := ui.NewSignal(false), ui.NewSignal(1500*time.Millisecond)
	tt := open(t, func() { TimeTracker(running, total, TimeTrackerOptions{}) }, 500, 200)
	click(t, tt, "Start")
	tt.Advance(1500 * time.Millisecond)
	has(t, tt, "0:00:03")
}

func TestTimelineShrinkNeverGrows(t *testing.T) {
	tasks := list(TimelineTask{ID: "s", Title: "Spike", Start: 0.1, End: 0.11})
	tt := open(t, func() { Timeline(tasks, TimelineOptions{}) }, 700, 220)
	r := uitest.Find(t, tt, "Spike")
	drag(tt, onTrack(r, 60), onTrack(r, 40))
	if tasks.Peek()[0].End > 0.11 {
		t.Errorf("a shrink grew the span to %v", tasks.Peek()[0].End)
	}
}

func TestBoardNoOpDropReportsNothing(t *testing.T) {
	lanes := list(Lane{ID: "1", Title: "To do", Cards: []Task{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}})
	changes := 0
	tt := open(t, func() { Board(lanes, BoardOptions{}).OnChange(func() { changes++ }) }, 500, 400)
	before := uitest.Baseline()
	drag(tt, center(uitest.Find(t, tt, "Alpha")), center(uitest.Find(t, tt, "Beta")))
	if changes != 0 || lanes.Peek()[0].Cards[0].ID != "a" {
		t.Errorf("%d changes, lanes %v", changes, lanes.Peek())
	}
	uitest.Cues(t, before)
}

const longLabel = "Enterprise customer onboarding and account provisioning improvements"

func TestLongLabelsStayInside(t *testing.T) {
	task := Task{ID: "a", Title: "Provisioning", Labels: []string{longLabel}}
	tt := open(t, narrow(func() { TaskCard(still(task)) }), 500, 300)
	if r := uitest.Find(t, tt, longLabel); r.X+r.W > 330 {
		t.Errorf("TaskCard label ends at %v, past 330", r.X+r.W)
	}
	tt = open(t, narrow(func() { Labels([]Label{{ID: "l", Name: longLabel}}, list(false)) }), 500, 300)
	if r := uitest.Find(t, tt, longLabel); r.X+r.W > 330 {
		t.Errorf("Labels pill ends at %v, past 330", r.X+r.W)
	}
}

// fortnight is 14 points whose days follow format.
func fortnight(format string) (points []BurndownPoint) {
	for i := range 14 {
		day := fmt.Sprintf(format, i+1)
		points = append(points, BurndownPoint{ID: day, Day: day, Remaining: float64(40 - 2*i), Ideal: float64(40 - 3*i)})
	}
	return points
}

func TestBurndownAxisFits(t *testing.T) {
	points := fortnight("Oct %02d")
	tt := open(t, narrow(func() { Burndown(points, BurndownOptions{}) }), 500, 500)
	for _, p := range points {
		if r, ok := tt.Find(p.Day); ok && r.W > 0 && (r.X < 10 || r.X+r.W > 330) {
			t.Errorf("%s at %v leaves the card", p.Day, r)
		}
	}
	has(t, tt, "Oct 14", "Oct 01")
}

func TestRoadmapCurrentAnimates(t *testing.T) {
	current := ui.NewSignal("3")
	tt := open(t, func() { Roadmap(twoQuarters(), RoadmapOptions{Current: current.Get}) }, 600, 300)
	r := uitest.Find(t, tt, "Q4")
	x, y := int(r.X)-4, int(r.Y+r.H/2)
	current.Set("4")
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	mid := tt.Image().RGBAAt(x, y)
	uitest.Settles(t, tt, "current quarter")
	if end := tt.Image().RGBAAt(x, y); mid == end {
		t.Errorf("the current quarter's fill jumped to %v", end)
	}
}

func TestBoardLongLabelStaysInCard(t *testing.T) {
	lanes := list(Lane{ID: "1", Title: "To do", Cards: []Task{{ID: "a", Title: "Provisioning", Labels: []string{longLabel}}}},
		Lane{ID: "2", Title: "Doing"}, Lane{ID: "3", Title: "Done"})
	tt := open(t, func() { ui.Column().Style(s.Width(520)).Children(func() { Board(lanes, BoardOptions{}) }) }, 700, 400)
	label, title := uitest.Find(t, tt, longLabel), uitest.Find(t, tt, "Provisioning")
	if label.W == 0 || label.X+label.W > title.X+title.W+1 {
		t.Errorf("label %v passes its card's edge %v", label, title.X+title.W)
	}
}

func TestBurndownLongLabelsStayApart(t *testing.T) {
	points := fortnight("Wednesday, Oct %02d")
	tt := open(t, narrow(func() { Burndown(points, BurndownOptions{}) }), 500, 500)
	end, seen := float32(0), 0
	for _, p := range points {
		r, ok := tt.Find(p.Day)
		if !ok || r.W == 0 {
			continue
		}
		seen++
		if r.X < 10 || r.X+r.W > 330 || r.X < end {
			t.Errorf("%s at %v leaves the card or overlaps a label ending at %v", p.Day, r, end)
		}
		end = r.X + r.W
	}
	if seen < 2 {
		t.Errorf("only %d day labels shown", seen)
	}
}

func TestSprintHeaderCountsFromDayOne(t *testing.T) {
	today := time.Date(epoch.Year(), epoch.Month(), epoch.Day(), 0, 0, 0, 0, epoch.Location())
	for _, tc := range []struct {
		start time.Time
		want  string
	}{
		{today, "Day 1 of 10"},
		{today.AddDate(0, 0, -1), "Day 2 of 10"},
		{today.AddDate(0, 0, -9), "Day 10 of 10"},
	} {
		tt := fresh(t, func() { SprintHeader("Sprint 14", tc.start, tc.start.AddDate(0, 0, 10), SprintHeaderOptions{}) }, 500, 260)
		has(t, tt, tc.want)
	}
}
