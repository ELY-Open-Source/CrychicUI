package marketing

import (
	"slices"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func testPlans() []Plan {
	return []Plan{{ID: "starter", Name: "Starter", Features: []string{"1 kiln"}},
		{ID: "studio", Name: "Studio", Monthly: 24, Yearly: 19, Highlight: true, Badge: "Popular"},
		{ID: "coll", Name: "Collective", Monthly: 59, Yearly: 47}}
}

func TestPricingTablePick(t *testing.T) {
	plans, picked, yearly := lists(testPlans()...), sig("starter"), sig(false)
	tt := open(t, func() { PricingTable(plans, picked, PricingTableOptions{Yearly: yearly.Get}) }, 620, 600)
	shows(t, tt, "Free", "$24", "Current plan")
	clicked(t, tt, "Choose Studio", sound.Tap)
	holds(t, "picked", picked, "studio")
	yearly.Set(true)
	settled(tt)
	shows(t, tt, "$19")
	swapUnderPress(t, tt, "Choose Collective", func() {
		all := testPlans()
		all[0], all[2] = all[2], all[0]
		plans.Set(all)
	})
	holds(t, "picked by a reorder under the press", picked, "studio")
	refuses(t, "marketing: PricingTable needs plans and a picked name among them",
		func() { PricingTable(testPlans(), sig("gold"), PricingTableOptions{}) })
	refuses(t, `marketing: PricingTable plan "A" needs a name and prices of 0 to 1e9`,
		func() { PricingTable([]Plan{{ID: "a", Name: "A", Monthly: -1}}, sig(""), PricingTableOptions{}) })
}

func TestPricingCardCurrent(t *testing.T) {
	current, chosen := sig(true), 0
	tt := open(t, func() { PricingCard(testPlans()[1], func() { chosen++ }, PricingCardOptions{Current: current.Get}) }, 360, 500)
	clicked(t, tt, "Current plan")
	current.Set(false)
	tt.Frame()
	clicked(t, tt, "Choose Studio", sound.Tap)
	if chosen != 1 {
		t.Errorf("chosen %d times", chosen)
	}
	shows(t, tt, "Popular", "Get started")
}

func TestBillingSwitchRolls(t *testing.T) {
	yearly, perYear := sig(false), sig(228.0)
	tt := open(t, func() { BillingSwitch(24.0, perYear, yearly, BillingSwitchOptions{}) }, 420, 300)
	shows(t, tt, "Save 20%", "$24")
	clicked(t, tt, "Yearly", sound.Toggle)
	settled(tt)
	holds(t, "yearly", yearly, true)
	shows(t, tt, "$19", "$228 billed yearly")
	clicked(t, tt, "Yearly")
	perYear.Set(300)
	tt.Frame()
	if slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "Save") }) {
		t.Errorf("a dearer year shows a saving: %q", tt.Texts())
	}
	refuses(t, "marketing: BillingSwitch needs a yearly state and prices of at least 0.01, got 0 and 10",
		func() { BillingSwitch(0, 10, sig(false), BillingSwitchOptions{}) })
}

func TestBillingThumbSlides(t *testing.T) {
	yearly := sig(false)
	tt := open(t, func() { BillingSwitch(24, 228, yearly, BillingSwitchOptions{}) }, 420, 300)
	lit := func(name string) bool {
		a, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("no %s button", name)
		}
		// A side's lower middle, clear of its text.
		return tt.Image().RGBAAt(int(a.Bounds.X+a.Bounds.W/2), int(a.Bounds.Y+a.Bounds.H-3)) == tt.Image().RGBAAt(2, 2)
	}
	if !lit("Monthly") || lit("Yearly") {
		t.Errorf("monthly: thumb under Monthly %v, Yearly %v", lit("Monthly"), lit("Yearly"))
	}
	yearly.Set(true)
	settled(tt)
	if lit("Monthly") || !lit("Yearly") {
		t.Errorf("yearly: thumb under Monthly %v, Yearly %v", lit("Monthly"), lit("Yearly"))
	}
}

