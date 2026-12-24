package project

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestEpic(t *testing.T) {
	tt := open(t, func() { Epic("Epic", halfEpic(), EpicOptions{}) }, 500, 220)
	has(t, tt, "1 of 2 done")
}

func TestDependencies(t *testing.T) {
	opened := ui.NewSignal("")
	tt := open(t, func() {
		Dependencies([]Link{{Key: "ATL-1", Title: "Auth"}}, []Link{{Key: "ATL-2", Title: "Billing"}}, opened, DependenciesOptions{})
	}, 500, 220)
	before := uitest.Baseline()
	click(t, tt, "ATL-1")
	if opened.Peek() != "ATL-1" {
		t.Errorf("opened %q", opened.Peek())
	}
	uitest.Cues(t, before, sound.Open)
}

func TestWatchers(t *testing.T) {
	watching := ui.NewSignal(false)
	tt := open(t, func() { Watchers([]Person{{ID: "a", Name: "Ana"}}, watching, WatchersOptions{}) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "Watch")
	if !watching.Peek() {
		t.Error("not watching")
	}
	uitest.Cues(t, before, sound.Toggle)
}

func TestWorkload(t *testing.T) {
	tt := open(t, func() { Workload([]WorkloadPerson{{ID: "a", Name: "Ana", Load: 0.8}}, WorkloadOptions{}) }, 500, 180)
	has(t, tt, "Ana", "80%")
}

func TestProjectCard(t *testing.T) {
	tt := open(t, func() { ProjectCard("Crychic", []Person{{ID: "a", Name: "Ana"}}, 0.5, ProjectCardOptions{}) }, 500, 220)
	has(t, tt, "Crychic", "1 member")
}

func TestProjectHeader(t *testing.T) {
	tab := ui.NewSignal("tasks")
	tt := open(t, func() {
		ProjectHeader("Crychic", tab, []ProjectTab{{ID: "tasks", Label: "Tasks"}, {ID: "docs", Label: "Docs"}}, ProjectHeaderOptions{})
	}, 500, 220)
	before := uitest.Baseline()
	click(t, tt, "Docs")
	if tab.Peek() != "docs" {
		t.Errorf("tab %q", tab.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestChecklist(t *testing.T) {
	items := list(ChecklistItem{ID: "a", Title: "One"})
	tt := open(t, func() { Checklist(items, ChecklistOptions{}) }, 500, 250)
	before := uitest.Baseline()
	click(t, tt, "Toggle One")
	click(t, tt, "Add item")
	if now := items.Peek(); !now[0].Done || len(now) != 2 {
		t.Errorf("items %v", now)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Pop)
}

func TestRetro(t *testing.T) {
	columns := list(RetroColumn{ID: "w", Title: "Went well"})
	tt := open(t, func() { Retro(columns, RetroOptions{}) }, 500, 250)
	before := uitest.Baseline()
	click(t, tt, "Add card")
	if len(columns.Peek()[0].Cards) != 1 {
		t.Errorf("cards %v", columns.Peek()[0].Cards)
	}
	uitest.Cues(t, before, sound.Pop)
}

func TestVote(t *testing.T) {
	votes := list(0)
	tt := open(t, func() { Vote([]VoteCard{{ID: "i", Text: "Idea"}}, votes, VoteOptions{}) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "Vote for Idea")
	if votes.Peek()[0] != 1 {
		t.Errorf("votes %v", votes.Peek())
	}
	uitest.Cues(t, before, sound.Pop)
}

func TestStandUp(t *testing.T) {
	people := []StandUpPerson{{ID: "a", Name: "Ana", Yesterday: "Review", Today: "Build", Blockers: "None"}}
	tt := open(t, func() { StandUp(people, StandUpOptions{}) }, 500, 220)
	has(t, tt, "Ana", "Build")
}

func TestDocCard(t *testing.T) {
	tt := open(t, func() { DocCard("Spec", "2m ago", DocCardOptions{}) }, 500, 180)
	has(t, tt, "Spec", "Edited 2m ago")
}

func TestWhiteboard(t *testing.T) {
	notes := list(StickyNote{ID: "n1", Text: "Idea", X: 0.1, Y: 0.1})
	tt := open(t, func() { Whiteboard(notes) }, 600, 400)
	before := uitest.Baseline()
	at := center(uitest.Find(t, tt, "Idea"))
	drag(tt, at, ui.Point{X: at.X + 40, Y: at.Y + 20})
	if n := notes.Peek()[0]; n.X <= 0.1 || n.Y <= 0.1 {
		t.Errorf("note did not move: %+v", n)
	}
	// The note goes exactly as far as the pointer.
	if to := center(uitest.Find(t, tt, "Idea")); to.X-at.X < 39 || to.X-at.X > 41 || to.Y-at.Y < 19 || to.Y-at.Y > 21 {
		t.Errorf("note went from %v to %v, not 40 by 20", at, to)
	}
	uitest.Cues(t, before, sound.Drop)
}

func TestMindMap(t *testing.T) {
	added := ui.NewSignal(-1)
	tt := open(t, func() { MindMap("Center", []Branch{{ID: "b", Name: "Branch"}}, added, MindMapOptions{}) }, 500, 450)
	before := uitest.Baseline()
	click(t, tt, "Add branch")
	if added.Peek() != 1 {
		t.Errorf("added %d", added.Peek())
	}
	uitest.Cues(t, before, sound.Pop)
}

func TestOKR(t *testing.T) {
	tt := open(t, func() {
		OKR("Objective", []KeyResult{{ID: "g", Title: "Grow", Current: 50, Target: 100}}, OKROptions{})
	}, 500, 220)
	has(t, tt, "Objective", "50/100")
}

func TestRisks(t *testing.T) {
	tt := open(t, func() { Risks([]Risk{{ID: "d", Title: "Delay", Likelihood: 2, Impact: 3}}, RisksOptions{}) }, 500, 180)
	has(t, tt, "Delay")
}

func TestChanges(t *testing.T) {
	tt := open(t, func() { Changes([]Change{{ID: "u", Text: "Updated", Time: "10:00"}}, ChangesOptions{}) }, 500, 180)
	has(t, tt, "Updated", "10:00")
}

func TestRelease(t *testing.T) {
	shipped := ui.NewSignal(false)
	tt := open(t, func() { Release("v1.0", []ReleaseItem{{ID: "f", Text: "Feature"}}, shipped, ReleaseOptions{}) }, 500, 220)
	before := uitest.Baseline()
	click(t, tt, "Ship")
	if !shipped.Peek() {
		t.Error("release not shipped")
	}
	uitest.Cues(t, before, sound.Success)
}

func TestTeamLoad(t *testing.T) {
	weeks := []TeamWeek{{ID: "a", Person: "Ana", Loads: []float64{0.5, 0.6, 0.7, 0.8}}}
	tt := open(t, func() { TeamLoad(weeks, TeamLoadOptions{}) }, 500, 220)
	has(t, tt, "Ana", "80%")
}

func TestTemplates(t *testing.T) {
	selected := ui.NewSignal("")
	tt := open(t, func() { Templates([]Template{{ID: "k", Title: "Kanban", Description: "Board"}}, selected) }, 500, 220)
	before := uitest.Baseline()
	click(t, tt, "Kanban")
	if selected.Peek() != "k" {
		t.Errorf("selected %q", selected.Peek())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestQuickAdd(t *testing.T) {
	title, due, created := quickAdd("tomorrow")
	tt := open(t, func() { QuickAdd(title, due, created, QuickAddOptions{}) }, 500, 180)
	before := uitest.Baseline()
	click(t, tt, "Add")
	if at := due.Peek(); !created.Peek() || at.IsZero() || at.Day() != epoch.Add(10*time.Second).AddDate(0, 0, 1).Day() {
		t.Errorf("created %v due %v", created.Peek(), at)
	}
	uitest.Cues(t, before, sound.Pop)
}
