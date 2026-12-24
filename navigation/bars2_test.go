package navigation

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// bare reports whether label's center shows the page.
func bare(t *testing.T, tt *ui.Tester, label string) bool {
	t.Helper()
	at, bg := middle(uitest.Find(t, tt, label)), ui.LightTheme().Background
	p := tt.Image().RGBAAt(int(at.X), int(at.Y))
	return p.R == bg.R && p.G == bg.G && p.B == bg.B
}

func TestSkipLink(t *testing.T) {
	var main ui.Element
	skips := 0
	tt := open(t, func() {
		ui.Column().Style(fill, s.Height(s.Fill)).Children(func() {
			SkipLink("Skip to content", func() ui.Element { return main }, SkipLinkOptions{OnSkip: tally(&skips)})
			main = ui.Column().Focusable().Label("Main").Style(s.Padding(80)).Children(func() { ui.Text("Body") })
		})
	}, 400, 300)
	uitest.Rests(t, tt, "SkipLink")
	if !bare(t, tt, "Skip to content") {
		t.Fatal("the link shows before it has focus")
	}
	top := uitest.Find(t, tt, "Main").Y
	if top >= 1 {
		t.Fatalf("the hidden link takes %v of room", top)
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	uitest.Settles(t, tt, "focus")
	if bare(t, tt, "Skip to content") || uitest.Find(t, tt, "Main").Y != 44 {
		t.Fatal("the focused link stays hidden")
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused("Main") || skips != 1 {
		t.Errorf("focus on the content %v, skips %d", tt.Focused("Main"), skips)
	}
	uitest.Cues(t, before, sound.Tap)
	panics(t, `navigation: SkipLink "Skip" needs a label and a target`, func() { SkipLink("Skip", nil, SkipLinkOptions{}) })
}

func TestPagerDots(t *testing.T) {
	page, changed := ui.NewSignal(0), 0
	tt := open(t, func() { PagerDots("Slides", page, 4, PagerDotsOptions{}).OnChange(tally(&changed)) }, 300, 100)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Page 3")
	if page.Peek() != 2 || changed != 1 || !moving(tt) {
		t.Fatalf("page %d, changed %d, widening %v", page.Peek(), changed, moving(tt))
	}
	uitest.Rests(t, tt, "PagerDots")
	if uitest.Find(t, tt, "Page 3").W <= uitest.Find(t, tt, "Page 1").W {
		t.Error("the active dot did not widen")
	}
	tt.Key(0, ui.KeyRight)
	if page.Peek() != 3 {
		t.Errorf("Right gave page %d", page.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	page.Set(0)
	uitest.Rests(t, tt, "from outside")
	if uitest.Find(t, tt, "Page 1").W <= uitest.Find(t, tt, "Page 4").W || changed != 2 {
		t.Errorf("from outside: dot 1 did not widen, changed %d", changed)
	}
	panics(t, `navigation: PagerDots "x" needs two pages and a current one`, func() { PagerDots("x", ui.NewSignal(0), 1, PagerDotsOptions{}) })
}

func TestPageIndicator(t *testing.T) {
	page, changed := ui.NewSignal(0), 0
	tt := open(t, func() { PageIndicator("Results", page, 10, PageIndicatorOptions{}).OnChange(tally(&changed)) }, 300, 100)
	if !tt.HasText("/ 10") {
		t.Fatalf("total %q", tt.Texts())
	}
	before := uitest.Baseline()
	for _, l := range []string{"Previous page", "Next page", "Next page", "Previous page"} {
		uitest.Click(t, tt, l)
	}
	if page.Peek() != 1 || changed != 3 {
		t.Errorf("page %d, changed %d", page.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	page.Set(6)
	tt.Frame()
	if !tt.HasExactText("7") || changed != 3 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
	panics(t, `navigation: PageIndicator "x" needs pages and a current one`, func() { PageIndicator("x", ui.NewSignal(10), 10, PageIndicatorOptions{}) })
}

// scrolled builds a tall scroll tracked by st beside extra.
func scrolled(st **ui.ScrollState, extra func(st *ui.ScrollState)) func() {
	return func() {
		*st = ui.NewScrollState()
		ui.Column().Style(fill, s.Height(s.Fill)).Children(func() {
			extra(*st)
			ui.ScrollView().Style(s.Height(200)).TrackScroll(*st).Label("Feed").Children(func() { ui.Box().Style(s.Size(200, 2000), s.NoShrink(true)) })
		})
	}
}

func scrollFeed(t *testing.T, tt *ui.Tester) {
	t.Helper()
	r := uitest.Find(t, tt, "Feed")
	tt.Scroll(ui.Point{X: r.X + 20, Y: r.Y + 20}, 0, 1000)
}

func TestToTop(t *testing.T) {
	var st *ui.ScrollState
	ups := 0
	tt := open(t, scrolled(&st, func(st *ui.ScrollState) { ToTop("Back to top", st, ToTopOptions{OnTop: tally(&ups)}) }), 300, 300)
	uitest.Rests(t, tt, "ToTop")
	if _, ok := tt.Find("Back to top"); ok {
		t.Fatal("shown at the top")
	}
	scrollFeed(t, tt)
	uitest.Rests(t, tt, "scrolled")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Back to top")
	uitest.Settles(t, tt, "back up")
	if ups != 1 || st.Y() != 0 {
		t.Errorf("clicks %d, y %v", ups, st.Y())
	}
	if _, ok := tt.Find("Back to top"); ok {
		t.Error("still shown at the top")
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestSectionSwitch(t *testing.T) {
	names := []string{"Day", "Week"}
	active, changed := ui.NewSignal("Day"), 0
	section := func(name string) { ui.Text("Section " + name) }
	tt := open(t, func() { SectionSwitch("Views", names, active, section).OnChange(tally(&changed)) }, 400, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Week")
	if active.Peek() != "Week" || changed != 1 || !moving(tt) {
		t.Fatalf("active %q, changed %d, sliding %v", active.Peek(), changed, moving(tt))
	}
	uitest.Rests(t, tt, "slide")
	if !tt.HasText("Section Week") || tt.HasText("Section Day") {
		t.Errorf("sections %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Select)
	active.Set("Day")
	uitest.Rests(t, tt, "from outside")
	if !tt.HasText("Section Day") || changed != 1 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
	panics(t, `navigation: SectionSwitch "x" needs sections`, func() { SectionSwitch("x", []string{"A"}, ui.NewSignal("A"), nil) })
}

func TestWizardNav(t *testing.T) {
	step, changed, done := ui.NewSignal(0), 0, 0
	tt := open(t, func() {
		WizardNav("Setup", step, 3, WizardNavOptions{OnFinish: tally(&done)}).OnChange(tally(&changed))
	}, 500, 100)
	before := uitest.Baseline()
	for _, l := range []string{"Back", "Next", "Next"} {
		uitest.Click(t, tt, l)
	}
	if step.Peek() != 2 || tt.HasText("Next") || !tt.HasText("Finish") {
		t.Fatalf("step %d, %q", step.Peek(), tt.Texts())
	}
	uitest.Click(t, tt, "Finish")
	uitest.Click(t, tt, "Back")
	if step.Peek() != 1 || changed != 3 || done != 1 {
		t.Errorf("step %d, changed %d, finished %d", step.Peek(), changed, done)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap, sound.Tap, sound.Tap)
	step.Set(2)
	tt.Frame()
	if !tt.HasText("Finish") || changed != 3 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
}

func TestFloatingNav(t *testing.T) {
	var st *ui.ScrollState
	active, changed := ui.NewSignal("Intro"), 0
	tt := open(t, scrolled(&st, func(st *ui.ScrollState) {
		FloatingNav("Sections", []string{"Intro", "Docs"}, active, st, FloatingNavOptions{}).OnChange(tally(&changed))
	}), 400, 300)
	uitest.Rests(t, tt, "FloatingNav")
	if tt.HasText("Docs") {
		t.Fatal("shown at the top")
	}
	scrollFeed(t, tt)
	if !tt.HasText("Docs") || !moving(tt) {
		t.Fatalf("did not slide in: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "slid in")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Docs")
	if active.Peek() != "Docs" || changed != 1 {
		t.Errorf("active %q, changed %d", active.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestStepperNav(t *testing.T) {
	current, changed := ui.NewSignal("plan"), 0
	steps := []Step{{"plan", "Plan", "Pick a plan"}, {"pay", "Pay", "Add a card"}, {"ship", "Ship", ""}}
	tt := open(t, func() { StepperNav("Order", steps, current).OnChange(tally(&changed)) }, 400, 400)
	if !tt.HasText("Add a card") {
		t.Fatalf("details %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Ship")
	if current.Peek() != "ship" || changed != 1 || !moving(tt) {
		t.Errorf("current %q, changed %d, filling %v", current.Peek(), changed, moving(tt))
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "StepperNav")
	if tt.HasExactText("1") || !tt.HasExactText("3") {
		t.Errorf("done steps keep their number: %q", tt.Texts())
	}
	current.Set("plan")
	uitest.Rests(t, tt, "from outside")
	if !tt.HasExactText("1") || changed != 1 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
	panics(t, `navigation: StepperNav "x" needs two steps and a current one`, func() { StepperNav("x", steps[:1], ui.NewSignal("plan")) })
}

func TestTabBarBadges(t *testing.T) {
	active, counts := ui.NewSignal("All"), ui.NewSignalFunc([]int{3, 12}, slices.Equal)
	tt := open(t, func() { TabBarBadges("Inbox", []string{"All", "Mentions"}, counts, active) }, 400, 100)
	uitest.Rests(t, tt, "TabBarBadges")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Mentions")
	if active.Peek() != "Mentions" {
		t.Errorf("active %q", active.Peek())
	}
	uitest.Rests(t, tt, "picked")
	counts.Set([]int{3, 13})
	tt.Frame()
	if !tt.HasText("13") || !moving(tt) {
		t.Error("the count did not roll")
	}
	uitest.Cues(t, before, sound.Select)
	short := `navigation: TabBarBadges "x" needs a count per tab`
	panics(t, short, func() { TabBarBadges("x", []string{"A", "B"}, []int{1}, ui.NewSignal("A")) })
	uitest.Panics(t, `navigation: TabBarBadges "Inbox" counts must not be negative`, func() { counts.Set([]int{3, -1}); tt.Frame() })
	counts.Set([]int{0, 0})
}
