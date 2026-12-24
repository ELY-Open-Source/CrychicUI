package gallery

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/project"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var projectEntries2 = []Entry{
	{ID: 1141, Name: "Epic", Category: "project", Summary: "Epic with child progress.", Demo: demoEpic},
	{ID: 1142, Name: "Dependencies", Category: "project", Summary: "Blocked by and blocks links.", Demo: demoDependencies},
	{ID: 1143, Name: "Watchers", Category: "project", Summary: "Watch toggle and avatars; cue Toggle.", Demo: demoWatchers},
	{ID: 1144, Name: "Workload", Category: "project", Summary: "People with load bars.", Demo: demoWorkload},
	{ID: 1145, Name: "ProjectCard", Category: "project", Summary: "Name, members, progress.", Demo: demoProjectCard},
	{ID: 1146, Name: "ProjectHeader", Category: "project", Summary: "Icon, name, tabs; cue Select.", Demo: demoProjectHeader},
	{ID: 1147, Name: "Checklist", Category: "project", Summary: "Editable checklist; cue Toggle, Pop.", Demo: demoProjectChecklist},
	{ID: 1148, Name: "Retro", Category: "project", Summary: "Went well, improve, actions columns; cue Pop.", Demo: demoRetro},
	{ID: 1149, Name: "Vote", Category: "project", Summary: "Dot votes on cards; cue Pop.", Demo: demoVote},
	{ID: 1150, Name: "StandUp", Category: "project", Summary: "Yesterday, today, blockers per person.", Demo: demoStandUp},
	{ID: 1151, Name: "DocCard", Category: "project", Summary: "Doc with icon and last edit.", Demo: demoDocCard},
	{ID: 1152, Name: "Whiteboard", Category: "project", Summary: "Sticky notes dragged on a canvas; cue Drop.", Demo: demoWhiteboard},
	{ID: 1153, Name: "MindMap", Category: "project", Summary: "Nodes branching from a center; cue Pop.", Demo: demoMindMap},
	{ID: 1154, Name: "OKR", Category: "project", Summary: "Objective with key results bars.", Demo: demoOKR},
	{ID: 1155, Name: "Risks", Category: "project", Summary: "Likelihood by impact grid.", Demo: demoRisks},
	{ID: 1156, Name: "Changes", Category: "project", Summary: "Changelog of a task.", Demo: demoChanges},
	{ID: 1157, Name: "Release", Category: "project", Summary: "Version with items and ship; cue Success.", Demo: demoRelease},
	{ID: 1158, Name: "TeamLoad", Category: "project", Summary: "Weeks by person shaded.", Demo: demoTeamLoad},
	{ID: 1159, Name: "Templates", Category: "project", Summary: "Template cards; cue Select.", Demo: demoTemplates},
	{ID: 1160, Name: "QuickAdd", Category: "project", Summary: "Enter adds a task with parsed due; cue Pop.", Demo: demoQuickAdd},
}

func init() { register(projectEntries2...) }

func projectTeam() []project.Person {
	return []project.Person{{ID: "maya", Name: "Maya Chen"}, {ID: "daniel", Name: "Daniel Okafor"}, {ID: "priya", Name: "Priya Nair"},
		{ID: "lucas", Name: "Lucas Martin"}, {ID: "sofia", Name: "Sofia Rossi"}}
}

func demoEpic(log func(string)) {
	children := []project.Task{
		{ID: "ATL-121", Title: "Cache trips in SQLite", Assignee: "Maya Chen", Done: true},
		{ID: "ATL-122", Title: "Queue edits made offline", Assignee: "Daniel Okafor", Done: true},
		{ID: "ATL-123", Title: "Resolve conflicts on reconnect", Assignee: "Priya Nair"},
		{ID: "ATL-124", Title: "Show a sync status badge", Assignee: "Lucas Martin"},
		{ID: "ATL-125", Title: "Background sync on iOS", Assignee: "Sofia Rossi"},
	}
	projectWide(440, func() {
		project.Epic("Offline mode for saved trips", children, project.EpicOptions{Key: "ATL-120 · Epic"})
	})
}

