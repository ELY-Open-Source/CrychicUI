package navigation

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func crumbs(names ...string) []Crumb {
	out := make([]Crumb, len(names))
	for i, n := range names {
		out[i] = Crumb{fmt.Sprint(i), n}
	}
	return out
}

func TestCrumbsFold(t *testing.T) {
	chosen, path := "", ui.NewSignalFunc(crumbs("Home", "Work", "Projects", "Crychic", "Docs", "Readme"), slices.Equal)
	pick := func(id string) { chosen = id }
	tt := open(t, func() { Crumbs("Path", path, pick, CrumbsOptions{}) }, 700, 100)
	if tt.HasText("Projects") || !tt.HasText("Docs") || !tt.HasText("Readme") {
		t.Fatalf("shown %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Home")
	if chosen != "0" {
		t.Errorf("chosen %q", chosen)
	}
	uitest.Click(t, tt, "More")
	if !slices.Equal(tt.Menu(), []string{"Work", "Projects", "Crychic"}) {
		t.Fatalf("menu %q", tt.Menu())
	}
	if err := tt.ChooseMenuItem("Projects"); err != nil {
		t.Fatal(err)
	}
	if chosen != "2" {
		t.Errorf("from the menu: chosen %q", chosen)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	path.Set(crumbs("Home", "Work", "Notes"))
	uitest.Rests(t, tt, "shorter")
	if !tt.HasText("Notes") || !tt.HasText("Work") || tt.HasText("…") {
		t.Errorf("a shorter path shows %q", tt.Texts())
	}
	panics(t, `navigation: Crumbs "x" needs a path, a chosen index or -1, and Max >= 3`, func() { Crumbs("x", crumbs("A"), pick, CrumbsOptions{Max: 2}) })
}

func TestPaginationSlots(t *testing.T) {
	for _, c := range []struct {
		page, pages int
		want        []int
	}{{1, 5, []int{1, 2, 3, 4, 5}}, {10, 20, []int{1, 0, 9, 10, 11, 0, 20}}, {2, 20, []int{1, 2, 3, 4, 5, 0, 20}},
		{19, 20, []int{1, 0, 16, 17, 18, 19, 20}}, {1, 1, []int{1}}} {
		if got := slots(c.page, c.pages); !slices.Equal(got, c.want) {
			t.Errorf("slots(%d, %d) = %v, want %v", c.page, c.pages, got, c.want)
		}
	}
	page, changed := ui.NewSignal(10), 0
	tt := open(t, func() { Pagination("Pages", page, 20, PaginationOptions{}).OnChange(tally(&changed)) }, 600, 100)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Page 11")
	if page.Peek() != 11 || changed != 1 || !moving(tt) {
		t.Errorf("page %d, changed %d, popping %v", page.Peek(), changed, moving(tt))
	}
	uitest.Click(t, tt, "Next")
	if page.Peek() != 12 {
		t.Errorf("next: page %d", page.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	uitest.Rests(t, tt, "Pagination")
	page.Set(1)
	tt.Frame()
	if !tt.Checked("Page 1") || changed != 2 {
		t.Errorf("from outside: page 1 %v, changed %d", tt.Checked("Page 1"), changed)
	}
	panics(t, `navigation: Pagination "x" needs a page from 1 to 3`, func() { Pagination("x", ui.NewSignal(0), 3, PaginationOptions{}) })
}

func TestPager(t *testing.T) {
	page, changed := ui.NewSignal(1), 0
	tt := open(t, func() { Pager("Pages", page, 5, PagerOptions{}).OnChange(tally(&changed)) }, 500, 100)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Next")
	if page.Peek() != 2 || changed != 1 || !tt.HasText("Page 2 of 5") {
		t.Errorf("page %d, changed %d, %q", page.Peek(), changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick)
	uitest.Rests(t, tt, "Pager")
	page.Set(5)
	tt.Frame()
	if !tt.HasText("Page 5 of 5") || changed != 1 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
}

// numbers are the first n whole numbers.
func numbers(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func self(i int) int { return i }

func TestLoadMore(t *testing.T) {
	shown, changed := ui.NewSignal(10), 0
	tt := open(t, func() {
		LoadMore("Posts", shown, numbers(25), self, func(i int) { ui.Text(fmt.Sprintf("Post %d", i)) }, LoadMoreOptions{}).OnChange(tally(&changed))
	}, 400, 1200)
	uitest.Rests(t, tt, "LoadMore")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Show more")
	if shown.Peek() != 20 || changed != 1 || !moving(tt) {
		t.Errorf("shown %d, changed %d, staggering %v", shown.Peek(), changed, moving(tt))
	}
	uitest.Rests(t, tt, "more")
	uitest.Click(t, tt, "Show more")
	uitest.Rests(t, tt, "the rest")
	if shown.Peek() != 25 || tt.HasText("Show more") || !tt.HasText("Post 24") {
		t.Errorf("shown %d, %q", shown.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	shown.Set(5)
	uitest.Rests(t, tt, "from outside")
	if tt.HasText("Post 24") || !tt.HasText("Show more") || changed != 2 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
}

func scrollDown(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Scroll(middle(uitest.Find(t, tt, "Feed")), 0, 5000)
	tt.Advance(time.Second)
}

func TestInfiniteListAsksOnce(t *testing.T) {
	list, loading, asks := ui.NewSignalFunc(numbers(30), slices.Equal), ui.NewSignal(false), 0
	tt := open(t, func() {
		InfiniteList("Feed", list, self, loading.Get, func(i int) { ui.Box().Style(s.Height(30)).Label(fmt.Sprintf("Row %d", i)) },
			func() { asks++; loading.Set(true) }, InfiniteListOptions{}).Style(s.Height(200))
	}, 300, 300)
	uitest.Rests(t, tt, "InfiniteList")
	if asks != 0 {
		t.Fatalf("asked %d times before scrolling", asks)
	}
	scrollDown(t, tt)
	if asks != 1 || !tt.HasText("Loading") {
		t.Fatalf("near the end: asks %d, %q", asks, tt.Texts())
	}
	tt.Advance(time.Second)
	if asks != 1 {
		t.Errorf("asked again: %d", asks)
	}
	list.Set(numbers(40))
	loading.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if asks != 1 {
		t.Errorf("asked for more while away from the end: %d", asks)
	}
	scrollDown(t, tt)
	if asks != 2 {
		t.Errorf("at the new end: asks %d", asks)
	}
	shortAsks := 0
	ts := open(t, func() {
		InfiniteList("Feed", numbers(2), self, nil, func(i int) { ui.Box().Style(s.Height(30)) }, func() { shortAsks++ }, InfiniteListOptions{}).
			Style(s.Height(200))
	}, 300, 300)
	ts.Advance(time.Second)
	if shortAsks != 1 {
		t.Errorf("a short list asked %d times", shortAsks)
	}
}

func TestInfiniteListRowsFromAClick(t *testing.T) {
	list, loading, asks := ui.NewSignalFunc(numbers(30), slices.Equal), ui.NewSignal(false), 0
	tt := open(t, func() {
		ui.Column().Children(func() {
			ui.ButtonBase().Label("Done").Style(s.Size(40, 20)).OnClick(func() {
				list.Set(numbers(len(list.Peek()) + 10))
				loading.Set(false)
			})
			InfiniteList("Feed", list, self, loading.Get, func(int) { ui.Box().Style(s.Height(30)) },
				func() { asks++; loading.Set(true) }, InfiniteListOptions{}).Style(s.Height(200))
		})
	}, 300, 300)
	uitest.Rests(t, tt, "InfiniteList")
	scrollDown(t, tt)
	uitest.Click(t, tt, "Done")
	tt.Advance(time.Second)
	if asks != 1 || len(list.Peek()) != 40 {
		t.Errorf("rows added by a click: asks %d, count %d", asks, len(list.Peek()))
	}
}

func TestSteps(t *testing.T) {
	current, changed := ui.NewSignal("Cart"), 0
	tt := open(t, func() { Steps("Checkout", []string{"Cart", "Address", "Pay"}, current).OnChange(tally(&changed)) }, 600, 150)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Pay")
	if current.Peek() != "Pay" || changed != 1 || !moving(tt) {
		t.Errorf("current %q, changed %d, filling %v", current.Peek(), changed, moving(tt))
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "Steps")
	current.Set("Address")
	uitest.Rests(t, tt, "from outside")
	if tt.HasExactText("1") || !tt.HasExactText("2") || changed != 1 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
	panics(t, `navigation: Steps "x" needs two steps and a current one`, func() { Steps("x", []string{"A"}, ui.NewSignal("A")) })
}
