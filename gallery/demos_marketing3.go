package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/marketing"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var marketingEntries2 = []Entry{
	{ID: 1411, Name: "History", Category: "marketing", Summary: "Company timeline.", Demo: demoMarketingHistory},
	{ID: 1412, Name: "HowItWorks", Category: "marketing", Summary: "Numbered steps.", Demo: demoMarketingHowItWorks},
	{ID: 1413, Name: "Integrations", Category: "marketing", Summary: "Integration tiles; cue Tap.", Demo: demoMarketingIntegrations},
	{ID: 1414, Name: "VersusTable", Category: "marketing", Summary: "Us versus them.", Demo: demoMarketingVersusTable},
	{ID: 1415, Name: "CaseStudy", Category: "marketing", Summary: "Case study card; cue Tap.", Demo: demoMarketingCaseStudy},
	{ID: 1416, Name: "BlogCard", Category: "marketing", Summary: "Post card with cover; cue Tap.", Demo: demoMarketingBlogCard},
	{ID: 1417, Name: "BlogList", Category: "marketing", Summary: "Posts list; cue Tap.", Demo: demoMarketingBlogList},
	{ID: 1418, Name: "Byline", Category: "marketing", Summary: "Author and date.", Demo: demoMarketingByline},
	{ID: 1419, Name: "Changelog", Category: "marketing", Summary: "Release notes entries.", Demo: demoMarketingChangelog},
	{ID: 1420, Name: "PublicRoadmap", Category: "marketing", Summary: "Planned, in progress, done.", Demo: demoMarketingPublicRoadmap},
	{ID: 1421, Name: "CookieBanner", Category: "marketing", Summary: "Accept and settings; cue Tap.", Demo: demoMarketingCookieBanner},
	{ID: 1422, Name: "ContactSection", Category: "marketing", Summary: "Contact info and form; cue Success.", Demo: demoMarketingContactSection},
	{ID: 1423, Name: "SocialProof", Category: "marketing", Summary: "Avatars and \"loved by\" count.", Demo: demoMarketingSocialProof},
	{ID: 1424, Name: "AppRating", Category: "marketing", Summary: "Store rating summary.", Demo: demoMarketingAppRating},
	{ID: 1425, Name: "Download", Category: "marketing", Summary: "Download for platforms; cue Tap.", Demo: demoMarketingDownload},
	{ID: 1426, Name: "PromoBanner", Category: "marketing", Summary: "Promo strip with code copy; cue Pop.", Demo: demoMarketingPromoBanner},
	{ID: 1427, Name: "LaunchCountdown", Category: "marketing", Summary: "Launch countdown.", Demo: demoMarketingLaunchCountdown},
	{ID: 1428, Name: "Awards", Category: "marketing", Summary: "Award badges row.", Demo: demoMarketingAwards},
	{ID: 1429, Name: "Partners", Category: "marketing", Summary: "Partner tiers.", Demo: demoMarketingPartners},
	{ID: 1430, Name: "Careers", Category: "marketing", Summary: "Open roles list; cue Tap.", Demo: demoMarketingCareers},
}

func init() { register(marketingEntries2...) }

func demoMarketingHistory(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		marketing.History([]marketing.Milestone{
			{ID: "2019", Year: "2019", Title: "Started in a shared studio in Portland", Text: "Maya kept the kiln schedule on a whiteboard until it ran out of room.", Icon: "flag"},
			{ID: "2021", Year: "2021", Title: "Kiln scheduling ships", Text: "Members book shelf space and get a text when the firing is done.", Icon: "flame"},
			{ID: "2023", Year: "2023", Title: "500 studios on Glaze", Text: "Classes, waitlists and member billing in one place.", Icon: "users"},
			{ID: "2025", Year: "2025", Title: "Member billing and payouts", Icon: "credit-card"},
			{ID: "2026", Year: "2026", Title: "Glaze for co-ops", Text: "Shared billing for studios run by their members.", Icon: "sparkles"},
		}, marketing.HistoryOptions{Title: "From one studio to a thousand"})
	})
}

