package project

import (
	"bytes"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// TestEditsReportAndOutsideSetsShow edits as a user, then sets from outside.
func TestEditsReportAndOutsideSetsShow(t *testing.T) {
	press := func(name string) func(*testing.T, *ui.Tester) {
		return func(t *testing.T, tt *ui.Tester) { click(t, tt, name) }
	}
	type step struct {
		view func() ui.Element
		edit func(*testing.T, *ui.Tester)
		set  func()
	}
	task, issue, status := ui.NewSignalFunc(testTask(), nil), ui.NewSignal(storyIssue()), ui.NewSignal(Todo)
	done, watching, shipped, running := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	lane := Lane{ID: "a", Title: "A", Cards: []Task{{ID: "t", Title: "Card"}}}
	lanes := list(lane)
	subtasks, checks := list(Subtask{ID: "1", Title: "One"}), list(ChecklistItem{ID: "1", Title: "One"})
	level, state, points := ui.NewSignal(Medium), ui.NewSignal(Todo), ui.NewSignal(3)
	person, marks := ui.NewSignal(""), list(false)
	spans, notes := list(TimelineTask{ID: "a", Title: "Task", Start: 0.1, End: 0.5}), list(StickyNote{ID: "n", Text: "Idea", X: 0.1, Y: 0.1})
	comments, draft := list[Comment](), ui.NewSignal("")
	total := ui.NewSignal(time.Duration(0))
	issues := list(Issue{Key: "A-1", Title: "Alpha", Type: "Task"}, Issue{Key: "A-2", Title: "Beta", Type: "Bug"})
	links, opened := list(Link{Key: "ATL-1", Title: "Auth"}), ui.NewSignal("")
	tab, columns, votes := ui.NewSignal("a"), list(RetroColumn{ID: "w", Title: "Well"}), list(0)
	nodes, added, template := list(branches("Maps")...), ui.NewSignal(-1), ui.NewSignal("")
	title, due, created := quickAdd("Ship")
	team := []Person{{ID: "ana", Name: "Ana"}, {ID: "kai", Name: "Kai"}}
	cases := map[string]step{
		"Board":   {func() ui.Element { return Board(lanes, BoardOptions{}) }, press("Add card"), func() { lanes.Set([]Lane{lane}) }},
		"TaskRow": {func() ui.Element { return TaskRow(task.Get, done) }, press("Ship UI"), func() { done.Set(false) }},
		"Subtasks": {func() ui.Element { return Subtasks(subtasks, SubtasksOptions{}) }, press("One"),
			func() { subtasks.Set([]Subtask{{ID: "1", Title: "One"}}) }},
		"Priority": {func() ui.Element { return Priority(level, PriorityOptions{}) }, press("Low"), func() { level.Set(High) }},
		"Status":   {func() ui.Element { return Status(state, StatusOptions{}) }, press("Done"), func() { state.Set(Doing) }},
		"Assignee": {func() ui.Element { return Assignee(team, person, AssigneeOptions{}) }, press("Kai"), func() { person.Set("ana") }},
		"Labels":   {func() ui.Element { return Labels([]Label{{ID: "u", Name: "UI"}}, marks) }, press("UI"), func() { marks.Set([]bool{false}) }},
		"Estimate": {func() ui.Element { return Estimate(points, EstimateOptions{}) }, press("5"), func() { points.Set(8) }},
		"Timeline": {func() ui.Element { return Timeline(spans, TimelineOptions{}) }, func(t *testing.T, tt *ui.Tester) {
			r := uitest.Find(t, tt, "Task")
			tt.PressButton(onTrack(r, 50), 0, 1)
			tt.MoveTo(onTrack(r, 90))
			tt.ReleaseButton(onTrack(r, 90), 0)
		}, func() { spans.Set([]TimelineTask{{ID: "a", Title: "Task", Start: 0.3, End: 0.9}}) }},
		"IssueHeader": {func() ui.Element {
			return IssueHeader(issue.Get, status.Get, ui.NewSignal(IssueClose), IssueHeaderOptions{})
		},
			press("Close"), func() { status.Set(Done) }},
		"Comments": {func() ui.Element { return Comments(comments, draft, CommentsOptions{}) }, func(t *testing.T, tt *ui.Tester) {
			click(t, tt, "Write a comment")
			tt.Type("x")
		}, func() { comments.Set([]Comment{{ID: "c", Author: "Ana", Text: "Hi"}}) }},
		"TimeTracker": {func() ui.Element { return TimeTracker(running, total, TimeTrackerOptions{}) }, press("Start"),
			func() { running.Set(false); total.Set(time.Hour) }},
		"Backlog": {func() ui.Element { return Backlog(issues, BacklogOptions{}) }, func(t *testing.T, tt *ui.Tester) {
			drag(tt, center(uitest.Find(t, tt, "Beta")), center(uitest.Find(t, tt, "Alpha")))
		}, func() { swapped(issues) }},
		"Dependencies": {func() ui.Element { return Dependencies(links, []Link{}, opened, DependenciesOptions{}) }, press("ATL-1"),
			func() { links.Set([]Link{{Key: "ATL-1", Title: "Auth", Status: Done}}) }},
		"Watchers": {func() ui.Element { return Watchers(team, watching, WatchersOptions{}) }, press("Watch"), func() { watching.Set(false) }},
		"ProjectHeader": {func() ui.Element {
			return ProjectHeader("Atlas", tab, []ProjectTab{{ID: "a", Label: "Tasks"}, {ID: "b", Label: "Docs"}}, ProjectHeaderOptions{})
		}, press("Docs"), func() { tab.Set("a") }},
		"Checklist": {func() ui.Element { return Checklist(checks, ChecklistOptions{}) }, press("Toggle One"),
			func() { checks.Set([]ChecklistItem{{ID: "1", Title: "Renamed"}}) }},
		"Retro": {func() ui.Element { return Retro(columns, RetroOptions{}) }, press("Add card"), func() { columns.Set([]RetroColumn{{ID: "w", Title: "Well"}}) }},
		"Vote": {func() ui.Element { return Vote([]VoteCard{{ID: "i", Text: "Idea"}}, votes, VoteOptions{}) }, press("Vote for Idea"),
			func() { votes.Set([]int{7}) }},
		"Whiteboard": {func() ui.Element { return Whiteboard(notes) }, func(t *testing.T, tt *ui.Tester) {
			at := center(uitest.Find(t, tt, "Idea"))
			tt.PressButton(at, 0, 1)
			tt.MoveTo(ui.Point{X: at.X + 30, Y: at.Y + 20})
			tt.ReleaseButton(ui.Point{X: at.X + 30, Y: at.Y + 20}, 0)
		}, func() { notes.Set([]StickyNote{{ID: "n", Text: "Idea", X: 0.5, Y: 0.5}}) }},
		"MindMap": {func() ui.Element { return MindMap("Atlas", nodes, added, MindMapOptions{}) }, press("Add branch"),
			func() { nodes.Set(branches("Maps", "Sync")) }},
		"Release": {func() ui.Element {
			return Release("v1", []ReleaseItem{{ID: "f", Text: "Fix"}}, shipped, ReleaseOptions{})
		}, press("Ship"),
			func() { shipped.Set(false) }},
		"Templates": {func() ui.Element {
			return Templates([]Template{{ID: "k", Title: "Kanban", Description: "Lanes"}}, template)
		}, press("Kanban"),
			func() { template.Set("") }},
		"QuickAdd": {func() ui.Element { return QuickAdd(title, due, created, QuickAddOptions{}) }, press("Add"), func() { title.Set("Ship today") }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			edits := 0
			tt := open(t, func() { tc.view().OnChange(func() { edits++ }) }, 600, 500)
			tc.edit(t, tt)
			tt.Frame()
			if edits != 1 {
				t.Errorf("one edit reported %d times", edits)
			}
			tt.MoveTo(ui.Point{X: 599, Y: 499})
			tt.Advance(2 * time.Second)
			before := bytes.Clone(tt.Image().Pix)
			tc.set()
			tt.Frame()
			tt.Advance(2 * time.Second)
			if bytes.Equal(before, tt.Image().Pix) {
				t.Error("a set from outside changed nothing")
			}
			if edits != 1 {
				t.Errorf("a set from outside reported as an edit: %d", edits)
			}
		})
	}
}