func demoDependencies(log func(string)) {
	opened := ui.NewSignal("")
	blockedBy := []project.Link{
		{Key: "ATL-151", Title: "Crash when opening a shared map link", Status: project.Doing},
		{Key: "ATL-138", Title: "Migrate push tokens", Status: project.Done},
	}
	blocks := []project.Link{
		{Key: "ATL-160", Title: "Public beta release", Status: project.Todo},
		{Key: "ATL-163", Title: "App Store screenshots", Status: project.Todo},
	}
	projectWide(420, func() {
		project.Dependencies(blockedBy, blocks, opened, project.DependenciesOptions{}).OnChange(func() { log("opened " + opened.Peek()) })
	})
}

func demoWatchers(log func(string)) {
	watching := ui.NewSignal(false)
	projectWide(400, func() {
		project.Watchers(projectTeam()[:3], watching, project.WatchersOptions{}).OnChange(func() { log(fmt.Sprint("watching ", watching.Peek())) })
	})
}

func demoWorkload(log func(string)) {
	people := []project.WorkloadPerson{
		{ID: "maya", Name: "Maya Chen", Role: "iOS", Load: 0.72},
		{ID: "daniel", Name: "Daniel Okafor", Role: "Backend", Load: 1.15},
		{ID: "priya", Name: "Priya Nair", Role: "Design", Load: 0.9},
		{ID: "lucas", Name: "Lucas Martin", Role: "Android", Load: 0.55},
		{ID: "sofia", Name: "Sofia Rossi", Role: "QA", Load: 0.8},
	}
	projectWide(420, func() { project.Workload(people, project.WorkloadOptions{}) })
}

func demoProjectCard(log func(string)) {
	projectWide(360, func() {
		project.ProjectCard("Atlas mobile 2.0", projectTeam(), 0.64, project.ProjectCardOptions{
			Description: "Offline trips, faster maps and a new onboarding.", Due: "Nov 12"})
	})
}

func demoProjectHeader(log func(string)) {
	tab := ui.NewSignal("board")
	tabs := []project.ProjectTab{{ID: "overview", Label: "Overview"}, {ID: "board", Label: "Board"}, {ID: "timeline", Label: "Timeline"},
		{ID: "docs", Label: "Docs"}, {ID: "releases", Label: "Releases"}}
	projectWide(480, func() {
		project.ProjectHeader("Atlas mobile 2.0", tab, tabs, project.ProjectHeaderOptions{Subtitle: "Travel planner for iOS and Android"}).
			OnChange(func() { log("tab " + tab.Peek()) })
	})
}

func demoProjectChecklist(log func(string)) {
	items := ui.NewSignalFunc([]project.ChecklistItem{
		{ID: "strings", Title: "Freeze strings for translation", Done: true},
		{ID: "regression", Title: "Run the full regression suite", Done: true},
		{ID: "screens", Title: "Update App Store screenshots"},
		{ID: "notes", Title: "Write release notes"},
		{ID: "support", Title: "Brief the support team"},
	}, nil)
	projectWide(400, func() {
		project.Checklist(items, project.ChecklistOptions{Title: "Launch checklist"}).OnChange(func() {
			done := 0
			for _, item := range items.Peek() {
				if item.Done {
					done++
				}
			}
			log(fmt.Sprintf("items %d, %d done", len(items.Peek()), done))
		})
	})
}

func demoRetro(log func(string)) {
	columns := ui.NewSignalFunc([]project.RetroColumn{
		{ID: "well", Title: "Went well", Cards: []project.RetroCard{{ID: "sync", Text: "Offline sync landed a week early"},
			{ID: "reviews", Text: "Design reviews took a day, not three"}}},
		{ID: "improve", Title: "To improve", Cards: []project.RetroCard{{ID: "flaky", Text: "Flaky UI tests blocked merges twice"}}},
		{ID: "actions", Title: "Action items", Cards: []project.RetroCard{{ID: "quarantine", Text: "Quarantine flaky tests by Friday"}}},
	}, nil)
	projectWide(520, func() {
		project.Retro(columns, project.RetroOptions{}).OnChange(func() {
			counts := []int{}
			for _, column := range columns.Peek() {
				counts = append(counts, len(column.Cards))
			}
			log(fmt.Sprintf("cards %v", counts))
		})
	})
}

