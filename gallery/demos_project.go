package gallery

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/project"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var projectEntries = []Entry{
	{ID: 1121, Name: "Board", Category: "project", Summary: "Kanban columns with counts and add; cards drag; cue Drop.", Demo: demoProjectBoard},
	{ID: 1122, Name: "TaskCard", Category: "project", Summary: "Title, labels, assignee, due; lifts.", Demo: demoTaskCard},
	{ID: 1123, Name: "TaskRow", Category: "project", Summary: "Check, title, due, assignee; check strikes title; cue Toggle.", Demo: demoTaskRow},
	{ID: 1124, Name: "Subtasks", Category: "project", Summary: "Checklist with done count bar; cue Toggle.", Demo: demoSubtasks},
	{ID: 1125, Name: "Priority", Category: "project", Summary: "Urgent to low picker with icons; cue Select.", Demo: demoPriority},
	{ID: 1126, Name: "Status", Category: "project", Summary: "Status picker with colored dots; cue Select.", Demo: demoStatus},
	{ID: 1127, Name: "Assignee", Category: "project", Summary: "Person picker with avatars; cue Select.", Demo: demoAssignee},
	{ID: 1128, Name: "Labels", Category: "project", Summary: "Colored label picker; cue Toggle.", Demo: demoLabels},
	{ID: 1129, Name: "Estimate", Category: "project", Summary: "Story points chips; cue Select.", Demo: demoEstimate},
	{ID: 1130, Name: "SprintHeader", Category: "project", Summary: "Sprint name, dates, days left.", Demo: demoSprintHeader},
	{ID: 1131, Name: "Burndown", Category: "project", Summary: "Remaining against ideal line.", Demo: demoBurndown},
	{ID: 1132, Name: "Velocity", Category: "project", Summary: "Points per sprint bars.", Demo: demoVelocity},
	{ID: 1133, Name: "Timeline", Category: "project", Summary: "Gantt bars by task; drag resizes; cue Tick.", Demo: demoProjectTimeline},
	{ID: 1134, Name: "Roadmap", Category: "project", Summary: "Quarters with initiatives.", Demo: demoRoadmap},
	{ID: 1135, Name: "Milestone", Category: "project", Summary: "Diamond with date and progress.", Demo: demoMilestone},
	{ID: 1136, Name: "IssueCard", Category: "project", Summary: "Key, title, type icon, priority.", Demo: demoIssueCard},
	{ID: 1137, Name: "IssueHeader", Category: "project", Summary: "Key, title, status and actions.", Demo: demoIssueHeader},
	{ID: 1138, Name: "Comments", Category: "project", Summary: "Thread with composer; cue Send.", Demo: demoComments},
	{ID: 1139, Name: "TimeTracker", Category: "project", Summary: "Start and stop with total; cue Toggle.", Demo: demoTimeTracker},
	{ID: 1140, Name: "Backlog", Category: "project", Summary: "Ordered issues dragged; cue Drop.", Demo: demoBacklog},
}

func init() { register(projectEntries...) }

// projectWide lays a project demo out n DIP wide.
func projectWide(n float32, view func()) { ui.Column().Style(s.Width(n)).Children(view) }

func demoProjectTask() project.Task {
	return project.Task{ID: "ATL-142", Title: "Offline sync for saved trips", Assignee: "Maya Chen", Due: "Oct 30", Labels: []string{"Mobile", "Sync"}}
}

func demoProjectIssues() []project.Issue {
	return []project.Issue{
		{Key: "ATL-142", Title: "Offline sync for saved trips", Type: "Story", Priority: project.High, Points: 8, Assignee: "Maya Chen"},
		{Key: "ATL-151", Title: "Crash when opening a shared map link", Type: "Bug", Priority: project.Urgent, Points: 3, Assignee: "Daniel Okafor"},
		{Key: "ATL-147", Title: "Dark mode for the trip planner", Type: "Story", Priority: project.Medium, Points: 5, Assignee: "Priya Nair"},
		{Key: "ATL-139", Title: "Migrate push tokens to the new service", Type: "Task", Priority: project.Medium, Points: 3},
		{Key: "ATL-160", Title: "Trip sharing and invites", Type: "Epic", Priority: project.Low, Points: 13, Assignee: "Lucas Martin"},
	}
}

func demoProjectBoard(log func(string)) {
	lanes := ui.NewSignalFunc([]project.Lane{
		{ID: "todo", Title: "To do", Cards: []project.Task{
			{ID: "ATL-147", Title: "Dark mode for the trip planner", Assignee: "Priya Nair", Labels: []string{"Design"}},
			{ID: "ATL-139", Title: "Migrate push tokens", Due: "Nov 2", Labels: []string{"Backend"}},
		}},
		{ID: "doing", Title: "In progress", Cards: []project.Task{demoProjectTask()}},
		{ID: "done", Title: "Done", Cards: []project.Task{{ID: "ATL-128", Title: "New onboarding screens", Assignee: "Sofia Rossi", Labels: []string{"Design"}, Done: true}}},
	}, nil)
	projectWide(520, func() {
		project.Board(lanes, project.BoardOptions{}).OnChange(func() {
			counts := []int{}
			for _, lane := range lanes.Peek() {
				counts = append(counts, len(lane.Cards))
			}
			log(fmt.Sprint("cards ", counts))
		})
	})
}

