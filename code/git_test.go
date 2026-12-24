package code

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// ago is a time before the window's clock.
func ago(d time.Duration) time.Time { return ui.Current().Now().Add(-d) }

func TestBreadcrumb(t *testing.T) {
	parts := []PathPart{{"a", "cmd"}, {"b", "gallery"}, {"c", "demos_code.go"}, {"d", "demoCodeBlock"}}
	at, changed := ui.NewSignal("d"), 0
	tt := open(t, 500, 200, func() { Breadcrumb("Path", parts, at).OnChange(func() { changed++ }) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "gallery")
	if at.Peek() != "b" || changed != 1 {
		t.Fatalf("at %q changed %d", at.Peek(), changed)
	}
	uitest.Click(t, tt, "gallery")
	if changed != 1 {
		t.Errorf("the current crumb fired: changed %d", changed)
	}
	uitest.Cues(t, before, sound.Tap)
	tt.MoveTo(ui.Point{X: 490, Y: 190})
	uitest.Rests(t, tt, "crumbs")
	outside(t, tt, &changed, func() { at.Set("a") })
	rejects(t, `code: Breadcrumb "Path" needs parts and a position`, func() { Breadcrumb("Path", []PathPart(nil), at) })
}

func TestCommit(t *testing.T) {
	copied := 0
	tt := open(t, 500, 200, func() {
		Commit("1849e62abc", "Add code components", "Mei Chen", ago(2*time.Hour), CommitOptions{OnCopy: func() { copied++ }})
	})
	shows(t, tt, "1849e62", "Mei Chen committed 2h")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy hash")
	if tt.Clipboard() != "1849e62abc" || copied != 1 {
		t.Fatalf("clipboard %q copied %d", tt.Clipboard(), copied)
	}
	uitest.Cues(t, before, sound.Pop)
	rejects(t, `code: Commit "abc" needs a hash, message, author and time`, func() { Commit("abc", "m", "a", time.Time{}, CommitOptions{}) })

	custom := open(t, 500, 200, func() {
		Commit("1849e62abc", "Add code components", "Mei", ago(2*time.Hour),
			CommitOptions{Copy: "Copier", Committed: "%s a validé %s", FormatAge: func(time.Duration) string { return "il y a 2h" }})
	})
	uitest.Find(t, custom, "Copier")
	shows(t, custom, "Mei a validé il y a 2h")
}

func demoPR(state PRState, checks []Check) PR {
	return PR{Number: 1842, Title: "Add the code category", Author: "Ana Reyes", Head: "feature/code", Base: "main",
		State: state, Added: 120, Removed: 45, Checks: checks, Reviewers: []string{"Ana Reyes", "Kai Mori"}}
}

func TestPullRequest(t *testing.T) {
	checks := []Check{{Name: "build", State: CheckPass}, {Name: "test", State: CheckPending}, {Name: "lint", State: CheckFail}}
	tt := uitest.Open(t, uitest.Padded(func() { PullRequest(demoPR(PROpen, checks), PullRequestOptions{}) }), 500, 300)
	tt.Frame()
	shows(t, tt, "Open", "1 of 3 passing", "#1842", "feature/code")
	tt.Advance(2 * time.Second)
	if !moves(tt, 400*time.Millisecond) {
		t.Error("pending check does not pulse")
	}
	const bad = `code: PullRequest "Add the code category" needs a number, author, branches, a known state and counts`
	rejects(t, bad, func() { PullRequest(demoPR(prStateCount, nil), PullRequestOptions{}) })
	rejects(t, bad, func() {
		pr := demoPR(PROpen, nil)
		pr.Number = 0
		PullRequest(pr, PullRequestOptions{})
	})

	custom := open(t, 500, 300, func() {
		done := []Check{{Name: "build", State: CheckPass}, {Name: "test", State: CheckPass}, {Name: "lint", State: CheckPass}}
		PullRequest(demoPR(PRMerged, done), PullRequestOptions{Merged: "Fusionne", Passing: "%d sur %d"})
	})
	shows(t, custom, "Fusionne", "3 sur 3")
}

func TestChecks(t *testing.T) {
	checks := ui.NewSignalFunc([]Check{{Name: "build", State: CheckPass, Duration: 72 * time.Second}, {Name: "deploy", State: CheckPending}},
		slices.Equal[[]Check])
	tt := uitest.Open(t, uitest.Padded(func() { Checks("CI", checks, ChecksOptions{}) }), 500, 200)
	tt.Advance(2 * time.Second)
	if !moves(tt, 700*time.Millisecond) {
		t.Error("pending check does not spin")
	}
	shows(t, tt, "build", "1m 12s", "Running…", "1 of 2 passing")
	checks.Set([]Check{{Name: "build", State: CheckPass, Duration: 72 * time.Second}, {Name: "deploy", State: CheckFail, Duration: 9 * time.Second}})
	uitest.Rests(t, tt, "finished checks")
	shows(t, tt, "9.0s")
	rejects(t, `code: Checks "x" needs a label and checks`, func() { Checks("x", []Check(nil), ChecksOptions{}) })
	rejects(t, `code: Checks "x" needs unique names`, func() { Checks("x", []Check{{Name: "a"}, {Name: "a"}}, ChecksOptions{}) })
}

func TestTook(t *testing.T) {
	for d, want := range map[time.Duration]string{800 * time.Millisecond: "0.8s", 45 * time.Second: "45s", 72 * time.Second: "1m 12s"} {
		if got := took(d); got != want {
			t.Errorf("took(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestCommitGraph(t *testing.T) {
	commits := []GraphCommit{
		{Hash: "a1b2c3d4", Message: "Merge the branch", Lane: 0, Parents: []string{"c3d4e5f6", "b2c3d4e5"}, Refs: []string{"main"}},
		{Hash: "b2c3d4e5", Message: "Work on the branch", Lane: 1, Parents: []string{"c3d4e5f6"}},
		{Hash: "c3d4e5f6", Message: "Start the branch", Lane: 0},
	}
	tt := uitest.Open(t, uitest.Padded(func() { CommitGraph("Graph", commits) }), 500, 300)
	tt.Frame()
	uitest.Settles(t, tt, "graph")
	shows(t, tt, "a1b2c3d", "main", "Work on the branch")
	rejects(t, `code: CommitGraph "x" needs unique hashes, messages and lanes 0..7`, func() {
		CommitGraph("x", []GraphCommit{{Hash: "a", Message: "m", Lane: 8}})
	})
	rejects(t, `code: CommitGraph "x" lists b before its parent`, func() {
		CommitGraph("x", []GraphCommit{{Hash: "a", Message: "m"}, {Hash: "b", Message: "n", Parents: []string{"a"}}})
	})
	dup := []GraphCommit{{Hash: "abcdefg1", Message: "first"}, {Hash: "abcdefg2", Message: "second"}}
	same := open(t, 500, 300, func() { CommitGraph("Graph", dup) })
	shows(t, same, "first", "second")
}

func TestBlame(t *testing.T) {
	lines := func() []BlameLine {
		return []BlameLine{
			{Author: "Mei", Text: "package main", At: ago(48 * time.Hour)},
			{Author: "Mei", Text: "", At: ago(48 * time.Hour)},
			{Author: "Kai", Text: "func main() {}", At: ago(2 * time.Hour)},
		}
	}
	tt := open(t, 500, 200, func() { Blame("Blame", lines(), BlameOptions{Lang: "go"}) })
	shows(t, tt, "2d", "2h", "func main() {}")
	meis := 0
	for _, s := range tt.Texts() {
		if s == "Mei" {
			meis++
		}
	}
	if meis != 1 {
		t.Errorf("a run of lines repeats its author %d times", meis)
	}
	rejects(t, `code: Blame "x" needs an author and time in every line`, func() {
		Blame("x", []BlameLine{{Author: "", Text: "y", At: ago(0)}}, BlameOptions{})
	})
	arrive := uitest.Open(t, uitest.Padded(func() {
		Blame("Blame", lines(), BlameOptions{FormatAge: func(time.Duration) string { return "alt" }})
	}), 500, 200)
	arrive.Frame()
	uitest.Settles(t, arrive, "arrive")
	shows(t, arrive, "alt")
}

func TestLanguageClipsAnimatedSegments(t *testing.T) {
	shares := ui.NewSignalFunc([]LangShare{{"Go", 1}}, slices.Equal[[]LangShare])
	tt := open(t, 500, 200, func() { Language("Languages", shares) })
	r := uitest.Find(t, tt, "Languages")
	x, y := int(r.X+r.W+2), int(r.Y+4)
	outside := tt.Image().RGBAAt(x, y)
	shares.Set([]LangShare{{"Go", 0.5}, {"JS", 0.5}})
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if !tt.Animating() {
		t.Error("new shares do not animate")
	}
	if got := tt.Image().RGBAAt(x, y); got != outside {
		t.Errorf("segments paint outside bar: got %v want %v", got, outside)
	}
}

func TestLanguage(t *testing.T) {
	shares := []LangShare{{"Go", 0.72}, {"Shell", 0.18}, {"JS", 0.1}}
	tt := uitest.Open(t, uitest.Padded(func() { Language("Languages", shares) }), 500, 200)
	tt.Frame()
	uitest.Settles(t, tt, "language")
	uitest.Find(t, tt, "Go 72%")
	uitest.Find(t, tt, "Shell 18%")
	rejects(t, `code: Language "x" shares add to 1.4, over 1`, func() { Language("x", []LangShare{{"a", 0.7}, {"b", 0.7}}) })
	rejects(t, `code: Language "x" needs unique names and shares in (0,1]`, func() { Language("x", []LangShare{{"a", 0.1}, {"a", 0.1}}) })
}
