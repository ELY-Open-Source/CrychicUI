package agent

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSuggestions(t *testing.T) {
	draft, changed := ui.NewSignal(""), 0
	prompts := []Suggestion{{"s", "Summarize the thread", "list"}, {"d", "Draft a reply", "pen-line"}}
	tt := open(t, func() { counted(Suggestions("Starters", prompts, draft), &changed) }, 500, 200)
	before := uitest.Baseline()
	click(t, tt, "Draft a reply")
	if draft.Peek() != "Draft a reply" || changed != 1 {
		t.Fatalf("draft %q changed %d", draft.Peek(), changed)
	}
	click(t, tt, "Draft a reply")
	if changed != 1 {
		t.Error("refilling the same prompt reported a change")
	}
	uitest.Cues(t, before, sound.Tap)
	draft.Set("Summarize the thread")
	tt.Frame()
	if !tt.Checked("Summarize the thread") || tt.Checked("Draft a reply") || changed != 1 {
		t.Errorf("the app's draft shows wrong, changed %d", changed)
	}
	long := []Suggestion{{"l", "Summarize every message in this thread and list each open decision with its owner", "list"}}
	narrow := uitest.Open(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() { Suggestions("Long", long, draft) })
	}, 400, 200)
	narrow.Frame()
	if r := uitest.Find(t, narrow, long[0].Text); r.X+r.W > 240 {
		t.Errorf("long chip overflows to %v", r.X+r.W)
	}
	panics(t, `agent: Suggestions "S" prompts need unique text and an icon`, func() {
		Suggestions("S", []Suggestion{{ID: "x", Text: "x"}}, draft)
	})
}