func demoTaskCard(log func(string)) {
	projectWide(320, func() { project.TaskCard(demoProjectTask) })
}

func demoTaskRow(log func(string)) {
	done, shipped := ui.NewSignal(false), ui.NewSignal(true)
	ui.Column().Style(s.Width(440), s.Gap(4)).Children(func() {
		project.TaskRow(demoProjectTask, done).OnChange(func() { log(fmt.Sprint("done ", done.Peek())) })
		project.TaskRow(func() project.Task {
			return project.Task{ID: "ATL-128", Title: "New onboarding screens", Assignee: "Sofia Rossi", Due: "Oct 20"}
		}, shipped).OnChange(func() { log(fmt.Sprint("shipped ", shipped.Peek())) })
	})
}

func demoSubtasks(log func(string)) {
	items := ui.NewSignalFunc([]project.Subtask{{ID: "cache", Title: "Cache trips in SQLite", Done: true},
		{ID: "queue", Title: "Queue edits made offline", Done: true}, {ID: "conflicts", Title: "Resolve conflicts on reconnect"},
		{ID: "badge", Title: "Show a sync status badge"}}, nil)
	projectWide(380, func() {
		project.Subtasks(items, project.SubtasksOptions{}).OnChange(func() {
			n := 0
			for _, item := range items.Peek() {
				if item.Done {
					n++
				}
			}
			log(fmt.Sprintf("%d done", n))
		})
	})
}

func demoPriority(log func(string)) {
	level := ui.NewSignal(project.Medium)
	projectWide(400, func() {
		project.Priority(level, project.PriorityOptions{}).OnChange(func() { log(fmt.Sprint("level ", level.Peek())) })
	})
}

func demoStatus(log func(string)) {
	status := ui.NewSignal(project.Doing)
	projectWide(400, func() {
		project.Status(status, project.StatusOptions{Doing: "In progress"}).OnChange(func() { log(fmt.Sprint("status ", status.Peek())) })
	})
}

func demoAssignee(log func(string)) {
	selected := ui.NewSignal("maya")
	people := []project.Person{{ID: "maya", Name: "Maya Chen"}, {ID: "daniel", Name: "Daniel Okafor"},
		{ID: "priya", Name: "Priya Nair"}, {ID: "lucas", Name: "Lucas Martin"}}
	projectWide(320, func() {
		project.Assignee(people, selected, project.AssigneeOptions{}).OnChange(func() { log("selected " + selected.Peek()) })
	})
}

func demoLabels(log func(string)) {
	selected := ui.NewSignalFunc([]bool{true, false, true, false, false}, nil)
	labels := []project.Label{{ID: "mobile", Name: "Mobile"}, {ID: "backend", Name: "Backend"}, {ID: "sync", Name: "Sync"},
		{ID: "design", Name: "Design"}, {ID: "performance", Name: "Performance"}}
	projectWide(400, func() {
		project.Labels(labels, selected).OnChange(func() { log(fmt.Sprint(selected.Peek())) })
	})
}

func demoEstimate(log func(string)) {
	points := ui.NewSignal(3)
	projectWide(360, func() {
		project.Estimate(points, project.EstimateOptions{}).OnChange(func() { log(fmt.Sprint("points ", points.Peek())) })
	})
}

func demoSprintHeader(log func(string)) {
	day := ui.Current().Now().Truncate(24 * time.Hour)
	start, end := day.AddDate(0, 0, -3), day.AddDate(0, 0, 7)
	o := project.SprintHeaderOptions{Goal: "Ship offline trips to the beta group"}
	projectWide(400, func() { project.SprintHeader("Sprint 14 · Atlas mobile", start, end, o) })
}

func demoBurndown(log func(string)) {
	remaining := []float64{42, 40, 37, 37, 31, 26, 24, 19}
	points := make([]project.BurndownPoint, len(remaining))
	for i, v := range remaining {
		day := fmt.Sprint("D", i+1)
		points[i] = project.BurndownPoint{ID: day, Day: day, Remaining: v, Ideal: 42 - 42*float64(i)/9}
	}
	projectWide(440, func() { project.Burndown(points, project.BurndownOptions{Title: "Sprint 14 burndown"}) })
}

