package gallery

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/marketing"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func demoMarketingFAQ(log func(string)) {
	open, items := ui.NewSignal(""), []marketing.QA{
		{ID: "can-members-book", Question: "Can members book kiln space themselves?", Answer: "Yes. Members pick a firing, choose shelf space and get a text when their pieces are out."},
		{ID: "do-you-take", Question: "Do you take a cut of class fees?", Answer: "No. You pay the plan price; card fees go to the payment provider."},
		{ID: "can-i-import", Question: "Can I import my member list?", Answer: "Upload a spreadsheet of names and emails and we send each member an invite."},
		{ID: "what-happens-if", Question: "What happens if I cancel?", Answer: "Your studio stays readable for 90 days, and you can export everything at any time."},
	}
	ui.Column().Style(s.Width(480)).Children(func() {
		marketing.FAQ(items, open, marketing.FAQOptions{}).OnChange(func() {
			question := ""
			if i := slices.IndexFunc(items, func(q marketing.QA) bool { return q.ID == open.Peek() }); i >= 0 {
				question = items[i].Question
			}
			log(fmt.Sprintf("open %q", question))
		})
	})
}

func demoMarketingCTA(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.CTA("Fire up your studio today", "Set up classes and the kiln schedule in an afternoon.", "Start free trial",
			func() { log("start trial") }, marketing.CTAOptions{Note: "14 days free. No card needed."})
	})
}

func demoMarketingNewsletter(log func(string)) {
	email, sent := ui.NewSignal(""), ui.NewSignal(false)
	ui.Column().Style(s.Width(480)).Children(func() {
		marketing.Newsletter(email, sent, func() { log("subscribed") }, marketing.NewsletterOptions{
			Text: "Studio tips, glaze recipes and product news, once a month.", Note: "No spam. Unsubscribe any time."}).OnChange(func() {
			if !sent.Peek() {
				log(fmt.Sprintf("email %d runes", utf8.RuneCountInString(email.Peek())))
			}
		})
	})
}

func demoMarketingSiteFooter(log func(string)) {
	opened := ui.NewSignal("")
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.SiteFooter("Glaze", []marketing.FooterColumn{
			{ID: "product", Title: "Product", Links: []marketing.Link{{ID: "features", Label: "Features", URL: "https://glaze.example/features"},
				{ID: "pricing", Label: "Pricing", URL: "https://glaze.example/pricing"}, {ID: "changelog", Label: "Changelog", URL: "https://glaze.example/changelog"}}},
			{ID: "company", Title: "Company", Links: []marketing.Link{{ID: "about", Label: "About", URL: "https://glaze.example/about"},
				{ID: "careers", Label: "Careers", URL: "https://glaze.example/careers"}, {ID: "contact", Label: "Contact", URL: "https://glaze.example/contact"}}},
		}, marketing.SiteFooterOptions{Tagline: "Studio software for people who make things with clay.",
			Legal: "© 2026 Glaze Labs, Inc. Privacy · Terms",
			Socials: []marketing.Social{{ID: "instagram", Label: "Instagram", Icon: "camera", URL: "https://glaze.example/instagram"},
				{ID: "youtube", Label: "YouTube", Icon: "play", URL: "https://glaze.example/youtube"}, {ID: "blog-feed", Label: "Blog feed", Icon: "rss", URL: "https://glaze.example/rss"}},
			Opened: opened}).OnChange(func() { log("opened " + opened.Peek()) })
	})
}

func demoMarketingSiteNav(log func(string)) {
	active := ui.NewSignal("features")
	links := []marketing.NavLink{{ID: "features", Label: "Features"}, {ID: "pricing", Label: "Pricing"},
		{ID: "customers", Label: "Customers"}, {ID: "blog", Label: "Blog"}}
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.SiteNav("Glaze", links, active, "Sign in", func() { log("sign in") }, marketing.SiteNavOptions{}).OnChange(func() {
			i := slices.IndexFunc(links, func(l marketing.NavLink) bool { return l.ID == active.Peek() })
			log("page " + links[i].Label)
		})
	})
}

func demoMarketingAnnouncePill(log func(string)) {
	ui.Column().Style(s.Width(400), s.Align(s.Center)).Children(func() {
		marketing.AnnouncePill("New", "Kiln scheduling is here", func() { log("opened announcement") })
	})
}

func demoMarketingWaitlist(log func(string)) {
	email, place := ui.NewSignal(""), ui.NewSignal(0)
	ui.Column().Style(s.Width(440)).Children(func() {
		marketing.Waitlist(email, place, func() {}, marketing.WaitlistOptions{Title: "Glaze for potters' co-ops",
			Text: "Shared billing for co-op studios is coming in spring. Join to get early access.", Count: func() int { return 1204 },
			Recent: []display.AvatarGroupItem{{ID: "maya", Name: "Maya Chen"}, {ID: "lucas", Name: "Lucas Martin"}, {ID: "jonas", Name: "Jonas Berg"}},
		}).OnChange(func() { log(fmt.Sprintf("place %d", place.Peek())) })
	})
}

func demoMarketingTeam(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.Team([]marketing.Member{{ID: "maya-chen", Name: "Maya Chen", Role: "Founder, product"}, {ID: "daniel-okafor", Name: "Daniel Okafor", Role: "Engineering"},
			{ID: "priya-nair", Name: "Priya Nair", Role: "Studio partnerships"}, {ID: "lucas-martin", Name: "Lucas Martin", Role: "Design"}, {ID: "sofia-rossi", Name: "Sofia Rossi", Role: "Customer success"},
			{ID: "jonas-berg", Name: "Jonas Berg", Role: "Payments"}}, marketing.TeamOptions{Title: "The people behind Glaze"})
	})
}
