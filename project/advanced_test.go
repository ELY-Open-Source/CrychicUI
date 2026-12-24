package project

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestWhiteboardStoredPositions(t *testing.T) {
	notes := list(StickyNote{ID: "a", Text: "A", X: 0.6, Y: 0.2}, StickyNote{ID: "b", Text: "B", X: 0.2, Y: 0.6})
	tt := open(t, func() { Whiteboard(notes) }, 600, 400)
	if r := uitest.Find(t, tt, "A"); r.X < 200 {
		t.Errorf("stored X ignored: %v", r)
	}
	before := uitest.Baseline()
	at := center(uitest.Find(t, tt, "B"))
	drag(tt, at, ui.Point{X: at.X + 40, Y: at.Y + 20})
	if now := notes.Peek(); now[0].X != 0.6 || now[0].Y != 0.2 || now[1].X <= 0.2 || now[1].Y <= 0.6 {
		t.Errorf("notes committed incorrectly: %+v", now)
	}
	uitest.Cues(t, before, sound.Drop)
}

func halfEpic() []Task { return []Task{{ID: "a", Title: "A", Done: true}, {ID: "b", Title: "B"}} }

func TestEpicCompletion(t *testing.T) {
	tt := open(t, func() { Epic("Epic", halfEpic(), EpicOptions{}) }, 500, 220)
	has(t, tt, "1 of 2 done")
}

func TestChecklistEdit(t *testing.T) {
	items := list(ChecklistItem{ID: "a", Title: "Old", Done: true})
	edits := 0
	tt := open(t, func() { Checklist(items, ChecklistOptions{}).OnChange(func() { edits++ }) }, 500, 220)
	before := uitest.Baseline()
	rename := func(old, text string) {
		r := uitest.Find(t, tt, old)
		tt.ClickCount(ui.Point{X: r.X + 5, Y: r.Y + 5}, 2)
		tt.Frame()
		tt.Type(text)
		tt.Key(0, ui.KeyTab)
		tt.Frame()
	}
	rename("Old", "New")
	if items.Peek()[0].Title != "New" || edits != 1 {
		t.Errorf("title %q after %d edits", items.Peek()[0].Title, edits)
	}
	rename("New", " ")
	if items.Peek()[0].Title != "New" || edits != 1 {
		t.Errorf("blank title kept: %q after %d edits", items.Peek()[0].Title, edits)
	}
	shows(t, tt, "New")
	uitest.Cues(t, before, sound.Pop)
}

func TestRisksPosition(t *testing.T) {
	risks := list(Risk{ID: "d", Title: "Delay", Likelihood: 1, Impact: 5})
	tt := open(t, func() { Risks(risks, RisksOptions{}) }, 500, 400)
	first := uitest.Find(t, tt, "Delay")
	risks.Set([]Risk{{ID: "d", Title: "Delay", Likelihood: 5, Impact: 1}})
	tt.Frame()
	second := uitest.Find(t, tt, "Delay")
	if first.X == second.X || first.Y == second.Y {
		t.Errorf("risk did not move: %v %v", first, second)
	}
}

// quickAdd is a caller's three signals.
func quickAdd(title string) (*ui.Signal[string], *ui.Signal[time.Time], *ui.Signal[bool]) {
	return ui.NewSignal(title), ui.NewSignal(time.Time{}), ui.NewSignal(false)
}

func TestQuickAddSuffix(t *testing.T) {
	title, due, created := quickAdd("Ship UI tomorrow")
	tt := open(t, func() { QuickAdd(title, due, created, QuickAddOptions{}) }, 500, 180)
	click(t, tt, "Add")
	if !created.Peek() || due.Peek().IsZero() {
		t.Errorf("created %v due %v", created.Peek(), due.Peek())
	}
}

func TestVoteNegative(t *testing.T) {
	panics(t, "invalid count -1", func() { Vote([]VoteCard{{ID: "i", Text: "Idea"}}, list(-1), VoteOptions{}) })
}

