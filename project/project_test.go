package project

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestBoard(t *testing.T) {
	lanes := list(Lane{ID: "todo", Title: "Todo", Cards: []Task{{ID: "t1", Title: "Task"}}}, Lane{ID: "doing", Title: "Doing"})
	tt := open(t, func() { Board(lanes, BoardOptions{}) }, 700, 400)
	before := uitest.Baseline()
	click(t, tt, "Add card")
	if len(lanes.Peek()[0].Cards) != 2 {
		t.Errorf("cards %v", lanes.Peek()[0].Cards)
	}
	drag(tt, center(uitest.Find(t, tt, "Task")), below(uitest.Find(t, tt, "Doing")))
	if now := lanes.Peek(); len(now[0].Cards) != 1 || len(now[1].Cards) != 1 || now[1].Cards[0].ID != "t1" {
		t.Errorf("lanes %v", now)
	}
	uitest.Cues(t, before, sound.Pop, sound.Drop)
}

func TestTaskCard(t *testing.T) {
	tt := open(t, func() { TaskCard(testTask) }, 500, 220)
	has(t, tt, "Ship UI", "Friday")
}

func TestTaskRow(t *testing.T) {
	done := ui.NewSignal(false)
	tt := open(t, func() { TaskRow(testTask, done) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "Ship UI")
	if !done.Peek() {
		t.Error("task not checked")
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestSubtasks(t *testing.T) {
	items := list(Subtask{ID: "1", Title: "One"})
	tt := open(t, func() { Subtasks(items, SubtasksOptions{}) }, 500, 220)
	before := uitest.Baseline()
	click(t, tt, "One")
	if !items.Peek()[0].Done {
		t.Errorf("items %v", items.Peek())
	}
	has(t, tt, "1 of 1")
	uitest.Cues(t, before, sound.Toggle)
}

func TestPriority(t *testing.T) {
	level := ui.NewSignal(Medium)
	tt := open(t, func() { Priority(level, PriorityOptions{}) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "Urgent")
	if level.Peek() != Urgent {
		t.Errorf("level %v", level.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestStatus(t *testing.T) {
	status := ui.NewSignal(Todo)
	tt := open(t, func() { Status(status, StatusOptions{}) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "Done")
	if status.Peek() != Done {
		t.Errorf("status %v", status.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestAssignee(t *testing.T) {
	selected := ui.NewSignal("")
	team := []Person{{ID: "ana", Name: "Ana Lima"}, {ID: "kai", Name: "Kai Moreno"}}
	tt := open(t, func() { Assignee(team, selected, AssigneeOptions{}) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "Kai Moreno")
	if selected.Peek() != "kai" {
		t.Errorf("selected %q", selected.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestLabels(t *testing.T) {
	selected := list(false)
	tt := open(t, func() { Labels([]Label{{ID: "ui", Name: "UI"}}, selected) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "UI")
	if !selected.Peek()[0] {
		t.Errorf("selected %v", selected.Peek())
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestEstimate(t *testing.T) {
	points := ui.NewSignal(3)
	tt := open(t, func() { Estimate(points, EstimateOptions{}) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "5")
	if points.Peek() != 5 {
		t.Errorf("points %d", points.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestSprintHeader(t *testing.T) {
	tt := open(t, func() { SprintHeader("Sprint 1", epoch, epoch.AddDate(0, 0, 10), SprintHeaderOptions{}) }, 500, 180)
	has(t, tt, "Sprint 1", "10 days left")
}

func TestBurndown(t *testing.T) {
	points := []BurndownPoint{{ID: "1", Day: "Mon", Remaining: 10, Ideal: 10}, {ID: "2", Day: "Tue", Remaining: 5, Ideal: 5}}
	open(t, func() { Burndown(points, BurndownOptions{}) }, 500, 250)
}

func TestVelocity(t *testing.T) {
	tt := open(t, func() { Velocity([]Sprint{{ID: "1", Name: "S1", Points: 20}}, VelocityOptions{}) }, 500, 180)
	has(t, tt, "S1", "20")
}

// onTrack is a spot x right of a task's title.
func onTrack(r ui.Rect, x float32) ui.Point { return ui.Point{X: r.X + r.W + x, Y: r.Y + r.H/2} }

func TestTimeline(t *testing.T) {
	tasks := list(TimelineTask{ID: "a", Title: "Task", Start: 0.1, End: 0.5})
	tt := open(t, func() { Timeline(tasks, TimelineOptions{}) }, 700, 220)
	r := uitest.Find(t, tt, "Task")
	before := uitest.Baseline()
	drag(tt, onTrack(r, 50), onTrack(r, 150))
	if tasks.Peek()[0].End <= 0.5 {
		t.Errorf("end %v", tasks.Peek()[0].End)
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestRoadmap(t *testing.T) {
	quarters := []Quarter{{ID: "q1", Label: "Q1", Items: []RoadmapItem{{ID: "ui", Title: "UI refresh"}}}}
	tt := open(t, func() { Roadmap(quarters, RoadmapOptions{}) }, 500, 220)
	has(t, tt, "Q1", "UI refresh")
}

func TestMilestone(t *testing.T) {
	tt := open(t, func() { Milestone("Launch", "Nov 1", 0.5, MilestoneOptions{}) }, 500, 180)
	has(t, tt, "Launch", "Due Nov 1")
}

func storyIssue() Issue { return Issue{Key: "UI-1", Title: "Ship UI", Type: "Story", Priority: High} }

func TestIssueCard(t *testing.T) {
	tt := open(t, func() { IssueCard(storyIssue, IssueCardOptions{}) }, 500, 180)
	has(t, tt, "UI-1", "Story")
}

func TestIssueHeader(t *testing.T) {
	action := ui.NewSignal(IssueNone)
	tt := open(t, func() { IssueHeader(storyIssue, still(Todo), action, IssueHeaderOptions{}) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "Close")
	if action.Peek() != IssueClose {
		t.Errorf("action %v", action.Peek())
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestComments(t *testing.T) {
	comments, draft := list[Comment](), ui.NewSignal("")
	tt := open(t, func() { Comments(comments, draft, CommentsOptions{}) }, 500, 300)
	click(t, tt, "Write a comment")
	tt.Type("Looks good")
	before := uitest.Baseline()
	click(t, tt, "Send")
	if len(comments.Peek()) != 1 || draft.Peek() != "" {
		t.Errorf("comments %v draft %q", comments.Peek(), draft.Peek())
	}
	uitest.Cues(t, before, sound.Send)
}

func TestTimeTracker(t *testing.T) {
	running, total := ui.NewSignal(false), ui.NewSignal(time.Duration(0))
	tt := open(t, func() { TimeTracker(running, total, TimeTrackerOptions{}) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "Start")
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Stop")
	if running.Peek() || total.Peek() <= 0 {
		t.Errorf("running %v total %v", running.Peek(), total.Peek())
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
}

func TestBacklog(t *testing.T) {
	issues := list(Issue{Key: "A-1", Title: "Alpha", Type: "Task"}, Issue{Key: "A-2", Title: "Beta", Type: "Bug"})
	tt := open(t, func() { Backlog(issues, BacklogOptions{}) }, 500, 300)
	before := uitest.Baseline()
	drag(tt, center(uitest.Find(t, tt, "Beta")), center(uitest.Find(t, tt, "Alpha")))
	if issues.Peek()[0].Title != "Beta" {
		t.Errorf("issues %v", issues.Peek())
	}
	uitest.Cues(t, before, sound.Drop)
}
