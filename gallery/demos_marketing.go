package gallery

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/marketing"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var marketingEntries = []Entry{
	{ID: 1391, Name: "Hero", Category: "marketing", Summary: "Headline, text, actions; rises in; cue Tap.", Demo: demoMarketingHero},
	{ID: 1392, Name: "HeroSplit", Category: "marketing", Summary: "Hero with media beside.", Demo: demoMarketingHeroSplit},
	{ID: 1393, Name: "FeatureGrid", Category: "marketing", Summary: "Features in a grid; stagger in.", Demo: demoMarketingFeatureGrid},
	{ID: 1394, Name: "FeatureRow", Category: "marketing", Summary: "Text beside media, alternating.", Demo: demoMarketingFeatureRow},
	{ID: 1395, Name: "BentoFeatures", Category: "marketing", Summary: "Features in bento tiles.", Demo: demoMarketingBento},
	{ID: 1396, Name: "LogoCloud", Category: "marketing", Summary: "Customer logos row scrolling.", Demo: demoMarketingLogoCloud},
	{ID: 1397, Name: "StatsBand", Category: "marketing", Summary: "Big numbers counting up.", Demo: demoMarketingStatsBand},
	{ID: 1398, Name: "Testimonials", Category: "marketing", Summary: "Quotes carousel; cue Swipe.", Demo: demoMarketingTestimonials},
	{ID: 1399, Name: "PricingTable", Category: "marketing", Summary: "Plans with features; cue Tap.", Demo: demoMarketingPricingTable},
	{ID: 1400, Name: "PricingCard", Category: "marketing", Summary: "One plan card with highlight.", Demo: demoMarketingPricingCard},
	{ID: 1401, Name: "BillingSwitch", Category: "marketing", Summary: "Monthly and yearly with saving; prices roll; cue Toggle.", Demo: demoMarketingBillingSwitch},
	{ID: 1402, Name: "PlanCompare", Category: "marketing", Summary: "Feature matrix.", Demo: demoMarketingPlanCompare},
	{ID: 1403, Name: "FAQ", Category: "marketing", Summary: "Questions that open; cue Toggle.", Demo: demoMarketingFAQ},
	{ID: 1404, Name: "CTA", Category: "marketing", Summary: "Call to action band; cue Tap.", Demo: demoMarketingCTA},
	{ID: 1405, Name: "Newsletter", Category: "marketing", Summary: "Email signup band; cue Success.", Demo: demoMarketingNewsletter},
	{ID: 1406, Name: "SiteFooter", Category: "marketing", Summary: "Columns, socials, legal.", Demo: demoMarketingSiteFooter},
	{ID: 1407, Name: "SiteNav", Category: "marketing", Summary: "Marketing navbar with menu; cue Open.", Demo: demoMarketingSiteNav},
	{ID: 1408, Name: "AnnouncePill", Category: "marketing", Summary: "\"New\" pill link; cue Tap.", Demo: demoMarketingAnnouncePill},
	{ID: 1409, Name: "Waitlist", Category: "marketing", Summary: "Waitlist signup with position; cue Success.", Demo: demoMarketingWaitlist},
	{ID: 1410, Name: "Team", Category: "marketing", Summary: "Team grid.", Demo: demoMarketingTeam},
}

func init() { register(marketingEntries...) }

func demoMarketingHero(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.Hero("Run your ceramics studio in one place",
			"Glaze books classes, schedules the kiln and bills members, so you can get back to the wheel.",
			"Start free trial", "Book a demo", func() { log("start trial") }, func() { log("book demo") },
			marketing.HeroOptions{Eyebrow: func() string { return "New: kiln scheduling" }})
	})
}

func demoMarketingHeroSplit(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.HeroSplit("Every firing, on schedule", "Members book shelf space and see when their pieces come out of the kiln.",
			"See how it works", productShots()[1], func() { log("see how it works") },
			marketing.HeroSplitOptions{Eyebrow: func() string { return "Kiln scheduling" },
				Points: []string{"Bisque and glaze loads", "Shelf space per member", "Text when pieces are ready"}})
	})
}

func demoMarketingFeatureGrid(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.FeatureGrid([]marketing.Feature{
			{ID: "kiln-schedule", Icon: "flame", Title: "Kiln schedule", Text: "Plan bisque and glaze loads by cone and shelf."},
			{ID: "class-bookings", Icon: "calendar-check", Title: "Class bookings", Text: "Wheel and handbuilding classes with waitlists."},
			{ID: "member-billing", Icon: "credit-card", Title: "Member billing", Text: "Monthly plans, clay fees and studio credit."},
			{ID: "glaze-library", Icon: "palette", Title: "Glaze library", Text: "Recipes, test tiles and photos in one place."},
		}, marketing.FeatureGridOptions{Title: "Built for clay studios", Text: "Everything a shared studio runs on, without the spreadsheet."})
	})
}

func demoMarketingFeatureRow(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.FeatureRow([]marketing.Showcase{
			{ID: "fill-every-wheel", Eyebrow: "Classes", Title: "Fill every wheel", Text: "Open a class, share the link and let the waitlist fill gaps.",
				Points: []string{"Automatic waitlist", "Reminders the day before"}, Media: productShots()[5]},
			{ID: "know-who-is", Eyebrow: "Members", Title: "Know who is firing what", Text: "Each member sees their shelf, their pieces and their balance.",
				Points: []string{"Shelf tags by member", "Clay and firing fees"}, Media: productShots()[3]},
		}, marketing.FeatureRowOptions{})
	})
}

