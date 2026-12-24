package project

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestBoardSameColumnAndDuplicates(t *testing.T) {
	lanes := list(Lane{ID: "a", Title: "Todo", Cards: []Task{{ID: "f1", Title: "Fix"}}},
		Lane{ID: "b", Title: "Doing", Cards: []Task{{ID: "f2", Title: "Fix"}}}, Lane{ID: "c", Title: "Review"})
	tt := open(t, func() { Board(lanes, BoardOptions{}) }, 700, 400)
	click(t, tt, "Add card")
	click(t, tt, "Add card")
	drag(tt, center(uitest.Find(t, tt, "Fix")), below(uitest.Find(t, tt, "Todo")))
	if now := lanes.Peek(); len(now[0].Cards) != 3 || now[0].Cards[0].ID != "f1" || now[1].Cards[0].ID != "f2" {
		t.Errorf("same-column state %v", now)
	}
}

func TestBoardSourceIdentity(t *testing.T) {
	lanes := list(Lane{ID: "a", Title: "A", Cards: []Task{{ID: "a", Title: "Fix"}}},
		Lane{ID: "b", Title: "B", Cards: []Task{{ID: "b", Title: "Fix"}}}, Lane{ID: "c", Title: "C"})
	tt := open(t, func() { Board(lanes, BoardOptions{}) }, 700, 400)
	drag(tt, center(uitest.Find(t, tt, "Fix")), below(uitest.Find(t, tt, "C")))
	if now := lanes.Peek(); len(now[0].Cards) != 0 || len(now[1].Cards) != 1 || len(now[2].Cards) != 1 || now[2].Cards[0].ID != "a" {
		t.Errorf("wrong source moved: %v", now)
	}
}

func TestTimelineClickNoChange(t *testing.T) {
	tasks := list(TimelineTask{ID: "a", Title: "Task", Start: 0.1, End: 0.11})
	tt := open(t, func() { Timeline(tasks, TimelineOptions{}) }, 700, 220)
	before := uitest.Baseline()
	tt.ClickAt(center(uitest.Find(t, tt, "Task")))
	tt.Frame()
	if tasks.Peek()[0].End != 0.11 {
		t.Errorf("click resized to %v", tasks.Peek()[0].End)
	}
	uitest.Cues(t, before)
}

func TestTimeTrackerInitialRunning(t *testing.T) {
	running, total := ui.NewSignal(true), ui.NewSignal(time.Duration(0))
	tt := uitest.Open(t, uitest.Padded(func() { TimeTracker(running, total, TimeTrackerOptions{}) }), 500, 180)
	tt.Advance(2 * time.Second)
	click(t, tt, "Stop")
	if total.Peek() <= 0 || total.Peek() > 3*time.Second {
		t.Errorf("initial running total %v", total.Peek())
	}
}

func TestTimeTrackerOverflow(t *testing.T) {
	running, total := ui.NewSignal(false), ui.NewSignal(time.Duration(math.MaxInt64-1))
	tt := ui.NewTester(func() { TimeTracker(running, total, TimeTrackerOptions{}) }, 500, 180)
	tt.Advance(2 * time.Second)
	click(t, tt, "Start")
	tt.Advance(2 * time.Millisecond)
	defer func() {
		if r := recover(); r != "project: TimeTracker total overflow" {
			t.Errorf("panic %v, want the overflow", r)
		}
	}()
	tt.Click("Stop")
}

func TestAssigneeUnicode(t *testing.T) {
	tt := open(t, func() { Assignee([]Person{{ID: "z", Name: "张三"}}, ui.NewSignal(""), AssigneeOptions{}) }, 500, 180)
	shows(t, tt, "张")
}

func TestIssueCardPriority(t *testing.T) {
	issue := Issue{Key: "UI-1", Title: "Ship UI", Type: "Story", Priority: Urgent}
	tt := open(t, func() { IssueCard(still(issue), IssueCardOptions{Urgent: "Critical"}) }, 500, 180)
	has(t, tt, "Critical")
}

func TestIssueHeaderStatus(t *testing.T) {
	tt := open(t, func() {
		IssueHeader(storyIssue, still(Doing), ui.NewSignal(IssueNone), IssueHeaderOptions{Doing: "In progress"})
	}, 500, 180)
	has(t, tt, "In progress")
}

func TestTaskRowUnchecked(t *testing.T) {
	done := ui.NewSignal(false)
	tt := open(t, func() { TaskRow(testTask, done) }, 500, 180)
	r := uitest.Find(t, tt, "Ship UI")
	at := center(r)
	empty := tt.Image().RGBAAt(int(at.X), int(at.Y))
	done.Set(true)
	uitest.Settles(t, tt, "check")
	if tt.Image().RGBAAt(int(at.X), int(at.Y)) == empty {
		t.Error("the unchecked row looks checked")
	}
}

func TestBurndownRoadmapMotion(t *testing.T) {
	points := []BurndownPoint{{ID: "1", Day: "Mon", Remaining: 10, Ideal: 10}, {ID: "2", Day: "Tue", Remaining: 5, Ideal: 5}}
	if tt := fresh(t, func() { Burndown(points, BurndownOptions{}) }, 500, 250); !tt.Animating() {
		t.Error("burndown has no motion")
	}
	quarters := []Quarter{{ID: "q1", Label: "Q1", Items: []RoadmapItem{{ID: "ui", Title: "UI refresh"}}}}
	if tt := fresh(t, func() { Roadmap(quarters, RoadmapOptions{}) }, 500, 220); !tt.Animating() {
		t.Error("roadmap has no motion")
	}
}

func TestCopyOverrides(t *testing.T) {
	comments, draft := list[Comment](), ui.NewSignal("")
	tt := open(t, func() { Comments(comments, draft, CommentsOptions{Author: "Reviewer"}) }, 500, 300)
	click(t, tt, "Write a comment")
	tt.Type("Looks good")
	click(t, tt, "Send")
	if comments.Peek()[0].Author != "Reviewer" {
		t.Errorf("author %q", comments.Peek()[0].Author)
	}
	start := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	header := fresh(t, func() {
		SprintHeader("Sprint 1", start, start.AddDate(0, 0, 10), SprintHeaderOptions{DateFormat: "2006-01-02"})
	}, 500, 180)
	has(t, header, "2026-10-01", "2026-10-11")
}

func TestEstimateValidation(t *testing.T) {
	panics(t, "nonnegative points", func() { Estimate(ui.NewSignal(-3), EstimateOptions{}) })
}