func demoMarketingHowItWorks(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.HowItWorks([]marketing.HowStep{
			{ID: "add-your-studio", Title: "Add your studio", Text: "Kilns, shelves and class rooms in five minutes.", Icon: "store"},
			{ID: "invite-members", Title: "Invite members", Text: "They pick a plan and pay online.", Icon: "users"},
			{ID: "book-the-kiln", Title: "Book the kiln", Text: "Loads fill by cone and everyone sees the plan.", Icon: "flame"},
		}, marketing.HowItWorksOptions{Title: "How Glaze works", Text: "Three steps from whiteboard to calendar."})
	})
}

func demoMarketingIntegrations(log func(string)) {
	opened, apps := ui.NewSignal(""), []marketing.Integration{
		{ID: "tillpoint", Name: "Tillpoint", Text: "Card payments at the studio counter.", Icon: "credit-card", Connected: true},
		{ID: "daybook", Name: "Daybook", Text: "Classes on members' calendars.", Icon: "calendar", Connected: true},
		{ID: "postbox", Name: "Postbox", Text: "Newsletters to every member.", Icon: "mail"},
		{ID: "bookkeep", Name: "Bookkeep", Text: "Invoices straight to your books.", Icon: "receipt"},
	}
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.Integrations(apps, opened, marketing.IntegrationsOptions{Title: func() string { return "Works with your tools" }}).OnChange(func() {
			i := slices.IndexFunc(apps, func(a marketing.Integration) bool { return a.ID == opened.Peek() })
			log("opened " + apps[i].Name)
		})
	})
}

func demoMarketingVersusTable(log func(string)) {
	ui.Column().Style(s.Width(440)).Children(func() {
		marketing.VersusTable("Glaze", "Spreadsheets", []marketing.Versus{
			{ID: "members-book-the", Feature: "Members book the kiln themselves", Us: true},
			{ID: "class-waitlists-fill", Feature: "Class waitlists fill cancelled seats", Us: true},
			{ID: "monthly-member-billing", Feature: "Monthly member billing", Us: true},
			{ID: "shelf-tags-with", Feature: "Shelf tags with QR codes", Us: true},
			{ID: "free-to-start", Feature: "Free to start", Us: true, Them: true},
		}, marketing.VersusTableOptions{Title: "Glaze versus the spreadsheet"})
	})
}

func demoMarketingCaseStudy(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() {
		marketing.CaseStudy(marketing.Case{Company: "Riverbend Clay Co.", Icon: "flame",
			Quote: "We stopped double-booking the kiln the week we switched. Members love seeing when their pieces are ready.",
			Name:  "Priya Nair", Role: "Owner, Riverbend Clay Co.", Cover: func() *ui.Bitmap { return productShots()[3] },
			Metrics: []marketing.Metric{{ID: "class-fill-rate", Value: "+38%", Label: "class fill rate"}, {ID: "admin-saved-weekly", Value: "6 h", Label: "admin saved weekly"},
				{ID: "double-bookings", Value: "0", Label: "double bookings"}}}, func() { log("read story") }, marketing.CaseStudyOptions{})
	})
}

// demoPosts are the studio blog's posts.
func demoPosts() []marketing.Post {
	day := func(d int) time.Time { return time.Date(2026, 10, d, 9, 0, 0, 0, time.UTC) }
	return []marketing.Post{
		{ID: "how-to-plan", Title: "How to plan a glaze firing for forty members", Excerpt: "Cone charts, shelf maps and the one message that stops the 9 pm questions.",
			Tag: "Guides", Author: "Maya Chen", Cover: productShots()[5], Date: day(14), Minutes: 6},
		{ID: "pricing-a-membership", Title: "Pricing a membership that covers the kiln", Tag: "Business", Author: "Lucas Martin", Cover: productShots()[1], Date: day(9), Minutes: 8},
		{ID: "what-we-learned", Title: "What we learned running classes for a year", Tag: "Stories", Author: "Priya Nair", Cover: productShots()[3], Date: day(2), Minutes: 5},
		{ID: "shelf-tags-are", Title: "Shelf tags are here", Tag: "Product", Author: "Daniel Okafor", Date: day(1), Minutes: 2},
	}
}

func demoMarketingBlogCard(log func(string)) {
	ui.Column().Style(s.Width(340)).Children(func() {
		marketing.BlogCard(demoPosts()[0], func() { log("opened post") }, marketing.BlogCardOptions{})
	})
}