func demoVelocity(log func(string)) {
	sprints := []project.Sprint{{ID: "s9", Name: "S9", Points: 31}, {ID: "s10", Name: "S10", Points: 38}, {ID: "s11", Name: "S11", Points: 29},
		{ID: "s12", Name: "S12", Points: 41}, {ID: "s13", Name: "S13", Points: 36}, {ID: "s14", Name: "S14", Points: 44}}
	projectWide(420, func() { project.Velocity(sprints, project.VelocityOptions{}) })
}

func demoProjectTimeline(log func(string)) {
	tasks := ui.NewSignalFunc([]project.TimelineTask{{ID: "research", Title: "Research", Start: 0, End: 0.2},
		{ID: "design", Title: "Design", Start: 0.15, End: 0.45}, {ID: "build", Title: "Build", Start: 0.4, End: 0.8},
		{ID: "beta", Title: "Beta", Start: 0.75, End: 0.95}}, nil)
	projectWide(520, func() {
		project.Timeline(tasks, project.TimelineOptions{Ticks: []string{"Oct 5", "Oct 12", "Oct 19", "Oct 26", "Nov 2"}}).OnChange(func() {
			ends := []string{}
			for _, task := range tasks.Peek() {
				ends = append(ends, fmt.Sprintf("%.2f", task.End))
			}
			log(fmt.Sprint("ends ", ends))
		})
	})
}

func demoRoadmap(log func(string)) {
	quarters := []project.Quarter{
		{ID: "q3", Label: "Q3 2026", Items: []project.RoadmapItem{{ID: "saved", Title: "Saved trips"}, {ID: "onboarding", Title: "New onboarding"}}},
		{ID: "q4", Label: "Q4 2026", Items: []project.RoadmapItem{{ID: "offline", Title: "Offline sync"}, {ID: "dark", Title: "Dark mode"},
			{ID: "maps", Title: "Shared maps"}}},
		{ID: "q1", Label: "Q1 2027", Items: []project.RoadmapItem{{ID: "invites", Title: "Trip invites"}, {ID: "widgets", Title: "Android widgets"}}},
	}
	projectWide(520, func() {
		project.Roadmap(quarters, project.RoadmapOptions{Current: func() string { return "q4" }})
	})
}

func demoMilestone(log func(string)) {
	ui.Column().Style(s.Width(400), s.Gap(8)).Children(func() {
		project.Milestone("Public beta", "Nov 12", 0.64, project.MilestoneOptions{})
		project.Milestone("Design freeze", "Oct 16", 1, project.MilestoneOptions{})
	})
}

func demoIssueCard(log func(string)) {
	ui.Column().Style(s.Width(440), s.Gap(8)).Children(func() {
		for _, issue := range demoProjectIssues()[:3] {
			project.IssueCard(func() project.Issue { return issue }, project.IssueCardOptions{})
		}
	})
}

func demoIssueHeader(log func(string)) {
	action, issue := ui.NewSignal(project.IssueNone), demoProjectIssues()[1]
	projectWide(460, func() {
		project.IssueHeader(func() project.Issue { return issue }, func() project.TaskStatus { return project.Doing }, action,
			project.IssueHeaderOptions{Doing: "In progress"}).OnChange(func() { log(fmt.Sprint("action ", action.Peek())) })
	})
}

func demoComments(log func(string)) {
	comments := ui.NewSignalFunc([]project.Comment{
		{ID: "c1", Author: "Daniel Okafor", When: "2h ago", Text: "Repro: open a shared link while the app is cold. It crashes in MapRouter."},
		{ID: "c2", Author: "Maya Chen", When: "1h ago", Text: "Looks like the deep link fires before the store loads. I'll guard it."},
		{ID: "c3", Author: "Priya Nair", When: "20m ago", Text: "Can we also show a toast when the link has expired?"},
	}, nil)
	draft, sent := ui.NewSignal(""), 3
	projectWide(440, func() {
		project.Comments(comments, draft, project.CommentsOptions{Author: "Lucas Martin"}).OnChange(func() {
			log(fmt.Sprintf("draft %d runes", utf8.RuneCountInString(draft.Peek())))
			if n := len(comments.Peek()); n != sent {
				sent = n
				log(fmt.Sprintf("%d comments", n))
			}
		})
	})
}

func demoTimeTracker(log func(string)) {
	running, total := ui.NewSignal(false), ui.NewSignal(2*time.Hour+14*time.Minute+9*time.Second)
	projectWide(380, func() {
		project.TimeTracker(running, total, project.TimeTrackerOptions{Task: "ATL-151 · Shared link crash"}).
			OnChange(func() { log(fmt.Sprint("running ", running.Peek())) })
	})
}

func demoBacklog(log func(string)) {
	issues := ui.NewSignalFunc(demoProjectIssues(), nil)
	projectWide(520, func() {
		project.Backlog(issues, project.BacklogOptions{}).OnChange(func() {
			keys := []string{}
			for _, issue := range issues.Peek() {
				keys = append(keys, issue.Key)
			}
			log(fmt.Sprint(keys))
		})
	})
}
