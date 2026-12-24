package project

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestBoardDropsBeforeACard(t *testing.T) {
	lanes := list(Lane{ID: "todo", Title: "To do", Cards: []Task{{ID: "a", Title: "Alpha"}}},
		Lane{ID: "doing", Title: "Doing", Cards: []Task{{ID: "b", Title: "Beta"}}})
	tt := open(t, func() { Board(lanes, BoardOptions{}) }, 700, 500)
	before := uitest.Baseline()
	drag(tt, center(uitest.Find(t, tt, "Alpha")), center(uitest.Find(t, tt, "Beta")))
	if now := lanes.Peek(); len(now[0].Cards) != 0 || len(now[1].Cards) != 2 || now[1].Cards[0].ID != "a" {
		t.Errorf("lanes %v", now)
	}
	uitest.Cues(t, before, sound.Drop)
	has(t, tt, "Drop cards here")
}

func TestBoardChecks(t *testing.T) {
	panics(t, `repeated "a"`, func() {
		Board(list(Lane{ID: "1", Title: "To do", Cards: []Task{{ID: "a", Title: "A"}, {ID: "a", Title: "B"}}}), BoardOptions{})
	})
	panics(t, `repeated "To do"`, func() { Board(list(Lane{ID: "1", Title: "To do"}, Lane{ID: "2", Title: "To do"}), BoardOptions{}) })
	lanes := list(Lane{ID: "1", Title: "To do", Cards: []Task{{ID: "new-1", Title: "Taken"}}})
	tt := open(t, func() { Board(lanes, BoardOptions{}) }, 500, 400)
	click(t, tt, "Add card")
	if got := lanes.Peek()[0].Cards[1].ID; got == "new-1" {
		t.Errorf("added card reused ID %q", got)
	}
}

func TestPickersKeepIdentityAcrossReorder(t *testing.T) {
	people, selected := list(Person{ID: "maya", Name: "Maya Chen"}, Person{ID: "kai", Name: "Kai Moreno"}), ui.NewSignal("")
	tt := open(t, func() { Assignee(people, selected, AssigneeOptions{}) }, 500, 300)
	swapUnderPress(t, tt, "Maya Chen", func() { swapped(people) })
	if selected.Peek() != "" {
		t.Error("Assignee picked the person that slid in")
	}
	labels, on := list(Label{ID: "m", Name: "Mobile"}, Label{ID: "b", Name: "Backend"}), list(false, false)
	tt = open(t, func() { Labels(labels, on) }, 500, 200)
	swapUnderPress(t, tt, "Mobile", func() { swapped(labels) })
	if slices.Contains(on.Peek(), true) {
		t.Errorf("Labels toggled a moved label: %v", on.Peek())
	}
	items := list(Subtask{ID: "c", Title: "Cache"}, Subtask{ID: "q", Title: "Queue"})
	tt = open(t, func() { Subtasks(items, SubtasksOptions{}) }, 500, 300)
	swapUnderPress(t, tt, "Cache", func() { swapped(items) })
	if now := items.Peek(); now[0].Done || now[1].Done {
		t.Errorf("Subtasks toggled a moved item: %v", now)
	}
}

func TestPickerChecks(t *testing.T) {
	panics(t, `repeated "Ana"`, func() {
		Assignee([]Person{{ID: "1", Name: "Ana"}, {ID: "2", Name: "Ana"}}, ui.NewSignal(""), AssigneeOptions{})
	})
	panics(t, "needs people and selection", func() { Assignee([]Person{{ID: "1", Name: "Ana"}}, ui.NewSignal("gone"), AssigneeOptions{}) })
	panics(t, "option 3", func() { Estimate(ui.NewSignal(0), EstimateOptions{Points: []int{3, 3}}) })
	panics(t, `repeated "A"`, func() { Subtasks(list(Subtask{ID: "1", Title: "A"}, Subtask{ID: "2", Title: "A"}), SubtasksOptions{}) })
}

func TestSprintHeaderStates(t *testing.T) {
	now := epoch
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	far := time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC)
	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		start, end time.Time
		want       string
	}{
		{now.Add(-9 * 24 * time.Hour), midnight.Add(-time.Second), "Ends today"},
		{now.Add(-9 * 24 * time.Hour), midnight.Add(time.Hour), "1 day left"},
		{now.Add(-10 * 24 * time.Hour), now.Add(-time.Hour), "Ended"},
		{now, far, fmt.Sprintf("%d days left", (far.Unix()-today.Unix())/86400)},
	} {
		tt := fresh(t, func() { SprintHeader("Sprint 14", tc.start, tc.end, SprintHeaderOptions{}) }, 500, 260)
		has(t, tt, tc.want)
	}
}

func TestChartTotals(t *testing.T) {
	points := []BurndownPoint{{ID: "1", Day: "D1", Remaining: 10, Ideal: 10}, {ID: "2", Day: "D2", Remaining: 2.5, Ideal: 5}}
	has(t, fresh(t, func() { Burndown(points, BurndownOptions{}) }, 500, 400), "2.5 pts left")
	sprints := []Sprint{{ID: "1", Name: "S1", Points: 30}, {ID: "2", Name: "S2", Points: 41}}
	has(t, fresh(t, func() { Velocity(sprints, VelocityOptions{}) }, 500, 400), "Avg 36 pts")
}

