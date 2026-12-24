package marketing

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestHistoryAndSteps(t *testing.T) {
	tt := open(t, func() {
		History([]Milestone{{ID: "a", Year: "2019", Title: "Founded"}, {ID: "b", Year: "2023", Title: "500 studios", Icon: "users"}}, HistoryOptions{})
		HowItWorks([]HowStep{{ID: "a", Title: "Add", Icon: "store"}, {ID: "i", Title: "Invite", Icon: "users"},
			{ID: "b", Title: "Book", Icon: "flame"}}, HowItWorksOptions{})
	}, 520, 700)
	shows(t, tt, "2019", "Founded", "1", "2", "3", "Book")
	refuses(t, `marketing: History "Kiln log" milestone "x" needs a year and a title`,
		func() { History([]Milestone{{Title: "x"}}, HistoryOptions{Title: "Kiln log"}) })
	refuses(t, `marketing: HowItWorks "" needs 2 to 6 steps, got 1`,
		func() { HowItWorks([]HowStep{{Title: "Add", Icon: "store"}}, HowItWorksOptions{}) })
	refuses(t, `marketing: HowItWorks item "Add" is blank or repeated`, func() {
		HowItWorks([]HowStep{{ID: "a", Title: "Add", Icon: "store"}, {ID: "b", Title: "Add", Icon: "users"}}, HowItWorksOptions{})
	})
}

func testApps() []Integration {
	return []Integration{{ID: "till", Name: "Tillpoint", Icon: "credit-card", Connected: true}, {ID: "day", Name: "Daybook", Icon: "calendar"},
		{ID: "post", Name: "Postbox", Icon: "mail"}}
}

func TestIntegrationsOpen(t *testing.T) {
	apps, opened, changes := lists(testApps()...), sig(""), 0
	tt := open(t, func() { Integrations(apps, opened, IntegrationsOptions{}).OnChange(func() { changes++ }) }, 520, 600)
	shows(t, tt, "Connected")
	clicked(t, tt, "Daybook", sound.Tap)
	holds(t, "opened", opened, "day")
	if changes != 1 {
		t.Errorf("opened after %d changes", changes)
	}
	clicked(t, tt, "Daybook", sound.Tap)
	if changes != 1 {
		t.Errorf("reopening the same app reported %d changes", changes)
	}
	opened.Set("")
	settled(tt)
	swapUnderPress(t, tt, "Daybook", func() {
		all := testApps()
		all[0], all[1] = all[1], all[0]
		apps.Set(all)
	})
	if opened.Peek() == "till" {
		t.Error("a reorder under the press opened the app that slid in")
	}
	refuses(t, `marketing: Integrations "" needs apps and an opened app among them`,
		func() { Integrations(testApps(), sig("nope"), IntegrationsOptions{}) })
}

func TestVersusAndCase(t *testing.T) {
	read := 0
	tt := open(t, func() {
		VersusTable("Glaze", "Sheets", []Versus{{ID: "k", Feature: "Kiln booking", Us: true}, {ID: "f", Feature: "Free", Us: true, Them: true}},
			VersusTableOptions{})
		CaseStudy(Case{Company: "Riverbend", Icon: "flame", Quote: "No double bookings.", Name: "Priya Nair",
			Metrics: []Metric{{ID: "f", Value: "+38%", Label: "fill rate"}}}, func() { read++ }, CaseStudyOptions{})
	}, 520, 800)
	shows(t, tt, "Glaze", "Sheets", "Kiln booking", "+38%", "fill rate")
	clicked(t, tt, "Read the story", sound.Tap)
	if read != 1 {
		t.Errorf("read %d times", read)
	}
	refuses(t, `marketing: VersusTable "" needs two different names and rows`,
		func() { VersusTable("A", "A", []Versus{{ID: "x", Feature: "x"}}, VersusTableOptions{}) })
	five := make([]Metric, 5)
	for i := range five {
		five[i] = Metric{ID: string(rune('a' + i)), Value: "1", Label: "x"}
	}
	refuses(t, `marketing: CaseStudy "Riverbend" needs an icon, a quote, a name and 1 to 4 metrics`, func() {
		CaseStudy(Case{Company: "Riverbend", Icon: "flame", Quote: "q", Name: "n", Metrics: five}, nothing, CaseStudyOptions{})
	})
}

func testPosts() []Post {
	d := time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)
	return []Post{{ID: "plan", Title: "Plan a firing", Author: "Maya Chen", Date: d, Minutes: 6, Tag: "Guides"},
		{ID: "price", Title: "Pricing", Author: "Lucas Martin", Date: d, Minutes: 1},
		{ID: "tags", Title: "Shelf tags", Author: "Daniel Okafor", Date: d}}
}