func TestPromptLibrary(t *testing.T) {
	query, picked, changed := ui.NewSignal(""), ui.NewSignal(""), 0
	note := SavedPrompt{"n", "Release note", "Write a release note from these commits.", "Writing"}
	review := SavedPrompt{"r", "Code review", "Review this pull request for bugs.", "Engineering"}
	prompts := items(note, review)
	library := func() {
		root, _ := PromptLibrary("Library", prompts, query, picked, PromptLibraryOptions{})
		counted(root, &changed)
	}
	tt := open(t, library, 500, 400)
	shows(t, tt, "Engineering", "Review this pull request for bugs.")
	query.Set("pull request")
	tt.Frame()
	shows(t, tt, "Code review")
	lacks(t, tt, "Release note")
	before := uitest.Baseline()
	click(t, tt, "Code review")
	if picked.Peek() != "r" || changed != 1 {
		t.Errorf("picked %q changed %d", picked.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	query.Set("zzz")
	tt.Frame()
	shows(t, tt, "No prompts match")
	query.Set("")
	picked.Set("")
	reordered := open(t, library, 500, 400)
	swapUnderPress(t, reordered, "Release note", func() { prompts.Set([]SavedPrompt{review, note}) })
	if picked.Peek() != "n" {
		t.Errorf("picked %q, want Release note", picked.Peek())
	}
	picked.Set("r")
	reordered.Frame()
	if !reordered.Checked("Code review") || reordered.Checked("Release note") || changed != 2 {
		t.Errorf("the app's pick shows wrong, changed %d", changed)
	}
	panics(t, `agent: PromptLibrary "L" prompts need unique titles and a body`, func() {
		PromptLibrary("L", []SavedPrompt{{ID: "x", Title: "x"}}, query, ui.NewSignal(""), PromptLibraryOptions{})
	})
}

func TestArtifact(t *testing.T) {
	opened := 0
	tt := open(t, func() { Artifact("launch-deck.html", Web, "HTML · 18 KB", func() { opened++ }, ArtifactOptions{}) }, 500, 300)
	shows(t, tt, "HTML · 18 KB")
	before := uitest.Baseline()
	click(t, tt, "Open")
	if opened != 1 {
		t.Errorf("opened %d", opened)
	}
	uitest.Cues(t, before, sound.Open)
	panics(t, `agent: Artifact "x" needs a name and a known kind`, func() { Artifact("x", Web+1, "", func() {}, ArtifactOptions{}) })
}

func TestApproval(t *testing.T) {
	for _, tc := range []struct {
		button string
		want   Decision
		cue    sound.Cue
		shown  string
	}{{"Allow", Allowed, sound.Success, "Allowed"}, {"Deny", Denied, sound.Close, "Denied"}} {
		decision, changed := ui.NewSignal(Undecided), 0
		tt := open(t, func() {
			counted(Approval("shell", "git push origin main", "Publishes 3 commits.", decision, ApprovalOptions{}), &changed)
		}, 500, 400)
		before := uitest.Baseline()
		click(t, tt, tc.button)
		if decision.Peek() != tc.want || changed != 1 {
			t.Fatalf("%s: decision %d changed %d", tc.button, decision.Peek(), changed)
		}
		uitest.Rests(t, tt, "decided approval")
		shows(t, tt, tc.shown)
		lacks(t, tt, "Deny")
		uitest.Cues(t, before, tc.cue)
		decision.Set(Undecided)
		uitest.Rests(t, tt, "asked again")
		shows(t, tt, "Allow", "Deny")
		if changed != 1 {
			t.Error("the app's own Set reported a change")
		}
	}
	panics(t, `agent: Approval "shell" needs a tool, an action and a decision`, func() { Approval("shell", "ls", "", nil, ApprovalOptions{}) })
}

func TestBranches(t *testing.T) {
	current, total, changed := ui.NewSignal(2), ui.NewSignal(3), 0
	tt := open(t, func() { counted(Branches(current, total.Get, BranchesOptions{}), &changed) }, 400, 200)
	shows(t, tt, "2 / 3")
	next := uitest.Find(t, tt, "Next").Center()
	previous := uitest.Find(t, tt, "Previous").Center()
	before := uitest.Baseline()
	click(t, tt, "Next")
	if current.Peek() != 3 || changed != 1 {
		t.Fatalf("current %d changed %d", current.Peek(), changed)
	}
	tt.ClickAt(next)
	tt.Frame()
	if current.Peek() != 3 {
		t.Error("moved past the last branch")
	}
	for range 2 {
		tt.ClickAt(previous)
		tt.Frame()
	}
	if current.Peek() != 1 || changed != 3 {
		t.Errorf("current %d changed %d", current.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	total.Set(5)
	current.Set(4)
	tt.Frame()
	shows(t, tt, "4 / 5")
	if changed != 3 {
		t.Error("the app's own Set reported a change")
	}
	panics(t, "agent: Branches needs a position from 1 to 3", func() { Branches(ui.NewSignal(0), always(3), BranchesOptions{}) })
	panics(t, "agent: Branches needs a position from 1 to 0", func() { Branches(ui.NewSignal(1), always(0), BranchesOptions{}) })
}

func TestAnswerActions(t *testing.T) {
	voted, changed, retries, copies := ui.NewSignal(0), 0, 0, 0
	tt := open(t, func() {
		counted(AnswerActions("The deck is ready.", voted, AnswerActionsOptions{OnCopy: func() { copies++ }, OnRetry: func() { retries++ }}), &changed)
	}, 500, 200)
	before := uitest.Baseline()
	click(t, tt, "Like")
	if voted.Peek() != 1 || changed != 1 {
		t.Fatalf("vote %d changed %d", voted.Peek(), changed)
	}
	click(t, tt, "Like")
	if voted.Peek() != 0 {
		t.Errorf("vote %d after un-like", voted.Peek())
	}
	click(t, tt, "Dislike")
	if voted.Peek() != -1 {
		t.Errorf("vote %d", voted.Peek())
	}
	click(t, tt, "Retry")
	if retries != 1 {
		t.Errorf("retries %d", retries)
	}
	click(t, tt, "Copy")
	if tt.Clipboard() != "The deck is ready." || copies != 1 {
		t.Errorf("clipboard %q copies %d", tt.Clipboard(), copies)
	}
	uitest.Cues(t, before, sound.Pop, sound.Pop, sound.Pop, sound.Pop, sound.Pop)
	voted.Set(1)
	tt.Frame()
	if !tt.Checked("Like") || tt.Checked("Dislike") || changed != 3 {
		t.Errorf("the app's vote shows wrong, changed %d", changed)
	}
	panics(t, "agent: AnswerActions needs text and a vote from -1 to 1", func() { AnswerActions("x", ui.NewSignal(2), AnswerActionsOptions{}) })
}