func TestTimelineKeepsIdentityAcrossReorder(t *testing.T) {
	tasks := list(TimelineTask{ID: "r", Title: "Research", Start: 0, End: 0.2}, TimelineTask{ID: "d", Title: "Design", Start: 0.2, End: 0.4})
	tt := open(t, func() { Timeline(tasks, TimelineOptions{}) }, 700, 300)
	r := uitest.Find(t, tt, "Research")
	tt.PressButton(onTrack(r, 50), 0, 1)
	swapped(tasks)
	tt.Frame()
	tt.MoveTo(onTrack(r, 150))
	tt.ReleaseButton(onTrack(r, 150), 0)
	tt.Frame()
	if now := tasks.Peek(); now[0].End != 0.4 || now[1].End <= 0.2 {
		t.Errorf("drag resized the wrong task: %v", now)
	}
	panics(t, `repeated "Beta"`, func() {
		Timeline(list(TimelineTask{ID: "1", Title: "Beta", Start: 0, End: 0.5}, TimelineTask{ID: "2", Title: "Beta", Start: 0.5, End: 1}), TimelineOptions{})
	})
}

func twoQuarters() []Quarter {
	return []Quarter{{ID: "3", Label: "Q3", Items: []RoadmapItem{{ID: "t", Title: "Trips"}}}, {ID: "4", Label: "Q4", Items: []RoadmapItem{{ID: "s", Title: "Sync"}}}}
}

func TestRoadmapAndMilestone(t *testing.T) {
	has(t, open(t, func() { Roadmap(twoQuarters(), RoadmapOptions{Current: still("4")}) }, 600, 300), "Now")
	tt := open(t, func() { Milestone("Beta", "Nov 12", 0.999, MilestoneOptions{}) }, 500, 200)
	has(t, tt, "99%")
	if tt.HasText("Reached") {
		t.Errorf("texts %q", tt.Texts())
	}
	has(t, open(t, func() { Milestone("Beta", "Nov 12", 1, MilestoneOptions{}) }, 500, 200), "Reached")
}

func TestIssueParts(t *testing.T) {
	bad := Issue{Key: "A-1", Title: "Crash", Type: "Bug", Points: -1}
	panics(t, `invalid issue "A-1"`, func() { IssueCard(still(bad), IssueCardOptions{}) })
	action := ui.NewSignal(IssueNone)
	issue := Issue{Key: "A-1", Title: "Crash", Type: "Bug", Priority: Urgent}
	tt := open(t, func() { IssueHeader(still(issue), still(Doing), action, IssueHeaderOptions{}) }, 600, 300)
	before := uitest.Baseline()
	click(t, tt, "Edit")
	if action.Peek() != IssueEdit {
		t.Errorf("action %v", action.Peek())
	}
	has(t, tt, "Urgent", "Doing")
	uitest.Cues(t, before, sound.Tap)
}

func TestCommentsEmptyAndEnter(t *testing.T) {
	comments, draft := list[Comment](), ui.NewSignal("")
	tt := open(t, func() { Comments(comments, draft, CommentsOptions{}) }, 500, 400)
	has(t, tt, "No comments yet")
	click(t, tt, "Write a comment")
	tt.Type("Ship it")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if now := comments.Peek(); len(now) != 1 || now[0].Text != "Ship it" || draft.Peek() != "" || tt.HasText("No comments yet") {
		t.Errorf("comments %v draft %q texts %q", now, draft.Peek(), tt.Texts())
	}
}

func TestTimeTrackerShowsLiveTotal(t *testing.T) {
	running, total := ui.NewSignal(false), ui.NewSignal(2*time.Hour+14*time.Minute+9*time.Second)
	tt := open(t, func() { TimeTracker(running, total, TimeTrackerOptions{}) }, 500, 200)
	click(t, tt, "Start")
	tt.Advance(65 * time.Second)
	has(t, tt, "2:15:14", "Running")
	big := ui.NewSignal(time.Duration(math.MaxInt64 - int64(time.Second)))
	tt = uitest.Open(t, func() { TimeTracker(ui.NewSignal(true), big, TimeTrackerOptions{}) }, 500, 200)
	tt.Advance(3 * time.Second)
	if tt.HasText("-") {
		t.Errorf("clock wrapped: %q", tt.Texts())
	}
}

func TestBacklogChecks(t *testing.T) {
	panics(t, "points overflow", func() {
		Backlog(list(Issue{Key: "A-1", Title: "One", Type: "Task", Points: math.MaxInt}, Issue{Key: "A-2", Title: "Two", Type: "Task", Points: 1}), BacklogOptions{})
	})
	panics(t, `repeated "A-1"`, func() {
		Backlog(list(Issue{Key: "A-1", Title: "One", Type: "Task"}, Issue{Key: "A-1", Title: "Two", Type: "Task"}), BacklogOptions{})
	})
	issues := list(Issue{Key: "A-1", Title: "One", Type: "Task", Points: 3}, Issue{Key: "A-2", Title: "Two", Type: "Bug", Points: 5})
	has(t, open(t, func() { Backlog(issues, BacklogOptions{}) }, 500, 300), "2 issues · 8 pts")
}
