package code

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PRState is a pull request's state.
type PRState uint8

// Pull request states.
const (
	PROpen PRState = iota
	PRMerged
	PRClosed
	prStateCount
)

// CheckState is a CI check's state.
type CheckState uint8

// Check states.
const (
	CheckPending CheckState = iota
	CheckPass
	CheckFail
	checkStateCount
)

// Check is one CI check and how long it ran.
type Check struct {
	Name     string
	State    CheckState
	Duration time.Duration
}

func checkOne(name string, k Check) {
	if k.Name == "" || k.State >= checkStateCount || k.Duration < 0 {
		panic(fmt.Sprintf("code: %s check %q needs a name, a known state and a duration", name, k.Name))
	}
}

// PR is a pull request.
type PR struct {
	Number                    int
	Title, Author, Head, Base string
	State                     PRState
	Added, Removed            int
	Checks                    []Check
	Reviewers                 []string
}

// PullRequestOptions are the copy knobs of PullRequest.
type PullRequestOptions struct {
	Open, Merged, Closed string
	// Passing words the checks, "%d" taking passed then total.
	Passing string
}

var (
	prHead     = s.Of(flush, s.Gap(10), s.Padding(12))
	prTile     = s.Of(middle, square(32))
	prTitle    = s.Of(flush, s.Gap(8))
	prBranches = s.Of(across, s.Wrap(true), s.Gap(6))
	prFoot     = s.Of(across, s.Gap(12), s.Padding(8, 12))
	branchPad  = s.Of(fixed, s.Padding(0, 6))
	tallyBar   = s.Of(fixed, s.Size(80, s.Px(6)))
)

// PullRequest is a title, status, branches, checks and reviewers card.
func PullRequest(pr PR, o PullRequestOptions) ui.Element {
	if pr.Title == "" || pr.Author == "" || pr.Head == "" || pr.Base == "" || pr.Number < 1 || pr.State >= prStateCount ||
		pr.Added < 0 || pr.Removed < 0 {
		panic(fmt.Sprintf("code: PullRequest %q needs a number, author, branches, a known state and counts", pr.Title))
	}
	for _, k := range pr.Checks {
		checkOne("PullRequest", k)
	}
	reviewers := make([]display.AvatarGroupItem, len(pr.Reviewers))
	for i, r := range pr.Reviewers {
		if r == "" {
			panic(fmt.Sprintf("code: PullRequest %q needs a name for every reviewer", pr.Title))
		}
		reviewers[i] = display.AvatarGroupItem{ID: strconv.Itoa(i), Name: r}
	}
	def(&o.Open, "Open")
	def(&o.Merged, "Merged")
	def(&o.Closed, "Closed")
	def(&o.Passing, "%d of %d passing")
	name, glyph, ink := o.Open, "git-pull-request", s.Palette.Success
	switch pr.State {
	case PRMerged:
		name, glyph, ink = o.Merged, "git-merge", s.Palette.Accent
	case PRClosed:
		name, glyph, ink = o.Closed, "git-pull-request-closed", s.Palette.Danger
	}
	root := kit.Card().Style(fill).Label(pr.Title)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		ui.Row().BaseStyle(prHead).Style(fill).Children(func() {
			ui.Box().BaseStyle(prTile).Style(pill, s.AlignSelf(s.Start), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).
				Children(func() { ui.Icon(svg(glyph)).Style(square(16)) })
			ui.Column().BaseStyle(packageText).Style(grows).Children(func() {
				ui.Row().BaseStyle(prTitle).Style(fill).Children(func() {
					ui.Text(pr.Title).Style(bold, grows)
					kit.Muted("#" + strconv.Itoa(pr.Number)).Style(fixed)
				})
				ui.Row().BaseStyle(prBranches).Children(func() {
					kit.Muted(pr.Author).Style(fixed, font(0.8))
					branchChip(pr.Head)
					ui.Icon(svg("arrow-right")).Style(square(12), muted)
					branchChip(pr.Base)
				})
			})
			kit.Chip(name, ink).Style(s.AlignSelf(s.Start))
		})
		ui.Row().BaseStyle(prFoot).Style(fill, s.Background(s.Palette.Surface), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			if len(pr.Checks) > 0 {
				checkTally(func() []Check { return pr.Checks }, o.Passing)
			}
			ui.Box().Style(s.Grow(1))
			kit.Numeric("+"+strconv.Itoa(pr.Added)).Style(bold, fixed, s.TextColor(s.Palette.Success), font(0.75))
			kit.Numeric("−"+strconv.Itoa(pr.Removed)).Style(bold, fixed, s.TextColor(s.Palette.Danger), font(0.75))
			if len(reviewers) > 0 {
				display.AvatarGroup(reviewers, display.AvatarGroupOptions{})
			}
		})
	})
}

// branchChip is a branch name in a mono pill.
func branchChip(name string) {
	ui.Text(name).BaseStyle(branchPad).Style(mono, rounded(), accentTint, font(0.75))
}

// checkTally shows a state bar, returned, and a count.
func checkTally(checks func() []Check, format string) ui.Element {
	count := func() (n [checkStateCount]int, all int) {
		now := checks()
		for _, k := range now {
			n[k.State]++
		}
		return n, len(now)
	}
	var pulse *ui.Animated
	bar := ui.Box().BaseStyle(tallyBar).Style(pill, s.Background(s.Palette.Border))
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		var n [checkStateCount]int
		all := 0
		ui.Untrack(func() bool { n, all = count(); return true })
		inks := [checkStateCount]s.Color{CheckPending: s.Palette.Warning, CheckPass: s.Palette.Success, CheckFail: s.Palette.Danger}
		if pulse != nil {
			inks[CheckPending] = s.Palette.Warning.Alpha(0.45 + 0.55*(1-2*abs(pulse.Peek()-0.5)))
		}
		x := r.X
		for _, st := range []CheckState{CheckPass, CheckFail, CheckPending} {
			if w := r.W * float32(n[st]) / float32(all); w > 0 {
				p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, inks[st], 0)
				x += w
			}
		}
	}))
	// Only a pending check has a running loop.
	ui.Show(func() bool { n, _ := count(); return n[CheckPending] > 0 }, func() {
		pulse = ui.Loop(1200*time.Millisecond, ui.Linear)
		ui.OnCleanup(func() { pulse = nil })
		ui.Effect(func() {
			pulse.Get()
			bar.Repaint()
		})
	})
	kit.Muted(func() string {
		n, all := count()
		return fmt.Sprintf(format, n[CheckPass], all)
	}).Style(fixed, font(0.75))
	return bar
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