func TestPlanCompareMatrix(t *testing.T) {
	var plans []ComparePlan
	for _, n := range []string{"Starter", "Studio", "Collective", "Guild", "Campus", "Network"} {
		plans = append(plans, ComparePlan{n, n})
	}
	row := CompareRow{ID: "k", Feature: "Kilns", Cells: []Cell{{Text: "1"}, {Text: "3"}, {Included: true}, {}, {Text: "9"}, {Text: "Unlimited"}}}
	tt := open(t, func() { PlanCompare(plans, []CompareRow{row}, PlanCompareOptions{Highlight: "Studio"}) }, 320, 400)
	// Each plan column keeps its minimum; the matrix scrolls instead.
	if got := uitest.Find(t, tt, "Starter").W; got < 79.5 {
		t.Errorf("a narrow matrix squeezed Starter's column to %.1f", got)
	}
	uitest.Find(t, tt, "Included")
	refuses(t, `marketing: PlanCompare row "X" has 1 cells for 2 plans`, func() {
		PlanCompare([]ComparePlan{{"a", "A"}, {"b", "B"}}, []CompareRow{{ID: "x", Feature: "X", Cells: []Cell{{}}}}, PlanCompareOptions{})
	})
	refuses(t, `marketing: PlanCompare "Compare plans" needs 1 to 6 plans, rows and a highlight among the plans`, func() {
		PlanCompare([]ComparePlan{{"a", "A"}}, []CompareRow{{ID: "x", Feature: "X", Cells: []Cell{{}}}}, PlanCompareOptions{Highlight: "z"})
	})
}

func TestFAQOneOpen(t *testing.T) {
	items := []QA{{"book", "Can members book?", "Yes, they can."}, {"fees", "Any fees?", "None at all."}}
	at := sig("")
	tt := open(t, func() { FAQ(items, at, FAQOptions{}) }, 480, 500)
	clicked(t, tt, "Can members book?", sound.Toggle)
	settled(tt)
	holds(t, "open", at, "book")
	shows(t, tt, "Yes, they can.")
	uitest.Click(t, tt, "Any fees?")
	settled(tt)
	holds(t, "one open", at, "fees")
	hides(t, tt, "Yes, they can.")
	uitest.Click(t, tt, "Any fees?")
	holds(t, "closed", at, "")
	refuses(t, `marketing: FAQ question "Q" needs an answer`, func() { FAQ([]QA{{"q", "Q", ""}}, sig(""), FAQOptions{}) })
}

func TestCTAAction(t *testing.T) {
	acts := 0
	tt := open(t, func() { CTA("Fire up your studio", "Today.", "Start trial", func() { acts++ }, CTAOptions{}) }, 520, 400)
	clicked(t, tt, "Start trial", sound.Tap)
	if acts != 1 {
		t.Errorf("%d actions", acts)
	}
	refuses(t, `marketing: CTA "" needs a title and an action`, func() { CTA("", "", "Go", nothing, CTAOptions{}) })
}

func TestNewsletterSend(t *testing.T) {
	sends := 0
	tt := open(t, func() { Newsletter(sig(""), sig(false), func() { sends++ }, NewsletterOptions{}) }, 480, 400)
	typed(t, tt, "Email address", "maya")
	clicked(t, tt, "Subscribe")
	typed(t, tt, "Email address", "@kiln.co")
	clicked(t, tt, "Subscribe", sound.Success)
	shows(t, tt, "You're on the list")
	clicked(t, tt, "Subscribe")
	if sends != 1 {
		t.Errorf("sent %d times", sends)
	}
	typed(t, tt, "Email address", "x")
	hides(t, tt, "You're on the list")
}