func demoVote(log func(string)) {
	cards := []project.VoteCard{{ID: "flaky", Text: "Fix the flaky UI tests"}, {ID: "dark", Text: "Ship dark mode first"},
		{ID: "hours", Text: "Weekly design office hours"}, {ID: "standup", Text: "Move stand-up to 9:45"}}
	votes := ui.NewSignalFunc([]int{4, 2, 1, 0}, nil)
	projectWide(420, func() {
		project.Vote(cards, votes, project.VoteOptions{Title: "Next sprint focus"}).OnChange(func() { log(fmt.Sprintf("votes %v", votes.Peek())) })
	})
}

func demoStandUp(log func(string)) {
	people := []project.StandUpPerson{
		{ID: "maya", Name: "Maya Chen", Yesterday: "Finished the SQLite trip cache", Today: "Pair with Priya on the sync badge"},
		{ID: "daniel", Name: "Daniel Okafor", Yesterday: "Reproduced the shared link crash", Today: "Guard the deep link router",
			Blockers: "Waiting on staging push certificates"},
		{ID: "priya", Name: "Priya Nair", Yesterday: "Reviewed onboarding copy", Today: "Final sync badge states"},
	}
	projectWide(440, func() { project.StandUp(people, project.StandUpOptions{}) })
}

func demoDocCard(log func(string)) {
	ui.Column().Style(s.Width(380), s.Gap(8)).Children(func() {
		project.DocCard("Offline sync design", "2h ago", project.DocCardOptions{Author: "Priya Nair",
			Preview: "How trips, edits and conflicts move between the device and the server."})
		project.DocCard("Release 2.0 runbook", "yesterday", project.DocCardOptions{Author: "Daniel Okafor", Icon: "notebook-pen"})
	})
}

func demoWhiteboard(log func(string)) {
	notes := ui.NewSignalFunc([]project.StickyNote{
		{ID: "n1", Text: "Map loads slowly on 3G", X: 0.04, Y: 0.06},
		{ID: "n2", Text: "Show trip size before download", X: 0.38, Y: 0.1},
		{ID: "n3", Text: "Sync badge confuses testers", X: 0.68, Y: 0.05},
		{ID: "n4", Text: "Offer a Wi-Fi only option", X: 0.12, Y: 0.55},
		{ID: "n5", Text: "Retry quietly, then tell me", X: 0.5, Y: 0.6},
	}, nil)
	projectWide(520, func() { project.Whiteboard(notes).OnChange(func() { log("notes moved") }) })
}

func demoMindMap(log func(string)) {
	branches := ui.NewSignalFunc([]project.Branch{{ID: "offline", Name: "Offline"}, {ID: "maps", Name: "Maps"},
		{ID: "onboarding", Name: "Onboarding"}, {ID: "sharing", Name: "Sharing"}, {ID: "widgets", Name: "Widgets"}}, nil)
	more := []project.Branch{{ID: "dark", Name: "Dark mode"}, {ID: "payments", Name: "Payments"}, {ID: "search", Name: "Search"}}
	added := ui.NewSignal(-1)
	projectWide(480, func() {
		project.MindMap("Atlas 2.0", branches, added, project.MindMapOptions{}).OnChange(func() {
			now := branches.Peek()
			branches.Set(append(now[:len(now):len(now)], more[len(now)-5]))
			log(fmt.Sprint("branches ", len(now)+1))
			added.Set(-1)
		})
	})
}

func demoOKR(log func(string)) {
	results := []project.KeyResult{
		{ID: "ship", Title: "Ship offline mode to every user", Current: 64, Target: 100},
		{ID: "rating", Title: "Reach a 4.7 App Store rating", Current: 4.5, Target: 4.7},
		{ID: "grow", Title: "Grow weekly active planners to 40,000", Current: 26500, Target: 40000},
	}
	projectWide(440, func() {
		project.OKR("Make Atlas the fastest way to plan a trip", results, project.OKROptions{Owner: "Maya Chen", Period: "Q4 2026"})
	})
}

