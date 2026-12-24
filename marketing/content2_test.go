package marketing

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCookieBannerChoices(t *testing.T) {
	consent := sig(Consent{})
	tt := open(t, func() { CookieBanner(consent, CookieBannerOptions{}) }, 480, 600)
	clicked(t, tt, "Accept all", sound.Tap)
	holds(t, "accept all", consent, Consent{Decided: true, Analytics: true, Marketing: true})
	settled(tt)
	uitest.Click(t, tt, "Change")
	settled(tt)
	if consent.Peek().Decided || !tt.HasExactText("Always on") {
		t.Fatalf("Change did not reopen the settings: %+v %q", consent.Peek(), tt.Texts())
	}
	clicked(t, tt, "Analytics", sound.Toggle)
	clicked(t, tt, "Necessary")
	uitest.Click(t, tt, "Save choices")
	holds(t, "saved", consent, Consent{Decided: true, Marketing: true})
	refuses(t, "marketing: CookieBanner needs a consent", func() { CookieBanner(nil, CookieBannerOptions{}) })
}

func TestContactSectionSends(t *testing.T) {
	form, sent, sends := newForm(), sig(false), 0
	info := []ContactInfo{{ID: "m", Icon: "mail", Label: "Email", Value: "hello@glaze.example"}}
	tt := open(t, func() { ContactSection(info, form, sent, func() { sends++ }, ContactSectionOptions{}) }, 520, 700)
	typed(t, tt, "Your name", "Maya")
	typed(t, tt, "How can we help?", "Hi")
	typed(t, tt, "Email address", "maya")
	clicked(t, tt, "Send message")
	typed(t, tt, "Email address", "@kiln.co")
	entered(t, tt, sound.Success)
	if !sent.Peek() || sends != 1 || !tt.HasExactText("Thanks, we will reply within a day") {
		t.Fatalf("Enter did not send: %v, %d sends, %q", sent.Peek(), sends, tt.Texts())
	}
	tt.Type("x")
	tt.Frame()
	holds(t, "sent after an edit", sent, false)
	refuses(t, `marketing: ContactSection "Write to us" needs a form and a sent state`,
		func() { ContactSection(nil, ContactForm{}, nil, nothing, ContactSectionOptions{Title: "Write to us"}) })
}

func TestProofAndRating(t *testing.T) {
	tt := open(t, func() {
		SocialProof([]Face{{ID: "m", Name: "Maya Chen"}, {ID: "p", Name: "Priya Nair"}}, always(1240), SocialProofOptions{Rating: 4.9})
		AppRating(4.8, always([5]int{1820, 240, 61, 18, 27}), AppRatingOptions{})
		AppRating(5, always([5]int{1, 0, 0, 0, 0}), AppRatingOptions{Store: "Play Store"})
	}, 480, 900)
	shows(t, tt, "Loved by 1,240 studios", "4.9", "4.8", "2,166 ratings", "1 rating")
	refuses(t, "marketing: SocialProof needs 1 to 8 faces, a count of at least 2 and a rating of 0 to 5",
		func() {
			SocialProof([]Face{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}, always(1), SocialProofOptions{})
		})
	refuses(t, `marketing: AppRating "App Store" needs a score of 0 to 5, got 5.1`,
		func() { AppRating(5.1, always([5]int{}), AppRatingOptions{}) })
	refuses(t, `marketing: AppRating "App Store" needs counts of 0 or more that sum without overflow`,
		func() { AppRating(4, always([5]int{math.MaxInt, 1}), AppRatingOptions{}) })
}

func TestDownloadAndPromo(t *testing.T) {
	opened, changes, copies := sig(""), 0, 0
	tt := open(t, func() {
		Download([]Platform{{ID: "m", Name: "macOS", Icon: "laptop", URL: "https://x.example/mac"},
			{ID: "w", Name: "Windows", Icon: "monitor", URL: "https://x.example/win"}}, DownloadOptions{Opened: opened}).OnChange(func() { changes++ })
		PromoBanner("Spring sale", "SPRING20", PromoBannerOptions{OnCopy: func() { copies++ }})
	}, 520, 600)
	clicked(t, tt, "Download for Windows", sound.Tap)
	if urls := tt.OpenedURLs(); opened.Peek() != "https://x.example/win" || changes != 1 || !slices.Equal(urls, []string{opened.Peek()}) {
		t.Errorf("opened %q after %d changes, urls %q", opened.Peek(), changes, urls)
	}
	clicked(t, tt, "Copy code SPRING20", sound.Pop)
	if tt.Clipboard() != "SPRING20" || copies != 1 || !tt.HasExactText("Copied") {
		t.Errorf("clipboard %q after %d copies, texts %q", tt.Clipboard(), copies, tt.Texts())
	}
	tt.Advance(2100 * time.Millisecond)
	settled(tt)
	hides(t, tt, "Copied")
	shows(t, tt, "SPRING20")
	refuses(t, `marketing: Download "Apps" platform "macOS" needs an icon and a URL`, func() {
		Download([]Platform{{ID: "m", Name: "macOS", Icon: "laptop"}}, DownloadOptions{Title: always("Apps")})
	})
}

func TestLaunchCountdown(t *testing.T) {
	counting := func(add time.Duration) *ui.Tester {
		return uitest.Open(t, uitest.Padded(func() {
			LaunchCountdown(always(ui.Current().Now().Add(add)), LaunchCountdownOptions{})
		}), 480, 500)
	}
	tt := counting(25*time.Hour + time.Minute + time.Second)
	if !tt.HasExactText("1") || count(tt, "01") != 3 {
		t.Fatalf("1d 1h 1m 1s shows %q", tt.Texts())
	}
	tt.Advance(1500 * time.Millisecond)
	if count(tt, "01") != 2 || !tt.HasExactText("00") {
		t.Errorf("a second later shows %q", tt.Texts())
	}
	shows(t, counting(-time.Second), "We're live")
	// The first frame comes 16 ms in.
	const first = 16 * time.Millisecond
	shows(t, counting(first+time.Second+time.Nanosecond), "02")
	refuses(t, `marketing: LaunchCountdown "" needs a launch time`, func() { LaunchCountdown(always(time.Time{}), LaunchCountdownOptions{}) })
}