// TestTwinIDsPanic holds for every list that takes IDs.
func TestTwinIDsPanic(t *testing.T) {
	sel := func() *ui.Signal[string] { return ui.NewSignal("") }
	for name, view := range map[string]func(){
		"Board":    func() { Board(list(Lane{ID: "x", Title: "A"}, Lane{ID: "x", Title: "B"}), BoardOptions{}) },
		"Subtasks": func() { Subtasks(list(Subtask{ID: "x", Title: "A"}, Subtask{ID: "x", Title: "B"}), SubtasksOptions{}) },
		"Assignee": func() { Assignee([]Person{{"x", "A"}, {"x", "B"}}, sel(), AssigneeOptions{}) },
		"Labels":   func() { Labels([]Label{{"x", "A"}, {"x", "B"}}, list(false, false)) },
		"Retro": func() {
			Retro(list(RetroColumn{ID: "x", Title: "A"}, RetroColumn{ID: "x", Title: "B"}), RetroOptions{})
		},
		"Vote":    func() { Vote([]VoteCard{{"x", "A"}, {"x", "B"}}, list(0, 0), VoteOptions{}) },
		"MindMap": func() { MindMap("M", []Branch{{"x", "A"}, {"x", "B"}}, ui.NewSignal(-1), MindMapOptions{}) },
		"ProjectHeader": func() {
			ProjectHeader("P", ui.NewSignal("x"), []ProjectTab{{"x", "A"}, {"x", "B"}}, ProjectHeaderOptions{})
		},
		"Velocity": func() { Velocity([]Sprint{{"x", "A", 1}, {"x", "B", 2}}, VelocityOptions{}) },
		"Comments": func() {
			Comments(list(Comment{ID: "x", Author: "A", Text: "a"}, Comment{ID: "x", Author: "B", Text: "b"}), sel(), CommentsOptions{})
		},
	} {
		t.Run(name, func(t *testing.T) { panics(t, "project: "+name, view) })
	}
}
