package navigation

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestQuickLinks(t *testing.T) {
	var picked []string
	tt := open(t, func() {
		QuickLinks("Shortcuts", []NavItem{{"home", "Home", "house"}, {"docs", "Docs", "book"}}, func(id string) { picked = append(picked, id) })
	}, 500, 200)
	tt.MoveTo(middle(uitest.Find(t, tt, "Docs")))
	if !moving(tt) {
		t.Error("the tile did not lift")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Docs")
	uitest.Click(t, tt, "Docs")
	if !slices.Equal(picked, []string{"docs", "docs"}) {
		t.Errorf("picked %q", picked)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap)
}

func TestFooterNav(t *testing.T) {
	var picked [2]string
	gs := []LinkGroup{{"product", "Product", []string{"Pricing"}}, {"company", "Company", []string{"About", "Careers"}}}
	tt := open(t, func() { FooterNav("Footer", gs, func(g, l string) { picked = [2]string{g, l} }) }, 600, 300)
	if !moving(tt) {
		t.Error("the columns did not arrive")
	}
	uitest.Rests(t, tt, "FooterNav")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Careers")
	if picked != [2]string{"company", "Careers"} {
		t.Errorf("picked %v", picked)
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestSitemap(t *testing.T) {
	picked, changed := ui.NewSignal(""), 0
	tt := open(t, func() { Sitemap("Pages", site, picked).OnChange(tally(&changed)) }, 400, 400)
	if !moving(tt) || !tt.HasText("Deploy") {
		t.Fatalf("rows did not fade in: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "Sitemap")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Deploy")
	uitest.Click(t, tt, "Deploy")
	if picked.Peek() != "Guides/Deploy" || changed != 1 {
		t.Errorf("picked %q, changed %d", picked.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	picked.Set("Changelog")
	tt.Frame()
	if !tt.Checked("Changelog") || tt.Checked("Deploy") || changed != 1 {
		t.Errorf("from outside: Changelog %v, changed %d", tt.Checked("Changelog"), changed)
	}
}

func TestKeyHints(t *testing.T) {
	tt := open(t, func() {
		KeyHints("Shortcuts", []KeyHint{{[]string{"⌘", "K"}, "Search"}, {[]string{"Esc"}, "Close"}})
	}, 500, 100)
	if !tt.HasText("Search") || !tt.HasText("Esc") || !moving(tt) {
		t.Errorf("hints %q, arriving %v", tt.Texts(), moving(tt))
	}
	panics(t, `navigation: KeyHints "x" hints need keys and a label`, func() { KeyHints("x", []KeyHint{{nil, "Search"}}) })
}

func TestRelatedNav(t *testing.T) {
	picked := ""
	tt := open(t, func() { RelatedNav("Related", []string{"Install", "Deploy"}, func(l string) { picked = l }) }, 400, 200)
	tt.MoveTo(middle(uitest.Find(t, tt, "Deploy")))
	if !moving(tt) {
		t.Error("the arrow did not nudge")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Deploy")
	if picked != "Deploy" {
		t.Errorf("picked %q", picked)
	}
	uitest.Cues(t, before, sound.Tap)
}

// pages routes /inbox and /sent to titled text.
func pages(rt *ui.Route) {
	switch {
	case rt.Match("/inbox"):
		rt.Title("Inbox")
		ui.Text("Inbox page")
	case rt.Match("/sent"):
		rt.Title("Sent")
		ui.Text("Sent page")
	}
}

var mail = []Page{{"Inbox", "/inbox"}, {"Sent", "/sent"}}

func TestRecentNav(t *testing.T) {
	r, shown, changed := ui.NewRouter("/inbox"), ui.NewSignal(false), 0
	tt := open(t, func() {
		ui.Column().Children(func() {
			RecentNav("History", r, shown, RecentNavOptions{}).OnChange(tally(&changed))
			r.View(pages)
		})
	}, 500, 300)
	r.Push("/sent")
	uitest.Rests(t, tt, "pushed")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Back")
	uitest.Click(t, tt, "Forward")
	if r.Path() != "/sent" || changed != 2 {
		t.Fatalf("path %q, changed %d", r.Path(), changed)
	}
	uitest.Click(t, tt, "Recent pages")
	if !shown.Peek() || changed != 3 {
		t.Fatalf("open %v, changed %d", shown.Peek(), changed)
	}
	clickItem(t, tt, "Inbox")
	uitest.Rests(t, tt, "picked")
	if r.Path() != "/inbox" || shown.Peek() || changed != 4 {
		t.Errorf("recent pick: path %q, open %v, changed %d", r.Path(), shown.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap, sound.Open, sound.Tap)
	uitest.Click(t, tt, "Recent pages")
	rows := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleMenuItemRadio {
			rows++
		}
	}
	if rows != 2 {
		t.Errorf("a page seen twice should be one row: %d rows, %q", rows, tt.Texts())
	}
	panics(t, `navigation: RecentNav "x" needs a router and open`, func() { RecentNav("x", ui.NewRouter("/"), nil, RecentNavOptions{}) })
}

// clickItem clicks the menu item named name.
func clickItem(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	for _, role := range []ui.AccessRole{ui.RoleMenuItem, ui.RoleMenuItemRadio} {
		if a, ok := tt.AccessByRole(role, name); ok {
			tt.ClickAt(middle(a.Bounds))
			return
		}
	}
	t.Fatalf("no menu item %q in %q", name, tt.Texts())
}

func TestRoutedPicksTheDeepestPage(t *testing.T) {
	ps := []Page{{"Home", "/"}, {"Inbox", "/inbox"}, {"Sent", "/sent"}}
	for path, want := range map[string]int{"/inbox/42": 1, "/inboxes": 0, "/": 0, "/sent": 2} {
		if got := routed("T", "x", ui.NewRouter(path), ps); got != want {
			t.Errorf("%s: page %d, want %d", path, got, want)
		}
	}
}

func TestSegmentNav(t *testing.T) {
	r, changed := ui.NewRouter("/inbox"), 0
	tt := open(t, func() { SegmentNav("Mail", r, mail).OnChange(tally(&changed)) }, 400, 100)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Sent")
	if r.Path() != "/sent" || changed != 1 {
		t.Errorf("path %q, changed %d", r.Path(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	r.Back()
	tt.Frame()
	if !tt.Checked("Inbox") || changed != 1 {
		t.Errorf("back: Inbox %v, changed %d", tt.Checked("Inbox"), changed)
	}
	panics(t, `navigation: SegmentNav "x" shows "/settings", under no page`, func() { SegmentNav("x", ui.NewRouter("/settings"), mail) })
	panics(t, `navigation: SegmentNav "x" lists "/a" twice`, func() { SegmentNav("x", ui.NewRouter("/a"), []Page{{"A", "/a"}, {"B", "/a"}}) })
}

func TestRouterTabs(t *testing.T) {
	r, changed := ui.NewRouter("/inbox"), 0
	tt := open(t, func() { RouterTabs("Mail", r, mail, pages).OnChange(tally(&changed)) }, 500, 300)
	uitest.Rests(t, tt, "RouterTabs")
	rest := uitest.Find(t, tt, "Inbox page")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Sent")
	tt.Advance(50 * time.Millisecond)
	if r.Path() != "/sent" || changed != 1 || uitest.Find(t, tt, "Sent page").X <= rest.X {
		t.Fatalf("path %q, changed %d, did not slide in from the end", r.Path(), changed)
	}
	uitest.Settles(t, tt, "slid")
	r.Back()
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if p := uitest.Find(t, tt, "Inbox page"); r.Path() != "/inbox" || p.X >= rest.X && p.W >= rest.W || !tt.Checked("Inbox") {
		t.Errorf("back to %q did not slide in from the start: %+v", r.Path(), p)
	}
	uitest.Cues(t, before, sound.Select)
	rr := ui.NewRouter("/inbox")
	tr := open(t, func() { RouterTabs("Mail", rr, mail, pages) }, 500, 300)
	tr.SetDirection(ui.RightToLeft)
	uitest.Rests(t, tr, "right to left")
	rest = uitest.Find(t, tr, "Inbox page")
	uitest.Click(t, tr, "Sent")
	tr.Advance(50 * time.Millisecond)
	if p := uitest.Find(t, tr, "Sent page"); p.X+p.W >= rest.X+rest.W-1 {
		t.Errorf("right to left: the next page did not come from the left: %+v", p)
	}
}