func TestStaticMotion(t *testing.T) {
	ran := 0
	for name, view := range map[string]func(){
		"dependencies": func() {
			Dependencies([]Link{{Key: "ATL-1", Title: "Auth"}}, []Link(nil), ui.NewSignal(""), DependenciesOptions{})
		},
		"standup": func() { StandUp([]StandUpPerson{{ID: "a", Name: "Ana", Yesterday: "A", Today: "B"}}, StandUpOptions{}) },
		"risks":   func() { Risks([]Risk{{ID: "d", Title: "Delay", Likelihood: 2, Impact: 3}}, RisksOptions{}) },
		"changes": func() { Changes([]Change{{ID: "u", Text: "Updated", Time: "now"}}, ChangesOptions{}) },
		"teamload": func() {
			TeamLoad([]TeamWeek{{ID: "a", Person: "Ana", Loads: []float64{0.5, 0.5, 0.5, 0.5}}}, TeamLoadOptions{})
		},
	} {
		ran++
		t.Run(name, func(t *testing.T) {
			if tt := fresh(t, view, 500, 250); !tt.Animating() {
				t.Error("no arrival motion")
			}
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

func TestWhiteboardOversizedNote(t *testing.T) {
	notes := list(StickyNote{ID: "a", Text: strings.Repeat("long ", 200), X: 1, Y: 1})
	tt := uitest.Open(t, func() { Whiteboard(notes) }, 100, 80)
	uitest.Settles(t, tt, "arrival")
	r := uitest.Find(t, tt, notes.Peek()[0].Text)
	board := ui.Point{X: 40, Y: 40}
	drag(tt, board, ui.Point{X: 60, Y: 60})
	if n := notes.Peek()[0]; n.X < 0 || n.Y < 0 || n.X > 1 || n.Y > 1 || r.X < -1 || r.Y < -1 {
		t.Errorf("invalid position: %v shown at %v", n.X, r)
	}
}

func TestWhiteboardInsertedNoteSettles(t *testing.T) {
	notes := list(StickyNote{ID: "a", Text: "A"})
	tt := open(t, func() { Whiteboard(notes) }, 600, 400)
	notes.Set([]StickyNote{{ID: "a", Text: "A"}, {ID: "b", Text: "B", X: 1, Y: 1}})
	tt.Frame()
	uitest.Rests(t, tt, "inserted note")
	if r := uitest.Find(t, tt, "B"); r.X+r.W > 600 || r.Y+r.H > 400 {
		t.Errorf("inserted note clipped: %v", r)
	}
	long := strings.Repeat("long ", 40)
	notes.Set([]StickyNote{{ID: "a", Text: "A"}, {ID: "b", Text: long, X: 1, Y: 1}})
	tt.Frame()
	uitest.Rests(t, tt, "grown note")
	if r := uitest.Find(t, tt, long); r.Y+r.H > 400 {
		t.Errorf("grown note clipped: %v", r)
	}
}

func TestWhiteboardCanvasShrink(t *testing.T) {
	notes := list(StickyNote{ID: "a", Text: "A", X: 0.6, Y: 0.2})
	tt := open(t, func() { Whiteboard(notes) }, 600, 400)
	tt.Resize(200, 400)
	tt.Frame()
	uitest.Rests(t, tt, "shrunk canvas")
	if r := uitest.Find(t, tt, "A"); r.X+r.W > 200 {
		t.Errorf("note lost after shrink: %v", r)
	}
}

func TestMindMapRequestsNewBranch(t *testing.T) {
	added := ui.NewSignal(-1)
	tt := open(t, func() { MindMap("Center", []Branch{{ID: "b", Name: "Branch"}}, added, MindMapOptions{}) }, 500, 450)
	click(t, tt, "Add branch")
	if added.Peek() != 1 {
		t.Errorf("added index %d, want 1", added.Peek())
	}
}

func TestQuickAddDateUsesClockLocation(t *testing.T) {
	now := time.Date(2026, 10, 23, 9, 0, 0, 0, time.FixedZone("New York", -4*3600))
	due := parseQuickDue(now, "Ship 2026-10-24")
	if due.Location() != now.Location() || due.YearDay() != 297 || due.Hour() != 0 {
		t.Errorf("due %v in %v", due, due.Location())
	}
}

func TestOKRFractionalValues(t *testing.T) {
	tt := open(t, func() {
		OKR("Objective", []KeyResult{{ID: "g", Title: "Grow", Current: 0.1, Target: 0.2}}, OKROptions{})
	}, 500, 220)
	has(t, tt, "0.1/0.2")
}

func TestC50CopyOverrides(t *testing.T) {
	tt := fresh(t, func() { Epic("Epic", halfEpic(), EpicOptions{Done: "%d/%d complete"}) }, 500, 220)
	has(t, tt, "1/2 complete")
	card := fresh(t, func() {
		ProjectCard("Crychic", []Person{{ID: "a", Name: "Ana"}, {ID: "b", Name: "Ben"}}, 0.5, ProjectCardOptions{Members: "%d people"})
	}, 500, 220)
	has(t, card, "2 people")
	people := []StandUpPerson{{ID: "a", Name: "Ana", Yesterday: "A", Today: "B", Blockers: "C"}}
	stand := fresh(t, func() { StandUp(people, StandUpOptions{Yesterday: "Y", Today: "T", Blockers: "B"}) }, 500, 220)
	has(t, stand, "Y", "T", "C")
	if stand.HasText("Yesterday") {
		t.Errorf("texts %q", stand.Texts())
	}
}
