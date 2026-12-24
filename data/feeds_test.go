package data

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestEmptyTable(t *testing.T) {
	clicks, clicked := count()
	tt := uitest.Open(t, func() { EmptyTable("People", nameAge, "No people yet", "Add person", clicked, EmptyTableOptions{}) }, 500, 300)
	if !tt.HasText("Name") || !tt.HasText("No people yet") {
		t.Fatalf("shows %q", tt.Texts())
	}
	uitest.Settles(t, tt, "message")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Add person")
	if *clicks != 1 {
		t.Errorf("clicked %d", *clicks)
	}
	uitest.Cues(t, before, sound.Tap)
	rejects(t, `data: EmptyTable "x" needs text and an action`, func() { EmptyTable("x", nameAge, "none", "", clicked, EmptyTableOptions{}) })
	defer func() {
		if recover() == nil {
			t.Error("bad icon did not panic")
		}
	}()
	ui.NewTester(func() { EmptyTable("x", nameAge, "none", "Add", clicked, EmptyTableOptions{Icon: "nope"}) }, 400, 300)
}

func TestLoadingTable(t *testing.T) {
	tt := uitest.Open(t, func() { LoadingTable("People", nameAge, 3) }, 500, 300)
	tt.Advance(time.Second)
	if !tt.HasText("Age") || !moving(tt) {
		t.Errorf("shows %q, sheen %v", tt.Texts(), moving(tt))
	}
	rejects(t, `data: LoadingTable "x" needs rows`, func() { LoadingTable("x", nameAge, 0) })
}

func TestStatList(t *testing.T) {
	stats := ui.NewSignalFunc([]Stat{{ID: "v", Label: "Visits", Value: 120}, {ID: "s", Label: "Sales", Value: 4, Unit: "orders"}}, nil)
	tt := uitest.Open(t, func() { StatList("Today", stats) }, 500, 300)
	uitest.Rests(t, tt, "stats")
	if !tt.HasText("120") || !tt.HasText("orders") {
		t.Fatalf("shows %q", tt.Texts())
	}
	stats.Set([]Stat{{ID: "v", Label: "Visits", Value: 121}, {ID: "s", Label: "Sales", Value: 4, Unit: "orders"}})
	tt.Frame()
	uitest.Settles(t, tt, "roll")
	if !tt.HasText("121") {
		t.Errorf("shows %q", tt.Texts())
	}
	rejects(t, `data: StatList "x" items need distinct text`, func() { StatList("x", []Stat{{ID: "1", Label: "a"}, {ID: "2", Label: "a"}}) })
}

func TestRankList(t *testing.T) {
	tt := uitest.Open(t, func() {
		RankList("Top pages", []Ranked{{"h", "Home", 10}, {"d", "Docs", 5}}, RankListOptions{})
	}, 600, 200)
	// At 150 ms the row shows; the bar still grows.
	tt.Advance(150 * time.Millisecond)
	early := band(tt, uitest.Find(t, tt, "Home"), s.Palette.Accent)
	uitest.Settles(t, tt, "bars")
	h, d := band(tt, uitest.Find(t, tt, "Home"), s.Palette.Accent), band(tt, uitest.Find(t, tt, "Docs"), s.Palette.Accent)
	if early == 0 || float64(early) > 0.8*float64(h) {
		t.Errorf("bar at 150 ms has %d of %d pixels; it should grow", early, h)
	}
	if r := float64(h) / float64(d); d == 0 || r < 1.6 || r > 2.4 {
		t.Errorf("bars %d and %d, want about 2:1", h, d)
	}
	for _, v := range []float64{-1, math.NaN(), math.Inf(1)} {
		rejects(t, `data: RankList "x" values must be finite and not negative`, func() { RankList("x", []Ranked{{"1", "a", v}}, RankListOptions{}) })
	}
}

func TestTimelineList(t *testing.T) {
	tt := uitest.Open(t, func() {
		TimelineList("History", []Moment{{"1", "Mar 2", "Founded", "Two people"}, {"2", "Jun 9", "Launched", ""}})
	}, 500, 300)
	if !tt.HasText("Launched") {
		t.Fatalf("shows %q", tt.Texts())
	}
	uitest.Settles(t, tt, "stagger")
	rejects(t, `data: TimelineList "x" moments need a date and title`, func() { TimelineList("x", []Moment{{ID: "1", Title: "a"}}) })
}

func TestLogList(t *testing.T) {
	var all []LogLine
	for i := range 200 {
		all = append(all, LogLine{fmt.Sprint(i), Level(i % 4), "12:00", fmt.Sprintf("line %d", i)})
	}
	log := ui.NewSignalFunc(all, nil)
	tt := uitest.Open(t, func() { LogList("Server", log, LogListOptions{}) }, 600, 400)
	uitest.Rests(t, tt, "log")
	if !tt.HasText("line 199") || tt.HasExactText("line 0") {
		t.Fatalf("not at the end: %q", tt.Texts())
	}
	log.Set(append(slices.Clone(all), LogLine{"new", LevelError, "12:01", "disk full"}))
	tt.Frame()
	if tinted(tt, uitest.Find(t, tt, "disk full"), s.Palette.Text) {
		t.Error("new line showed at full ink at once")
	}
	uitest.Settles(t, tt, "new line")
	if !tinted(tt, uitest.Find(t, tt, "disk full"), s.Palette.Text) || !tt.HasText("ERROR") {
		t.Errorf("new line did not fade in: %q", tt.Texts())
	}
	rejects(t, `data: LogList "x" has an unknown level`, func() { LogList("x", []LogLine{{ID: "1", Level: 9}}, LogListOptions{}) })
}

func TestLogListFadesIn(t *testing.T) {
	log := ui.NewSignalFunc([]LogLine{{"1", LevelInfo, "12:00", "booted"}}, nil)
	tt := uitest.Open(t, func() { LogList("Server", log, LogListOptions{}) }, 600, 400)
	uitest.Settles(t, tt, "log")
	log.Set(append(slices.Clone(log.Peek()), LogLine{"2", LevelWarn, "12:01", "slow disk"}))
	tt.Frame()
	if tinted(tt, uitest.Find(t, tt, "slow disk"), s.Palette.Text) {
		t.Error("new line showed at full ink at once")
	}
	uitest.Settles(t, tt, "fade")
	if !tinted(tt, uitest.Find(t, tt, "slow disk"), s.Palette.Text) {
		t.Error("new line never showed")
	}
}

func TestFeed(t *testing.T) {
	posts := ui.NewSignalFunc([]Post{{"1", "Hello", "first"}}, nil)
	before := uitest.Baseline()
	tt := uitest.Open(t, func() { Feed("News", posts) }, 500, 400)
	uitest.Rests(t, tt, "feed")
	uitest.Cues(t, before)
	posts.Set([]Post{{"2", "Update", "second"}, {"1", "Hello", "first"}})
	tt.Frame()
	if !tt.HasText("Update") {
		t.Fatalf("shows %q", tt.Texts())
	}
	uitest.Settles(t, tt, "slide")
	uitest.Cues(t, before, sound.Notify)
	rejects(t, `data: Feed "x" items need distinct text`, func() { Feed("x", []Post{{"1", "a", ""}, {"1", "b", ""}}) })
}
