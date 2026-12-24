package navigation

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dests = []NavItem{{"in", "Inbox", "inbox"}, {"dr", "Drafts", "file-text"}, {"se", "Sent", "send"}}

func TestNavbar(t *testing.T) {
	active, changed, heard := ui.NewSignal("Home"), 0, ""
	tt := open(t, func() {
		Navbar("Crychic", []string{"Home", "Docs", "Blog"}, active, func() { button.Ghost("Sign in", func() {}) }).
			OnChange(func() { changed++; heard = active.Peek() })
	}, 700, 120)
	uitest.Find(t, tt, "Sign in")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Docs")
	if active.Peek() != "Docs" || heard != "Docs" || changed != 1 || !moving(tt) {
		t.Errorf("active %q, heard %q, changed %d, sliding %v", active.Peek(), heard, changed, moving(tt))
	}
	uitest.Cues(t, before, sound.Tap)
	uitest.Rests(t, tt, "Navbar")
	uitest.Click(t, tt, "Docs")
	if changed != 1 {
		t.Errorf("the active link again: changed %d", changed)
	}
	active.Set("Blog")
	tt.Frame()
	if !tt.Checked("Blog") || tt.Checked("Docs") || changed != 1 {
		t.Errorf("from outside: Blog %v, Docs %v, changed %d", tt.Checked("Blog"), tt.Checked("Docs"), changed)
	}
	const bad = "navigation: Navbar needs a brand, links and an active index"
	panics(t, bad, func() { Navbar("x", nil, ui.NewSignal(""), nil) })
	panics(t, bad, func() { Navbar("x", []string{"A"}, ui.NewSignal("B"), nil) })
}

func TestTopBar(t *testing.T) {
	title, backs := ui.NewSignal("Inbox"), 0
	tt := open(t, func() { TopBar(title, TopBarOptions{OnBack: tally(&backs)}, nil) }, 500, 100)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Back")
	if backs != 1 {
		t.Errorf("back clicks %d", backs)
	}
	uitest.Cues(t, before, sound.Tap)
	uitest.Rests(t, tt, "Back")
	title.Set("Message")
	tt.Frame()
	if !tt.HasText("Message") || !moving(tt) {
		t.Errorf("title did not cross-fade: %q", tt.Texts())
	}
	panics(t, "navigation: TopBar needs a title", func() { TopBar("", TopBarOptions{}, nil) })
}

func TestSideNavAndRail(t *testing.T) {
	ran := 0
	for name, build := range map[string]func(*ui.Signal[string]) ui.Element{
		"SideNav":    func(a *ui.Signal[string]) ui.Element { return SideNav("Mail", dests, a) },
		"NavRail":    func(a *ui.Signal[string]) ui.Element { return NavRail("Mail", dests, a) },
		"BottomTabs": func(a *ui.Signal[string]) ui.Element { return BottomTabs("Mail", dests, a) },
	} {
		ran++
		active, changed := ui.NewSignal("in"), 0
		tt := open(t, func() { build(active).OnChange(tally(&changed)) }, 500, 400)
		before := uitest.Baseline()
		uitest.Click(t, tt, "Sent")
		if active.Peek() != "se" || changed != 1 || !moving(tt) {
			t.Errorf("%s: active %q, changed %d, moving %v", name, active.Peek(), changed, moving(tt))
		}
		uitest.Cues(t, before, sound.Select)
		uitest.Rests(t, tt, name)
		active.Set("dr")
		tt.Frame()
		if !tt.Checked("Drafts") || tt.Checked("Sent") || changed != 1 || !moving(tt) {
			t.Errorf("%s from outside: Drafts %v, changed %d", name, tt.Checked("Drafts"), changed)
		}
	}
	if ran != 3 {
		t.Errorf("ran %d cases", ran)
	}
	uitest.Panics(t, `navigation: SideNav item 0 needs a label`, func() { items("SideNav", "x", []NavItem{{"a", "", "inbox"}}, ui.NewSignal("a")) })
	func() {
		defer func() {
			if recover() == nil {
				t.Error("bad icon did not panic")
			}
		}()
		ui.NewTester(func() { SideNav("x", []NavItem{{"a", "A", "no-such-icon"}}, ui.NewSignal("a")) }, 400, 600).Close()
	}()
}