func demoMarketingBlogList(log func(string)) {
	opened, posts := ui.NewSignal(""), demoPosts()
	ui.Column().Style(s.Width(480)).Children(func() {
		marketing.BlogList(posts, opened, marketing.BlogListOptions{Title: "From the studio blog"}).OnChange(func() {
			i := slices.IndexFunc(posts, func(p marketing.Post) bool { return p.ID == opened.Peek() })
			log("opened " + posts[i].Title)
		})
	})
}

func demoMarketingByline(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() {
		marketing.Byline("Daniel Okafor", nil, time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC),
			marketing.BylineOptions{Role: "Engineering", Minutes: 8})
	})
}

func demoMarketingChangelog(log func(string)) {
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 9, 0, 0, 0, time.UTC) }
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.Changelog([]marketing.Release{
			{ID: "2-4-0", Version: "2.4.0", Title: "Waitlists for classes", Date: day(10, 20), Changes: []marketing.Change{
				{ID: "class-waitlists-fill", Kind: marketing.ChangeNew, Text: "Class waitlists fill a seat when someone cancels."},
				{ID: "the-kiln-calendar", Kind: marketing.ChangeImproved, Text: "The kiln calendar loads twice as fast."},
				{ID: "member-invoices-show", Kind: marketing.ChangeFixed, Text: "Member invoices show the right studio address."}}},
			{ID: "2-3-0", Version: "2.3.0", Title: "Shelf tags", Date: day(9, 30), Changes: []marketing.Change{
				{ID: "print-shelf-tags", Kind: marketing.ChangeNew, Text: "Print shelf tags with a QR code per member."},
				{ID: "firing-reminders-no", Kind: marketing.ChangeFixed, Text: "Firing reminders no longer send twice."}}},
			{ID: "2-2-1", Version: "2.2.1", Date: day(9, 12), Changes: []marketing.Change{
				{ID: "card-payments-retry", Kind: marketing.ChangeFixed, Text: "Card payments retry after a dropped connection."}}},
		}, marketing.ChangelogOptions{Title: "What's new in Glaze"})
	})
}

func demoMarketingPublicRoadmap(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.PublicRoadmap([]marketing.RoadItem{
			{ID: "co-op-billing", Title: "Co-op billing splits", Text: "Members share a kiln and split the bill.", Stage: marketing.RoadPlanned, Votes: 128},
			{ID: "glaze-recipe-sharing", Title: "Glaze recipe sharing", Stage: marketing.RoadPlanned, Votes: 74},
			{ID: "kiln-temperature-sync", Title: "Kiln temperature sync", Text: "Live cone readings from connected kilns.", Stage: marketing.RoadBuilding, Votes: 211},
			{ID: "class-waitlists", Title: "Class waitlists", Stage: marketing.RoadShipped},
			{ID: "shelf-tags", Title: "Shelf tags", Stage: marketing.RoadShipped, Votes: 1},
		}, marketing.PublicRoadmapOptions{Title: "Roadmap", Text: "What we are building next, in the open."})
	})
}

func demoMarketingCareers(log func(string)) {
	opened, team, was := ui.NewSignal(""), ui.NewSignal(""), ""
	roles := []marketing.Opening{
		{ID: "senior-go-engineer", Title: "Senior Go engineer", Team: "Engineering", Place: "Remote, US", Kind: "Full-time"},
		{ID: "product-designer", Title: "Product designer", Team: "Design", Place: "Portland", Kind: "Full-time"},
		{ID: "studio-success-lead", Title: "Studio success lead", Team: "Customer success", Place: "Remote, EU", Kind: "Full-time"},
		{ID: "support-specialist", Title: "Support specialist", Team: "Customer success", Place: "Portland", Kind: "Part-time"},
		{ID: "data-engineer", Title: "Data engineer", Team: "Engineering", Place: "Remote", Kind: "Contract"},
	}
	ui.Column().Style(s.Width(480)).Children(func() {
		marketing.Careers(roles, opened, marketing.CareersOptions{Title: "Join the Glaze team", Team: team}).OnChange(func() {
			if team.Peek() != was {
				was = team.Peek()
				log(fmt.Sprintf("team %q", was))
				return
			}
			i := slices.IndexFunc(roles, func(r marketing.Opening) bool { return r.ID == opened.Peek() })
			log("opened " + roles[i].Title)
		})
	})
}
