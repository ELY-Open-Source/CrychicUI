package gallery

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/marketing"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func demoMarketingCookieBanner(log func(string)) {
	consent, open, was := ui.NewSignal(marketing.Consent{}), ui.NewSignal(false), false
	ui.Column().Style(s.Width(480)).Children(func() {
		marketing.CookieBanner(consent, marketing.CookieBannerOptions{Open: open}).OnChange(func() {
			if open.Peek() && !was {
				log("settings open")
			}
			was = open.Peek()
			now := consent.Peek()
			log(fmt.Sprintf("decided %v, analytics %v, marketing %v", now.Decided, now.Analytics, now.Marketing))
		})
	})
}

func demoMarketingContactSection(log func(string)) {
	form := marketing.ContactForm{Name: ui.NewSignal(""), Email: ui.NewSignal(""), Text: ui.NewSignal("")}
	sent := ui.NewSignal(false)
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.ContactSection([]marketing.ContactInfo{
			{ID: "email", Icon: "mail", Label: "Email", Value: "hello@glaze.example"},
			{ID: "phone", Icon: "phone", Label: "Phone", Value: "+1 503 555 0142"},
			{ID: "studio", Icon: "map-pin", Label: "Studio", Value: "1820 SE Division St, Portland"},
		}, form, sent, func() { log("message sent") }, marketing.ContactSectionOptions{
			Text: "Questions about plans, co-ops or moving off a spreadsheet? Write to us."}).OnChange(func() {
			if !sent.Peek() {
				log(fmt.Sprintf("form %d runes", utf8.RuneCountInString(form.Name.Peek()+form.Email.Peek()+form.Text.Peek())))
			}
		})
	})
}

func demoMarketingSocialProof(log func(string)) {
	ui.Column().Style(s.Width(440)).Children(func() {
		marketing.SocialProof([]marketing.Face{{ID: "maya-chen", Name: "Maya Chen"}, {ID: "daniel-okafor", Name: "Daniel Okafor"}, {ID: "priya-nair", Name: "Priya Nair"},
			{ID: "lucas-martin", Name: "Lucas Martin"}, {ID: "sofia-rossi", Name: "Sofia Rossi"}}, func() int { return 1240 }, marketing.SocialProofOptions{Rating: 4.9})
	})
}

func demoMarketingAppRating(log func(string)) {
	ui.Column().Style(s.Width(440)).Children(func() {
		marketing.AppRating(4.8, func() [5]int { return [5]int{1820, 240, 61, 18, 27} }, marketing.AppRatingOptions{})
	})
}

func demoMarketingDownload(log func(string)) {
	opened := ui.NewSignal("")
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.Download([]marketing.Platform{
			{ID: "macos", Name: "macOS", Icon: "laptop", Note: "Version 3.2, 84 MB", URL: "https://glaze.example/download/mac"},
			{ID: "windows", Name: "Windows", Icon: "monitor", Note: "Version 3.2, 91 MB", URL: "https://glaze.example/download/windows"},
			{ID: "iphone-and-ipad", Name: "iPhone and iPad", Icon: "tablet-smartphone", Note: "iOS 17 or later", URL: "https://glaze.example/download/ios"},
			{ID: "android", Name: "Android", Icon: "smartphone", Note: "Android 11 or later", URL: "https://glaze.example/download/android"},
		}, marketing.DownloadOptions{Title: func() string { return "Get Glaze on every device" },
			Opened: opened}).OnChange(func() { log("download " + opened.Peek()) })
	})
}

func demoMarketingPromoBanner(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.PromoBanner("Spring sale: 20% off any yearly plan until May 31.", "SPRING20",
			marketing.PromoBannerOptions{OnCopy: func() { log("copied code") }})
	})
}

func demoMarketingLaunchCountdown(log func(string)) {
	launch := ui.Current().Now().Add(3*24*time.Hour + 7*time.Hour + 12*time.Minute + 5*time.Second)
	ui.Column().Style(s.Width(480)).Children(func() {
		marketing.LaunchCountdown(func() time.Time { return launch }, marketing.LaunchCountdownOptions{Title: "Glaze for co-ops launches soon",
			Text: "Shared billing, member splits and one kiln calendar for every co-op studio."})
	})
}

func demoMarketingAwards(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.Awards([]marketing.Award{
			{ID: "best-studio-software", Title: "Best studio software", Org: "Craft Business Awards", Year: "2025", Icon: "trophy"},
			{ID: "top-rated", Title: "Top rated", Org: "Maker Tools Review", Year: "2025", Icon: "star"},
			{ID: "small-business-pick", Title: "Small business pick", Org: "Indie Software Guide", Year: "2024"},
			{ID: "design-finalist", Title: "Design finalist", Org: "Product Design Week", Year: "2024", Icon: "medal"},
		}, marketing.AwardsOptions{Title: "Recognised by makers"})
	})
}

func demoMarketingPartners(log func(string)) {
	ui.Column().Style(s.Width(520)).Children(func() {
		marketing.Partners([]marketing.PartnerTier{
			{ID: "gold-partners", Name: "Gold partners", Partners: []marketing.Partner{
				{ID: "northfire-kilns", Name: "Northfire Kilns", Icon: "flame", Text: "Electric kilns with Glaze sync built in."},
				{ID: "claymaker-supply", Name: "Claymaker Supply", Icon: "package", Text: "Clay and glaze delivered to member shelves."}}},
			{ID: "silver-partners", Name: "Silver partners", Partners: []marketing.Partner{
				{ID: "wheelhouse-tools", Name: "Wheelhouse Tools", Icon: "wrench"}, {ID: "studio-insure", Name: "Studio Insure", Icon: "shield-check"}, {ID: "potters-guild", Name: "Potters Guild", Icon: "users"}}},
			{ID: "community", Name: "Community", Partners: []marketing.Partner{
				{ID: "open-clay-forum", Name: "Open Clay Forum", Icon: "message-square"}, {ID: "kiln-safety-lab", Name: "Kiln Safety Lab", Icon: "flask-conical"}}},
		}, marketing.PartnersOptions{Title: "Partners", Text: "The suppliers and groups studios already trust."})
	})
}
