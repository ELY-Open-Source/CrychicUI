package marketing

import (
	"fmt"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// focusHolds clicks name, shows optional copy, then presses Space.
func focusHolds(t *testing.T, what, name string, view func(more *ui.Signal[bool], hit func())) {
	t.Helper()
	more, hits := sig(false), 0
	tt := open(t, func() { view(more, func() { hits++ }) }, 520, 700)
	uitest.Click(t, tt, name)
	was := len(tt.Texts())
	image := tt.Image()
	more.Set(true)
	settled(tt)
	if now := tt.Image(); len(tt.Texts()) == was && string(now.Pix) == string(image.Pix) {
		t.Errorf("%s: no copy appeared", what)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if hits != 2 {
		t.Errorf("%s: %d activations after copy appeared, want 2", what, hits)
	}
}

// word is text once more is on.
func word(more *ui.Signal[bool], text string) func() string {
	return func() string {
		if more.Get() {
			return text
		}
		return ""
	}
}

func TestActionsKeepFocus(t *testing.T) {
	focusHolds(t, "Hero", "Start", func(more *ui.Signal[bool], hit func()) {
		Hero("Run your studio", word(more, "Kilns, classes and members."), "Start", "Tour", hit, nothing, HeroOptions{Eyebrow: word(more, "New")})
	})
	focusHolds(t, "HeroSplit", "Start", func(more *ui.Signal[bool], hit func()) {
		HeroSplit("Run your studio", "", "Start", photo(), hit, HeroSplitOptions{Eyebrow: word(more, "New")})
	})
	focusHolds(t, "CTA", "Start", func(more *ui.Signal[bool], hit func()) {
		CTA("Ready?", word(more, "Free for 14 days."), "Start", hit, CTAOptions{})
	})
	quotes := []Quote{{ID: "a", Text: "Fewer missed firings.", Name: "Maya Chen"}, {ID: "b", Text: "Classes fill.", Name: "Priya Nair"},
		{ID: "c", Text: "Billing runs itself.", Name: "Lucas Martin"}}
	focusHolds(t, "Testimonials", "Next quote", func(more *ui.Signal[bool], hit func()) {
		Testimonials(quotes, sig("a"), TestimonialsOptions{Title: word(more, "Loved by studios")}).OnChange(hit)
	})
}

func TestBillingSaveExact(t *testing.T) {
	for _, c := range []struct {
		monthly, year float64
		want          string
	}{{10, 96, "Save 20%"}, {10, 108, "Save 10%"}, {24, 230.4, "Save 20%"}} {
		shows(t, open(t, func() { BillingSwitch(c.monthly, c.year, sig(true), BillingSwitchOptions{}) }, 480, 300), c.want)
	}
	refuses(t, "marketing: BillingSwitch needs a yearly state and prices of at least 0.01, got 0.001 and 1",
		func() { BillingSwitch(0.001, 1, sig(false), BillingSwitchOptions{}) })
}

// navLinks are links whose IDs are their labels.
func navLinks(labels ...string) []NavLink {
	links := make([]NavLink, len(labels))
	for i, l := range labels {
		links[i] = NavLink{l, l}
	}
	return links
}

func TestSiteNavFoldsOnText(t *testing.T) {
	long := navLinks("Kiln scheduling", "Member billing", "Class registration", "Studio reporting")
	tt := within(t, func() { SiteNav("Glaze", long, sig(""), "Sign in", nothing, SiteNavOptions{}) }, 520, 400)
	sign := uitest.Find(t, tt, "Sign in")
	for _, l := range long {
		if r, ok := tt.Find(l.Label); ok && r.W > 0 && r.X+r.W > sign.X {
			t.Errorf("%q runs under Sign in: %v vs %v", l.Label, r, sign)
		}
	}
	short := navLinks("Features", "Pricing", "Customers", "Docs")
	st := within(t, func() { SiteNav("Glaze", short, sig(""), "Sign in", nothing, SiteNavOptions{}) }, 520, 400)
	if _, ok := st.Find("Menu"); ok {
		t.Errorf("four short links folded at 520: %q", st.Texts())
	}
	nt := within(t, func() { SiteNav("Glaze Studio Manager", short, sig(""), "Start free trial", nothing, SiteNavOptions{}) }, 320, 400)
	inside(t, "Menu", uitest.Find(t, nt, "Menu"), 0, 320)
	uitest.Click(t, nt, "Menu")
	settled(nt)
	if r, ok := nt.Find("Pricing"); !ok || r.H == 0 {
		t.Errorf("Menu opened nothing: %q", nt.Texts())
	}
}

func TestSiteNavMenuScrolls(t *testing.T) {
	var labels []string
	for i := 1; i <= 40; i++ {
		labels = append(labels, fmt.Sprintf("Page %02d", i))
	}
	tt := within(t, func() { SiteNav("Glaze", navLinks(labels...), sig(""), "Sign in", nothing, SiteNavOptions{}) }, 320, 400)
	uitest.Click(t, tt, "Menu")
	settled(tt)
	at := uitest.Find(t, tt, "Page 02").Center()
	for range 8 {
		tt.Scroll(at, 0, 400)
		tt.Advance(500 * time.Millisecond)
	}
	if l, ok := tt.Find("Page 40"); !ok || l.H == 0 || l.Y+l.H > 400 {
		t.Errorf("Page 40 out of reach: %v", l)
	}
}

func TestHeroSplitActionFits(t *testing.T) {
	act := "Explore all studio management features"
	tt := within(t, func() { HeroSplit("Every firing, on schedule", "", act, photo(), nothing, HeroSplitOptions{}) }, 520, 600)
	title, b := uitest.Find(t, tt, "Every firing, on schedule"), uitest.Find(t, tt, act)
	if b.X+b.W > title.X+title.W+0.5 {
		t.Errorf("action ends at %v, its column at %v", b.X+b.W, title.X+title.W)
	}
}

func TestNewsletterEnterAndTitle(t *testing.T) {
	sent, sends := sig(false), 0
	tt := open(t, func() { Newsletter(sig(""), sent, func() { sends++ }, NewsletterOptions{}) }, 480, 400)
	typed(t, tt, "Email address", "maya@kiln.co")
	entered(t, tt, sound.Success)
	if !sent.Peek() || sends != 1 {
		t.Errorf("Enter reported %d signups, sent %v", sends, sent.Peek())
	}
	refuses(t, `marketing: Newsletter "Studio letter" needs an email and a sent state`,
		func() { Newsletter(nil, nil, nothing, NewsletterOptions{Title: "Studio letter"}) })
}