func TestCollapsibleNav(t *testing.T) {
	active, wideOpen, changed := ui.NewSignal("in"), ui.NewSignal(true), 0
	tt := open(t, func() {
		ui.Row().Children(func() {
			CollapsibleNav("Mail", dests, active, wideOpen, CollapsibleNavOptions{}).OnChange(tally(&changed))
		})
	}, 500, 400)
	wide := uitest.Find(t, tt, "Mail").W
	before := uitest.Baseline()
	uitest.Click(t, tt, "Collapse")
	uitest.Settles(t, tt, "folding")
	if w := uitest.Find(t, tt, "Mail").W; wideOpen.Peek() || changed != 1 || w >= wide/2 {
		t.Errorf("open %v, changed %d, width %v of %v", wideOpen.Peek(), changed, w, wide)
	}
	rows := []ui.Rect{uitest.Find(t, tt, "Expand"), box(t, tt, "Inbox"), box(t, tt, "Drafts"), box(t, tt, "Sent")}
	for i := 2; i < len(rows); i++ {
		if a, b := rows[i-1].Y-rows[i-2].Y, rows[i].Y-rows[i-1].Y; a != b || rows[i].H != rows[0].H {
			t.Errorf("collapsed rows uneven: %v", rows)
		}
	}
	uitest.Click(t, tt, "Expand")
	uitest.Settles(t, tt, "unfolding")
	if w := uitest.Find(t, tt, "Mail").W; !wideOpen.Peek() || w != wide {
		t.Errorf("open %v, width %v", wideOpen.Peek(), w)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	wideOpen.Set(false)
	uitest.Rests(t, tt, "from outside")
	if w := uitest.Find(t, tt, "Mail").W; w >= wide/2 || changed != 2 {
		t.Errorf("from outside: width %v, changed %d", w, changed)
	}
	panics(t, "navigation: CollapsibleNav needs an open state", func() { CollapsibleNav("x", dests, active, nil, CollapsibleNavOptions{}) })
}

// box is where the button named name is.
func box(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("no button %q", name)
	}
	return a.Bounds
}

func TestBackLink(t *testing.T) {
	clicks := 0
	tt := open(t, func() { BackLink("All posts", tally(&clicks)) }, 300, 100)
	tt.MoveTo(middle(uitest.Find(t, tt, "All posts")))
	if !moving(tt) {
		t.Error("the arrow did not nudge")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "All posts")
	if clicks != 1 {
		t.Errorf("clicks %d", clicks)
	}
	uitest.Cues(t, before, sound.Tap)
	panics(t, "navigation: BackLink needs a label", func() { BackLink("", func() {}) })
}

func TestSpacingScales(t *testing.T) {
	width := func(space float32) float32 {
		tt := open(t, func() {
			c := ui.Current()
			th := *ui.LightTheme()
			th.Spacing = space
			c.SetTheme(&th)
			ui.Row().Style(s.Align(s.Start)).Children(func() {
				CollapsibleNav("Mail", dests, ui.NewSignal("in"), ui.NewSignal(true), CollapsibleNavOptions{})
				SideNav("Side", dests, ui.NewSignal("in"))
			})
		}, 900, 400)
		tt.Frame()
		if a, b := uitest.Find(t, tt, "Mail").W, uitest.Find(t, tt, "Side").W; a != b {
			t.Errorf("spacing %v: bound width %v, base width %v", space, a, b)
		}
		return uitest.Find(t, tt, "Mail").W
	}
	if a, b := width(4), width(5); a != 224 || b != 280 {
		t.Errorf("widths %v and %v, want 224 and 280", a, b)
	}
}