func demoRisks(log func(string)) {
	risks := []project.Risk{
		{ID: "review", Title: "App Store review delay", Likelihood: 3, Impact: 5},
		{ID: "push", Title: "Push certificates expire", Likelihood: 2, Impact: 4},
		{ID: "tiles", Title: "Map tile costs spike", Likelihood: 3, Impact: 3},
		{ID: "leave", Title: "Designer on leave", Likelihood: 4, Impact: 2},
		{ID: "loss", Title: "Offline data loss", Likelihood: 1, Impact: 5},
	}
	projectWide(440, func() { project.Risks(risks, project.RisksOptions{}) })
}

func demoChanges(log func(string)) {
	entries := []project.Change{
		{ID: "e1", Who: "Daniel Okafor", Text: "created the issue", Time: "Oct 19"},
		{ID: "e2", Who: "Maya Chen", Text: "set priority", Time: "Oct 19", From: "Medium", To: "Urgent"},
		{ID: "e3", Who: "Daniel Okafor", Text: "moved it", Time: "Oct 21", From: "To do", To: "In progress"},
		{ID: "e4", Who: "Priya Nair", Text: "attached a screen recording", Time: "Oct 22"},
		{ID: "e5", Text: "Linked to release v2.0.0", Time: "Oct 23"},
	}
	projectWide(420, func() { project.Changes(entries, project.ChangesOptions{}) })
}

func demoRelease(log func(string)) {
	shipped := ui.NewSignal(false)
	items := []project.ReleaseItem{
		{ID: "offline", Kind: project.ReleaseAdded, Text: "Offline mode for saved trips"},
		{ID: "dark", Kind: project.ReleaseAdded, Text: "Dark mode across every screen"},
		{ID: "crash", Kind: project.ReleaseFixed, Text: "Crash when opening a shared map link"},
		{ID: "tiles", Kind: project.ReleaseChanged, Text: "Faster map tiles on slow networks"},
	}
	projectWide(420, func() {
		project.Release("v2.0.0", items, shipped, project.ReleaseOptions{Date: "Planned for Nov 12"}).OnChange(func() { log("shipped") })
	})
}

func demoTeamLoad(log func(string)) {
	weeks := []project.TeamWeek{
		{ID: "maya", Person: "Maya Chen", Loads: []float64{0.7, 0.85, 0.9, 0.6}},
		{ID: "daniel", Person: "Daniel Okafor", Loads: []float64{1.1, 1.2, 0.95, 0.8}},
		{ID: "priya", Person: "Priya Nair", Loads: []float64{0.9, 0.6, 0.5, 0.4}},
		{ID: "lucas", Person: "Lucas Martin", Loads: []float64{0.5, 0.7, 1.05, 0.9}},
		{ID: "sofia", Person: "Sofia Rossi", Loads: []float64{0.6, 0.8, 0.9, 1}},
	}
	projectWide(480, func() {
		project.TeamLoad(weeks, project.TeamLoadOptions{Weeks: []string{"Oct 26", "Nov 2", "Nov 9", "Nov 16"}})
	})
}

func demoTemplates(log func(string)) {
	selected := ui.NewSignal("kanban")
	templates := []project.Template{
		{ID: "kanban", Title: "Kanban board", Description: "To do, doing, done lanes for steady work.", Icon: "kanban"},
		{ID: "sprint", Title: "Sprint planning", Description: "Two-week sprints with a backlog and burndown.", Icon: "zap"},
		{ID: "launch", Title: "Product launch", Description: "Checklist, risks and a release plan.", Icon: "rocket"},
		{ID: "triage", Title: "Bug triage", Description: "Sort incoming bugs by priority and owner.", Icon: "bug"},
	}
	projectWide(460, func() {
		project.Templates(templates, selected).OnChange(func() { log("selected " + selected.Peek()) })
	})
}

func demoQuickAdd(log func(string)) {
	title, created, due := ui.NewSignal("Write release notes tomorrow"), ui.NewSignal(false), ui.NewSignal(time.Time{})
	projectWide(440, func() {
		project.QuickAdd(title, due, created, project.QuickAddOptions{}).OnChange(func() {
			log(fmt.Sprint("draft ", utf8.RuneCountInString(title.Peek()), " runes"))
			if created.Peek() {
				log("created " + due.Peek().Format("2006-01-02"))
				title.Set("")
				created.Set(false)
			}
		})
	})
}