func demoMarketingBento(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.BentoFeatures([]marketing.Bento{
			{ID: "kiln-log", Icon: "flame", Title: "Kiln log", Text: "Every firing with cone, load and notes.", Wide: true, Media: productShots()[4]},
			{ID: "member-portal", Icon: "users", Title: "Member portal", Text: "Bookings, shelves and invoices."},
			{ID: "studio-reports", Icon: "chart-line", Title: "Studio reports", Text: "Classes, revenue and clay use."},
			{ID: "glaze-tests", Icon: "palette", Title: "Glaze tests", Text: "Photo every test tile and share recipes with the studio.", Wide: true},
		}, marketing.BentoFeaturesOptions{Title: "One place for the whole studio"})
	})
}

func demoMarketingLogoCloud(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.LogoCloud([]marketing.Logo{{ID: "clayworks", Name: "Clayworks", Icon: "flame"}, {ID: "greenware", Name: "Greenware", Icon: "leaf"},
			{ID: "ridgeline", Name: "Ridgeline", Icon: "mountain"}, {ID: "tidal-clay", Name: "Tidal Clay", Icon: "waves"}, {ID: "sunfire", Name: "Sunfire", Icon: "sun"},
			{ID: "featherstone", Name: "Featherstone", Icon: "feather"}}, marketing.LogoCloudOptions{})
	})
}

func demoMarketingStatsBand(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.StatsBand([]marketing.Stat{{ID: "studios", Value: 1240, Suffix: "+", Label: "Studios"},
			{ID: "firings-logged", Value: 3.2, Decimals: 1, Suffix: "M", Label: "Firings logged"}, {ID: "average-rating", Value: 4.9, Decimals: 1, Suffix: "/5", Label: "Average rating"}},
			marketing.StatsBandOptions{Title: "Studios fire with Glaze"})
	})
}

func demoMarketingTestimonials(log func(string)) {
	at, quotes := ui.NewSignal("priya-nair"), []marketing.Quote{
		{ID: "priya-nair", Text: "We stopped double-booking the kiln the week we switched. Members love seeing when their pieces are done.",
			Name: "Priya Nair", Role: "Owner, Kiln & Co.", Rating: 5},
		{ID: "daniel-okafor", Text: "Class waitlists fill themselves now. I spend Sunday nights throwing instead of answering emails.",
			Name: "Daniel Okafor", Role: "Teacher, Ridgeline Clay", Rating: 5},
		{ID: "sofia-rossi", Text: "The glaze library alone was worth it. Every test tile has a photo and a recipe.",
			Name: "Sofia Rossi", Role: "Glaze lead, Tidal Clay", Rating: 4},
	}
	ui.Column().Style(s.Width(480)).Children(func() {
		marketing.Testimonials(quotes, at, marketing.TestimonialsOptions{Title: func() string { return "Loved by studio owners" }}).OnChange(func() {
			i := slices.IndexFunc(quotes, func(q marketing.Quote) bool { return q.ID == at.Peek() })
			log(fmt.Sprintf("quote %d", i+1))
		})
	})
}

var demoPlans = []marketing.Plan{
	{ID: "starter", Name: "Starter", Text: "For a home studio.", Features: []string{"1 kiln", "20 members", "Class bookings"}},
	{ID: "studio", Name: "Studio", Text: "For a busy shared studio.", Monthly: 24, Yearly: 19, Highlight: true, Badge: "Most popular",
		Features: []string{"3 kilns", "150 members", "Member billing", "Glaze library"}},
	{ID: "collective", Name: "Collective", Text: "For studios with several sites.", Monthly: 59, Yearly: 47,
		Features: []string{"Unlimited kilns", "Unlimited members", "Reports", "Priority help"}},
}

func demoMarketingPricingTable(log func(string)) {
	picked := ui.NewSignal("starter")
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.PricingTable(demoPlans, picked, marketing.PricingTableOptions{}).OnChange(func() {
			i := slices.IndexFunc(demoPlans, func(p marketing.Plan) bool { return p.ID == picked.Peek() })
			log("plan " + demoPlans[i].Name)
		})
	})
}

func demoMarketingPricingCard(log func(string)) {
	ui.Column().Style(s.Width(340)).Children(func() {
		marketing.PricingCard(demoPlans[1], func() { log("chose Studio") },
			marketing.PricingCardOptions{Yearly: func() bool { return true }})
	})
}

func demoMarketingBillingSwitch(log func(string)) {
	yearly := ui.NewSignal(false)
	ui.Column().Style(s.Width(400)).Children(func() {
		marketing.BillingSwitch(24, 228, yearly, marketing.BillingSwitchOptions{}).OnChange(func() {
			log(fmt.Sprintf("yearly %v", yearly.Peek()))
		})
	})
}

func demoMarketingPlanCompare(log func(string)) {
	yes, no := marketing.Cell{Included: true}, marketing.Cell{}
	plans := []marketing.ComparePlan{{ID: "starter", Name: "Starter"}, {ID: "studio", Name: "Studio"}, {ID: "collective", Name: "Collective"}}
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.PlanCompare(plans, []marketing.CompareRow{
			{ID: "kilns", Feature: "Kilns", Cells: []marketing.Cell{{Text: "1"}, {Text: "3"}, {Text: "Unlimited"}}},
			{ID: "members", Feature: "Members", Cells: []marketing.Cell{{Text: "20"}, {Text: "150"}, {Text: "Unlimited"}}},
			{ID: "class-bookings", Feature: "Class bookings", Cells: []marketing.Cell{yes, yes, yes}},
			{ID: "member-billing", Feature: "Member billing", Cells: []marketing.Cell{no, yes, yes}},
			{ID: "glaze-library", Feature: "Glaze library", Cells: []marketing.Cell{no, yes, yes}},
			{ID: "reports", Feature: "Reports", Cells: []marketing.Cell{no, no, yes}},
		}, marketing.PlanCompareOptions{Highlight: "studio"})
	})
}