func TestSiteFooterOpens(t *testing.T) {
	opened, changes := sig(""), 0
	cols := []FooterColumn{{ID: "p", Title: "Product", Links: []Link{{"f", "Features", "https://a.example/f"}, {"p", "Pricing", "https://a.example/p"}}}}
	tt := open(t, func() {
		SiteFooter("Glaze", cols, SiteFooterOptions{Opened: opened,
			Socials: []Social{{"b", "Blog feed", "rss", "https://a.example/rss"}}}).OnChange(func() { changes++ })
	}, 520, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Pricing")
	uitest.Click(t, tt, "Blog feed")
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	holds(t, "last opened", opened, "https://a.example/rss")
	if want := []string{"https://a.example/p", "https://a.example/rss"}; changes != 2 || !slices.Equal(tt.OpenedURLs(), want) {
		t.Errorf("%d changes, opened %q", changes, tt.OpenedURLs())
	}
	refuses(t, `marketing: SiteFooter link "F" needs a URL`, func() {
		SiteFooter("G", []FooterColumn{{ID: "p", Title: "P", Links: []Link{{"f", "F", ""}}}}, SiteFooterOptions{})
	})
}

func TestSiteNavFolds(t *testing.T) {
	links, active := navLinks("Features", "Pricing", "Customers", "Blog"), sig("Features")
	view := func() { SiteNav("Glaze", links, active, "Sign in", nothing, SiteNavOptions{}) }
	wide := open(t, view, 560, 300)
	if _, ok := wide.Find("Menu"); ok {
		t.Error("a wide bar shows the menu")
	}
	clicked(t, wide, "Pricing", sound.Tap)
	narrow := open(t, view, 320, 400)
	if _, ok := narrow.Find("Customers"); ok {
		t.Errorf("a narrow bar shows its links: %q", narrow.Texts())
	}
	clicked(t, narrow, "Menu", sound.Open)
	settled(narrow)
	uitest.Click(t, narrow, "Blog")
	holds(t, "active", active, "Blog")
	refuses(t, `marketing: SiteNav "G" needs links, an action and an active link among them`,
		func() { SiteNav("G", links, sig("X"), "Go", nothing, SiteNavOptions{}) })
}

func TestAnnouncePillTap(t *testing.T) {
	opens := 0
	tt := open(t, func() { AnnouncePill("New", "Kiln scheduling is here", func() { opens++ }) }, 420, 200)
	clicked(t, tt, "Kiln scheduling is here", sound.Tap)
	if opens != 1 {
		t.Errorf("opened %d times", opens)
	}
	refuses(t, `marketing: AnnouncePill "x" needs a tag and text`, func() { AnnouncePill("", "x", nothing) })
}

func TestWaitlistJoins(t *testing.T) {
	place, joins := sig(0), 0
	tt := open(t, func() {
		Waitlist(sig(""), place, func() { joins++ }, WaitlistOptions{Count: always(1204), Recent: []display.AvatarGroupItem{{ID: "m", Name: "Maya Chen"}}})
	}, 460, 500)
	shows(t, tt, "1,204 people waiting")
	typed(t, tt, "Email address", "maya@kiln.co")
	clicked(t, tt, "Join", sound.Success)
	settled(tt)
	holds(t, "place", place, 1205)
	if joins != 1 {
		t.Errorf("joined %d times", joins)
	}
	shows(t, tt, "#1,205", "1,205 people waiting")
	refuses(t, `marketing: Waitlist "Join the waitlist" needs state, a count of 0 to 1e12 and a place of 0 to count+1`,
		func() { Waitlist(sig(""), sig(9), nothing, WaitlistOptions{Count: always(2)}) })
}

func TestTeamGrid(t *testing.T) {
	tt := open(t, func() {
		Team([]Member{{ID: "m", Name: "Maya Chen", Role: "Founder"}, {ID: "j", Name: "Jonas Berg"}}, TeamOptions{Title: "Team"})
	}, 520, 400)
	shows(t, tt, "Maya Chen", "Founder")
	refuses(t, `marketing: Team item "A" is blank or repeated`,
		func() { Team([]Member{{ID: "a", Name: "A"}, {ID: "b", Name: "A"}}, TeamOptions{}) })
}