func TestCountdownRoundsUp(t *testing.T) {
	now := time.Date(2026, 10, 14, 9, 0, 0, 5e8, time.UTC)
	for _, c := range []struct {
		until time.Time
		want  int64
	}{{now.Add(-time.Second), 0}, {now, 0}, {now.Add(1), 1}, {now.Add(time.Second), 1}, {now.Add(time.Second + 1), 2},
		{now.AddDate(400, 0, 0), 400*365*86400 + 97*86400}} {
		if got := (moment{c.until, now}).left(); got != c.want {
			t.Errorf("from %v to %v: %d s left, want %d", now, c.until, got, c.want)
		}
	}
}

func TestAwardsAndPartners(t *testing.T) {
	tt := open(t, func() {
		Awards([]Award{{ID: "b", Title: "Best studio software", Org: "Craft Awards", Year: "2025"}, {ID: "t", Title: "Top rated"}}, AwardsOptions{})
		Partners([]PartnerTier{{ID: "g", Name: "Gold", Partners: []Partner{{ID: "n", Name: "Northfire", Icon: "flame", Text: "Kilns"}}},
			{ID: "s", Name: "Silver", Partners: []Partner{{ID: "w", Name: "Wheelhouse", Icon: "wrench"}, {ID: "g", Name: "Guild", Icon: "users"}}}},
			PartnersOptions{})
	}, 520, 900)
	shows(t, tt, "Best studio software", "Craft Awards", "2025", "Kilns", "2")
	refuses(t, `marketing: Awards item "x" is blank or repeated`,
		func() { Awards([]Award{{ID: "a", Title: "x"}, {ID: "b", Title: "x"}}, AwardsOptions{}) })
	refuses(t, `marketing: Partners item "p" is blank or repeated`, func() {
		Partners([]PartnerTier{{ID: "a", Name: "A", Partners: []Partner{{ID: "p", Name: "p", Icon: "flame"}}},
			{ID: "b", Name: "B", Partners: []Partner{{ID: "q", Name: "p", Icon: "flame"}}}}, PartnersOptions{})
	})
	refuses(t, `marketing: Partners tier "A" needs partners`, func() { Partners([]PartnerTier{{ID: "a", Name: "A"}}, PartnersOptions{}) })
}

func testRoles() []Opening {
	return []Opening{{ID: "go", Title: "Go engineer", Team: "Engineering", Place: "Remote", Kind: "Full-time"},
		{ID: "design", Title: "Product designer", Team: "Design", Place: "Portland", Kind: "Full-time"},
		{ID: "data", Title: "Data engineer", Team: "Engineering", Place: "Remote", Kind: "Contract"}}
}

func TestCareersFilterAndOpen(t *testing.T) {
	roles, opened := lists(testRoles()...), sig("")
	tt := open(t, func() { Careers(roles, opened, CareersOptions{}) }, 480, 700)
	shows(t, tt, "3 open roles")
	clicked(t, tt, "Design", sound.Select)
	settled(tt)
	shows(t, tt, "1 open role")
	hides(t, tt, "Go engineer")
	clicked(t, tt, "Design")
	clicked(t, tt, "Product designer", sound.Tap)
	holds(t, "opened", opened, "design")
	opened.Set("")
	roles.Set(testRoles()[:1])
	settled(tt)
	// A vanished team drops its filter.
	shows(t, tt, "1 open role", "Go engineer")
	roles.Set(testRoles())
	tt.Frame()
	uitest.Click(t, tt, "All teams")
	settled(tt)
	swapUnderPress(t, tt, "Product designer", func() {
		all := testRoles()
		all[0], all[1] = all[1], all[0]
		roles.Set(all)
	})
	if opened.Peek() == "go" {
		t.Error("a reorder under the press opened the role that slid in")
	}
	refuses(t, `marketing: Careers "Hiring" role "x" needs a team, a place and a kind`, func() {
		Careers([]Opening{{ID: "x", Title: "x", Team: "t", Place: "p"}}, sig(""), CareersOptions{Title: "Hiring"})
	})
}

func TestOptionalCopyKeepsFocus(t *testing.T) {
	opened := sig("")
	focusHolds(t, "Integrations", "Daybook", func(more *ui.Signal[bool], hit func()) {
		Integrations(testApps(), opened, IntegrationsOptions{Title: word(more, "Works with your tools")}).OnChange(func() {
			hit()
			opened.Set("")
		})
	})
	focusHolds(t, "Download", "Download for macOS", func(more *ui.Signal[bool], hit func()) {
		Download([]Platform{{ID: "m", Name: "macOS", Icon: "laptop", URL: "https://x.example/mac"}},
			DownloadOptions{Title: word(more, "Get Glaze")}).OnChange(hit)
	})
	pic := photo()
	focusHolds(t, "CaseStudy", "Read the story", func(more *ui.Signal[bool], hit func()) {
		CaseStudy(Case{Company: "Riverbend", Icon: "flame", Quote: "q", Name: "Priya Nair", Metrics: []Metric{{ID: "x", Value: "1", Label: "x"}},
			Cover: func() *ui.Bitmap {
				if more.Get() {
					return pic
				}
				return nil
			}}, hit, CaseStudyOptions{})
	})
}