func TestBlogCardAndByline(t *testing.T) {
	opens := 0
	tt := open(t, func() {
		BlogCard(testPosts()[0], func() { opens++ }, BlogCardOptions{})
		Byline("Daniel Okafor", nil, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), BylineOptions{Role: "Engineering", Minutes: 8})
	}, 400, 700)
	shows(t, tt, "6 min read", "Oct 14, 2026", "8 min read", "Oct 1, 2026", "Engineering")
	clicked(t, tt, "Plan a firing", sound.Tap)
	if opens != 1 {
		t.Errorf("opened %d times", opens)
	}
	refuses(t, `marketing: BlogCard post "Plan a firing" needs an author, a date and 0 to 600 minutes`,
		func() { BlogCard(Post{Title: "Plan a firing", Author: "M"}, nothing, BlogCardOptions{}) })
	refuses(t, `marketing: Byline "Daniel" needs a date and 0 to 600 minutes`,
		func() { Byline("Daniel", nil, time.Time{}, BylineOptions{}) })
}

func TestBlogListOpens(t *testing.T) {
	posts, opened := lists(testPosts()...), sig("")
	tt := open(t, func() { BlogList(posts, opened, BlogListOptions{}) }, 480, 600)
	hides(t, tt, "0 min read")
	clicked(t, tt, "Pricing", sound.Tap)
	holds(t, "opened", opened, "price")
	opened.Set("")
	settled(tt)
	swapUnderPress(t, tt, "Pricing", func() {
		all := testPosts()
		all[0], all[1] = all[1], all[0]
		posts.Set(all)
	})
	if opened.Peek() == "plan" {
		t.Error("a reorder under the press opened the post that slid in")
	}
	shows(t, open(t, func() { BlogList([]Post{}, sig(""), BlogListOptions{}) }, 480, 400), "No posts yet")
	refuses(t, `marketing: BlogList item "Plan a firing" is blank or repeated`,
		func() { BlogList(append(testPosts(), testPosts()[0]), sig(""), BlogListOptions{}) })
}

func TestChangelogAndRoadmap(t *testing.T) {
	d := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	tt := open(t, func() {
		Changelog([]Release{{ID: "4", Version: "2.4.0", Date: d, Changes: []Change{{ID: "w", Kind: ChangeNew, Text: "Waitlists"},
			{ID: "i", Kind: ChangeFixed, Text: "Invoices"}}},
			{ID: "3", Version: "2.3.0", Date: d, Changes: []Change{{ID: "f", Kind: ChangeImproved, Text: "Faster"}}}}, ChangelogOptions{})
		PublicRoadmap([]RoadItem{{ID: "a", Title: "Splits", Votes: 1}, {ID: "b", Title: "Sync", Stage: RoadBuilding, Votes: 211}}, PublicRoadmapOptions{})
	}, 520, 1200)
	shows(t, tt, "New", "Fixed", "Improved", "Latest", "1 vote", "211 votes", "Nothing here yet")
	hides(t, tt, "0 votes")
	if n := count(tt, "Latest"); n != 1 {
		t.Errorf("%d releases marked latest", n)
	}
	refuses(t, `marketing: Changelog release "1" has a change without a known kind or text`, func() {
		Changelog([]Release{{ID: "1", Version: "1", Date: d, Changes: []Change{{ID: "x", Kind: 3, Text: "x"}}}}, ChangelogOptions{})
	})
	refuses(t, `marketing: PublicRoadmap "" item "x" needs a known stage and votes of 0 or more`,
		func() { PublicRoadmap([]RoadItem{{ID: "x", Title: "x", Stage: 3}}, PublicRoadmapOptions{}) })
}

func TestTwinIDsPanic(t *testing.T) {
	refuses(t, `marketing: Integrations "" duplicate key a (keys must be unique)`, func() {
		Integrations([]Integration{{ID: "a", Name: "A", Icon: "mail"}, {ID: "a", Name: "B", Icon: "mail"}}, sig(""), IntegrationsOptions{})
	})
	refuses(t, `marketing: PricingTable duplicate key a (keys must be unique)`,
		func() {
			PricingTable([]Plan{{ID: "a", Name: "A"}, {ID: "a", Name: "B"}}, sig(""), PricingTableOptions{})
		})
	refuses(t, `marketing: FAQ "Frequently asked questions" duplicate key a (keys must be unique)`,
		func() { FAQ([]QA{{"a", "A", "x"}, {"a", "B", "x"}}, sig(""), FAQOptions{}) })
}

func TestSetFromOutside(t *testing.T) {
	picked, changes := sig("starter"), 0
	tt := open(t, func() { PricingTable(testPlans(), picked, PricingTableOptions{}).OnChange(func() { changes++ }) }, 620, 600)
	before := uitest.Baseline()
	picked.Set("studio")
	settled(tt)
	uitest.Cues(t, before)
	if _, ok := tt.Find("Choose Starter"); !ok || changes != 0 {
		t.Errorf("an outside pick made %d changes: %q", changes, tt.Texts())
	}
	uitest.Panics(t, "marketing: PricingTable needs plans and a picked name among them", func() {
		bad := ui.NewTester(func() { PricingTable(testPlans(), picked, PricingTableOptions{}) }, 620, 600)
		picked.Set("gold")
		bad.Frame()
	})
	picked.Set("studio")
}
