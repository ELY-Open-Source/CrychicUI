package project

import (
	"math"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestDependenciesKeepIdentity(t *testing.T) {
	blocked, opened := list(Link{Key: "ATL-1", Title: "Auth"}, Link{Key: "ATL-2", Title: "Billing", Status: Done}), ui.NewSignal("")
	tt := open(t, func() { Dependencies(blocked, []Link(nil), opened, DependenciesOptions{}) }, 500, 400)
	shows(t, tt, "1 blocking", "None")
	swapUnderPress(t, tt, "ATL-1", func() { swapped(blocked) })
	if opened.Peek() == "ATL-2" {
		t.Error("release opened the link that slid in")
	}
	blocked.Set([]Link{{Key: "ATL-2", Title: "Billing", Status: Done}, {Key: "ATL-1", Title: "Auth", Status: Done}})
	tt.Frame()
	shows(t, tt, "Unblocked")
	panics(t, `repeated "ATL-1"`, func() {
		Dependencies([]Link{{Key: "ATL-1", Title: "A"}, {Key: "ATL-1", Title: "B"}}, []Link(nil), ui.NewSignal(""), DependenciesOptions{})
	})
}

func TestWatchersCountsYou(t *testing.T) {
	watching, team := ui.NewSignal(false), list(Person{ID: "maya", Name: "Maya Chen"})
	tt := open(t, func() { Watchers(team, watching, WatchersOptions{}) }, 500, 200)
	shows(t, tt, "1 watcher")
	click(t, tt, "Watch")
	shows(t, tt, "2 watchers")
	team.Set(nil)
	watching.Set(false)
	tt.Frame()
	shows(t, tt, "No watchers yet")
	panics(t, `repeated "You"`, func() { Watchers([]Person{{ID: "1", Name: "You"}}, ui.NewSignal(false), WatchersOptions{}) })
}

func TestWorkloadOverCapacity(t *testing.T) {
	people := list(WorkloadPerson{ID: "d", Name: "Daniel Okafor", Load: 1.15}, WorkloadPerson{ID: "m", Name: "Maya Chen", Load: 0.7})
	tt := open(t, func() { Workload(people, WorkloadOptions{}) }, 500, 300)
	shows(t, tt, "1 over capacity", "115%")
	people.Set([]WorkloadPerson{{ID: "d", Name: "Daniel Okafor", Load: 0.9}, {ID: "m", Name: "Maya Chen", Load: 0.7}})
	tt.Frame()
	shows(t, tt, "Balanced")
	panics(t, "load 2.5", func() { Workload([]WorkloadPerson{{ID: "a", Name: "A", Load: 2.5}}, WorkloadOptions{}) })
}

func TestProjectCardPercent(t *testing.T) {
	for _, tc := range []struct {
		value float64
		want  string
	}{{0.29, "29%"}, {0.999, "99%"}, {1, "100%"}} {
		tt := fresh(t, func() { ProjectCard("Atlas", []Person{{ID: "m", Name: "Maya Chen"}}, tc.value, ProjectCardOptions{}) }, 500, 260)
		shows(t, tt, tc.want, "1 member")
	}
}

func TestProjectHeaderTabsKeepIdentity(t *testing.T) {
	tab := ui.NewSignal("d")
	tabs := list(ProjectTab{ID: "o", Label: "Overview"}, ProjectTab{ID: "b", Label: "Board"}, ProjectTab{ID: "d", Label: "Docs"})
	tt := open(t, func() { ProjectHeader("Atlas", tab, tabs, ProjectHeaderOptions{}) }, 500, 260)
	swapUnderPress(t, tt, "Overview", func() { swapped(tabs) })
	if tab.Peek() == "b" {
		t.Error("release picked the tab that slid in")
	}
	panics(t, `no tab "Gone"`, func() {
		ProjectHeader("Atlas", ui.NewSignal("Gone"), []ProjectTab{{ID: "b", Label: "Board"}}, ProjectHeaderOptions{})
	})
}

func TestChecklistEmptyAndAdd(t *testing.T) {
	items := list[ChecklistItem]()
	tt := open(t, func() { Checklist(items, ChecklistOptions{}) }, 500, 300)
	shows(t, tt, "No items yet", "0 of 0")
	click(t, tt, "Add item")
	if now := items.Peek(); len(now) != 1 || now[0].Title != "New item" {
		t.Errorf("items %v", now)
	}
	click(t, tt, "Toggle New item")
	if !items.Peek()[0].Done {
		t.Errorf("items %v", items.Peek())
	}
	shows(t, tt, "1 of 1")
}

func TestRetroColumnsKeepIdentity(t *testing.T) {
	columns := list(RetroColumn{ID: "w", Title: "Went well"}, RetroColumn{ID: "i", Title: "To improve"}, RetroColumn{ID: "a", Title: "Action items"})
	tt := open(t, func() { Retro(columns, RetroOptions{}) }, 600, 300)
	swapUnderPress(t, tt, "Add card", func() { swapped(columns) })
	if len(columns.Peek()[0].Cards) != 0 {
		t.Errorf("card went to the column that slid in: %v", columns.Peek())
	}
	click(t, tt, "Add card")
	if first := columns.Peek()[0].Cards; len(first) != 1 || first[0].Text != "New card" {
		t.Errorf("columns %v", columns.Peek())
	}
	panics(t, `repeated "A"`, func() {
		Retro(list(RetroColumn{ID: "1", Title: "A"}, RetroColumn{ID: "2", Title: "A"}), RetroOptions{})
	})
}

func TestVoteIdentityAndCopy(t *testing.T) {
	cards, votes := list(VoteCard{ID: "d", Text: "Dark mode"}, VoteCard{ID: "f", Text: "Flaky tests"}), list(0, 1)
	tt := open(t, func() { Vote(cards, votes, VoteOptions{}) }, 500, 400)
	shows(t, tt, "1 vote", "Top")
	swapUnderPress(t, tt, "Vote for Dark mode", func() {
		swapped(cards)
		swapped(votes)
	})
	if votes.Peek()[0] != 1 {
		t.Errorf("vote went to the card that slid in: %v %v", cards.Peek(), votes.Peek())
	}
	panics(t, "invalid count", func() {
		Vote([]VoteCard{{ID: "a", Text: "A"}, {ID: "b", Text: "B"}}, list(math.MaxInt, 1), VoteOptions{})
	})
}

func TestStandUpStatus(t *testing.T) {
	people := []StandUpPerson{{ID: "m", Name: "Maya Chen", Yesterday: "Cache", Today: "Badge"},
		{ID: "d", Name: "Daniel Okafor", Yesterday: "Repro", Today: "Guard", Blockers: "Certificates"}}
	tt := open(t, func() { StandUp(people, StandUpOptions{}) }, 500, 600)
	shows(t, tt, "On track", "Blocked", "No blockers", "Certificates")
}

func TestDocCardAuthor(t *testing.T) {
	tt := fresh(t, func() { DocCard("Offline sync design", "2h ago", DocCardOptions{Author: "Priya Nair"}) }, 500, 200)
	shows(t, tt, "Edited 2h ago by Priya Nair")
}

func branches(names ...string) []Branch {
	all := make([]Branch, len(names))
	for i, name := range names {
		all[i] = Branch{ID: "id " + name, Name: name}
	}
	return all
}

func TestMindMapLimit(t *testing.T) {
	nine, added := branches("a", "b", "c", "d", "e", "f", "g", "h", "i"), ui.NewSignal(-1)
	panics(t, "at most 8", func() { MindMap("Atlas", nine, added, MindMapOptions{}) })
	tt := open(t, func() { MindMap("Atlas", nine[:8], added, MindMapOptions{}) }, 500, 500)
	tt.ClickAt(center(uitest.Find(t, tt, "Add branch")))
	tt.Frame()
	if added.Peek() != -1 {
		t.Errorf("full map still added: %d", added.Peek())
	}
	ui.Render(func() { MindMap("Atlas", branches("center"), added, MindMapOptions{}) }, 500, 500, 1)
}

func TestOKRScoreAndValues(t *testing.T) {
	results := list(KeyResult{ID: "h", Title: "Half", Current: 1, Target: 2}, KeyResult{ID: "d", Title: "Done", Current: 3, Target: 2})
	tt := fresh(t, func() { OKR("Ship", results, OKROptions{}) }, 500, 300)
	shows(t, tt, "75%", "3/2")
	results.Set([]KeyResult{{ID: "g", Title: "Grow", Current: 1e6, Target: 2e6}})
	tt.Frame()
	shows(t, tt, "1000000/2000000", "50%")
}

func TestRisksLevelsAndOverflow(t *testing.T) {
	risks := []Risk{{ID: "a", Title: "A", Likelihood: 3, Impact: 5}, {ID: "b", Title: "B", Likelihood: 3, Impact: 5},
		{ID: "c", Title: "C", Likelihood: 3, Impact: 5}, {ID: "d", Title: "D", Likelihood: 1, Impact: 1}, {ID: "e", Title: "E", Likelihood: 2, Impact: 3}}
	tt := fresh(t, func() { Risks(risks, RisksOptions{}) }, 500, 700)
	shows(t, tt, "+1", "High", "Medium", "Low")
	panics(t, "off the 5 by 5 grid", func() { Risks([]Risk{{ID: "x", Title: "X", Likelihood: 6, Impact: 1}}, RisksOptions{}) })
}

func TestChangesEmptyAndPairs(t *testing.T) {
	shows(t, fresh(t, func() { Changes([]Change(nil), ChangesOptions{}) }, 500, 200), "No changes yet")
	panics(t, "both or neither", func() {
		Changes([]Change{{ID: "m", Text: "moved", Time: "now", From: "To do"}}, ChangesOptions{})
	})
}

func TestReleaseShipsOnce(t *testing.T) {
	shipped, items := ui.NewSignal(false), []ReleaseItem{{ID: "c", Kind: ReleaseFixed, Text: "Crash on share"}}
	tt := open(t, func() { Release("v2.0.0", items, shipped, ReleaseOptions{}) }, 500, 400)
	shows(t, tt, "Draft", "Fixed")
	before := uitest.Baseline()
	at := center(uitest.Find(t, tt, "Ship"))
	click(t, tt, "Ship")
	tt.ClickAt(at)
	tt.Frame()
	if !shipped.Peek() || tt.HasExactText("Draft") {
		t.Errorf("shipped %v texts %q", shipped.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Success)
}

func TestTeamLoadWeeks(t *testing.T) {
	weeks := []TeamWeek{{ID: "m", Person: "Maya Chen", Loads: []float64{0.5, 1.2}}}
	shows(t, open(t, func() { TeamLoad(weeks, TeamLoadOptions{}) }, 500, 300), "W1", "W2", "120%")
	panics(t, `gives "B" 1 weeks, not 2`, func() {
		TeamLoad([]TeamWeek{{ID: "a", Person: "A", Loads: []float64{0.1, 0.2}}, {ID: "b", Person: "B", Loads: []float64{0.3}}}, TeamLoadOptions{})
	})
	panics(t, "3 week names for 2 weeks", func() { TeamLoad(weeks, TeamLoadOptions{Weeks: []string{"a", "b", "c"}}) })
}

func TestTemplatesKeepIdentity(t *testing.T) {
	templates := list(Template{ID: "k", Title: "Kanban board", Description: "Lanes"}, Template{ID: "b", Title: "Bug triage", Description: "Sort"})
	selected := ui.NewSignal("")
	tt := open(t, func() { Templates(templates, selected) }, 500, 300)
	swapUnderPress(t, tt, "Kanban board", func() { swapped(templates) })
	if selected.Peek() == "b" {
		t.Error("selected the template that slid in")
	}
}

func TestQuickAddNote(t *testing.T) {
	title, due, created := quickAdd("Write notes tomorrow")
	tt := open(t, func() { QuickAdd(title, due, created, QuickAddOptions{}) }, 500, 200)
	all := func() string { return strings.Join(tt.Texts(), "|") }
	if !strings.Contains(all(), "Due ") {
		t.Errorf("no parsed due chip: %q", tt.Texts())
	}
	click(t, tt, "Add")
	if !strings.Contains(all(), "Added · Due ") {
		t.Errorf("texts %q", tt.Texts())
	}
	title.Set("Write notes")
	tt.Frame()
	click(t, tt, "Add")
	shows(t, tt, "Added · no due date")
	click(t, tt, "Task and due")
	tt.Type("!")
	tt.Frame()
	if strings.Contains(all(), "Added") {
		t.Errorf("note survived an edit: %q", tt.Texts())
	}
}

func TestChecklistKeepsIdentity(t *testing.T) {
	items := list(ChecklistItem{ID: "a", Title: "Freeze strings"}, ChecklistItem{ID: "b", Title: "Write notes"})
	tt := open(t, func() { Checklist(items, ChecklistOptions{}) }, 500, 400)
	swapUnderPress(t, tt, "Toggle Freeze strings", func() { swapped(items) })
	if items.Peek()[0].Done {
		t.Errorf("toggled the item that slid in: %v", items.Peek())
	}
	panics(t, `repeated "a"`, func() {
		Checklist(list(ChecklistItem{ID: "a", Title: "x"}, ChecklistItem{ID: "a", Title: "y"}), ChecklistOptions{})
	})
}

func TestWatchersToggleKeepsFocus(t *testing.T) {
	watching := ui.NewSignal(false)
	tt := open(t, func() { Watchers([]Person(nil), watching, WatchersOptions{}) }, 500, 200)
	click(t, tt, "Watch")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if watching.Peek() {
		t.Error("Space did not toggle back: the button lost focus")
	}
}

func TestWhiteboardStillDragAndRepeats(t *testing.T) {
	notes, changes := list(StickyNote{ID: "n1", Text: "Edge", X: 0, Y: 0.2}), 0
	tt := open(t, func() { Whiteboard(notes).OnChange(func() { changes++ }) }, 600, 400)
	before := uitest.Baseline()
	at := center(uitest.Find(t, tt, "Edge"))
	drag(tt, at, ui.Point{X: at.X - 40, Y: at.Y})
	if changes != 0 || notes.Peek()[0].X != 0 {
		t.Errorf("a drag into the wall reported %d changes, note %+v", changes, notes.Peek()[0])
	}
	uitest.Cues(t, before)
	panics(t, `repeated "n1"`, func() { Whiteboard(list(StickyNote{ID: "n1", Text: "A"}, StickyNote{ID: "n1", Text: "B"})) })
}

func TestWorkloadLongNameKeepsLoad(t *testing.T) {
	people := []WorkloadPerson{{ID: "a", Name: "Alexandria Catherine Montgomery-Wellington", Role: "Design", Load: 1.15}}
	tt := open(t, narrow(func() { Workload(people, WorkloadOptions{}) }), 500, 300)
	if r := uitest.Find(t, tt, "115%"); r.W < 20 || r.X+r.W > 330 {
		t.Errorf("load at %v, cut or outside the card", r)
	}
}

func TestMindMapNodesClearCenter(t *testing.T) {
	all := branches("Offline", "Maps", "Sharing", "Widgets")
	tt := open(t, narrow(func() { MindMap("Atlas 2.0", all, ui.NewSignal(-1), MindMapOptions{}) }), 500, 500)
	middle := uitest.Find(t, tt, "Atlas 2.0")
	for _, b := range all {
		r := uitest.Find(t, tt, b.Name)
		if r.X < middle.X+middle.W && middle.X < r.X+r.W && r.Y < middle.Y+middle.H && middle.Y < r.Y+r.H {
			t.Errorf("%s at %v covers the center %v", b.Name, r, middle)
		}
	}
}

func TestTeamLoadEightWeeksStayReadable(t *testing.T) {
	weeks := []TeamWeek{{ID: "m", Person: "Maya Chen", Loads: []float64{1, 1, 1, 1, 1, 1, 1, 1}}}
	tt := open(t, narrow(func() { TeamLoad(weeks, TeamLoadOptions{}) }), 500, 300)
	if a, b := uitest.Find(t, tt, "W1"), uitest.Find(t, tt, "W2"); b.X-a.X < 48 {
		t.Errorf("week columns %v apart, too narrow to read", b.X-a.X)
	}
}

func TestChecklistIDsLiveApart(t *testing.T) {
	items := list(ChecklistItem{ID: "add", Title: "Write release notes"})
	tt := open(t, func() { Checklist(items, ChecklistOptions{}) }, 500, 300)
	click(t, tt, "Add item")
	click(t, tt, "Toggle Write release notes")
	if now := items.Peek(); len(now) != 2 || !now[0].Done {
		t.Errorf("items %v", now)
	}
}

func TestFirstItemKeepsFocus(t *testing.T) {
	items := list[ChecklistItem]()
	tt := open(t, func() { Checklist(items, ChecklistOptions{}) }, 500, 300)
	click(t, tt, "Add item")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if len(items.Peek()) != 2 {
		t.Errorf("Space after the first add made %d items: Add lost focus", len(items.Peek()))
	}
}
