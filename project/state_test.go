package project

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestTimelineStationaryTrack(t *testing.T) {
	tasks := list(TimelineTask{ID: "a", Title: "Task", Start: 0.1, End: 0.11})
	tt := open(t, func() { Timeline(tasks, TimelineOptions{}) }, 700, 220)
	before := uitest.Baseline()
	at := onTrack(uitest.Find(t, tt, "Task"), 50)
	tt.PressButton(at, 0, 1)
	tt.ReleaseButton(at, 0)
	tt.Frame()
	if tasks.Peek()[0].End != 0.11 {
		t.Errorf("stationary press resized to %v", tasks.Peek()[0].End)
	}
	uitest.Cues(t, before)
}

func TestBoardDuplicateSourceIndex(t *testing.T) {
	lanes := list(Lane{ID: "a", Title: "A", Cards: []Task{{ID: "f1", Title: "Fix"}, {ID: "o", Title: "Other"}, {ID: "f3", Title: "Fix"}}},
		Lane{ID: "b", Title: "B"})
	tt := open(t, func() { Board(lanes, BoardOptions{}) }, 700, 400)
	first, other := uitest.Find(t, tt, "Fix"), uitest.Find(t, tt, "Other")
	third := other
	third.Y = other.Y + (other.Y - first.Y)
	drag(tt, center(third), below(uitest.Find(t, tt, "B")))
	now := lanes.Peek()
	if len(now[0].Cards) != 2 || now[0].Cards[0].ID != "f1" || now[0].Cards[1].ID != "o" || len(now[1].Cards) != 1 || now[1].Cards[0].ID != "f3" {
		t.Errorf("wrong duplicate removed: %v", now)
	}
}

func TestSprintHeaderNextChange(t *testing.T) {
	midnight := time.Date(epoch.Year(), epoch.Month(), epoch.Day()+1, 0, 0, 0, 0, epoch.Location())
	start, end := epoch.Add(-24*time.Hour), midnight.AddDate(0, 0, 1).Add(time.Hour)
	tt := fresh(t, func() { SprintHeader("Sprint 1", start, end, SprintHeaderOptions{}) }, 500, 180)
	has(t, tt, "2 days left")
	tt.Advance(midnight.Sub(epoch) + time.Minute)
	has(t, tt, "1 day left")
}

func TestTimeTrackerResume(t *testing.T) {
	running, total := ui.NewSignal(false), ui.NewSignal(time.Duration(0))
	tt := open(t, func() { TimeTracker(running, total, TimeTrackerOptions{}) }, 500, 180)
	click(t, tt, "Start")
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Stop")
	previous := total.Peek()
	tt.Advance(time.Second)
	running.Set(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Stop")
	if total.Peek() <= previous || total.Peek() > previous+time.Second {
		t.Errorf("resumed total %v previous %v", total.Peek(), previous)
	}
}
