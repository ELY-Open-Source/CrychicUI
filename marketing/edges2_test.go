package marketing

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
)

func TestBlogMetaFits(t *testing.T) {
	p := Post{ID: "p", Title: "Pricing a membership", Author: "Aleksandra Papadopoulos", Tag: "Business", Minutes: 8,
		Date: time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)}
	long := "Monday, January 2, 2006 at 15:04:05 MST"
	tt := within(t, func() { BlogList([]Post{p}, sig(""), BlogListOptions{PostWords: PostWords{Date: long}}) }, 320, 400)
	inside(t, "read time", uitest.Find(t, tt, "8 min read"), 0, 320)
	inside(t, "date", uitest.Find(t, tt, p.Date.Format(long)), 0, 320)
}

func TestContactSendFits(t *testing.T) {
	label := "Send your inquiry to the Glaze studio support team"
	tt := within(t, func() { ContactSection(nil, newForm(), sig(false), nothing, ContactSectionOptions{Send: label}) }, 480, 600)
	b, name := uitest.Find(t, tt, label), uitest.Find(t, tt, "Your name")
	// Name frame: 40 DIPs before the input, 13 after.
	inside(t, "Send", b, name.X-40, name.X+name.W+13)
}

func TestPromoCopiedFollowsCode(t *testing.T) {
	code := sig("SPRING20")
	tt := open(t, func() { PromoBanner("Spring sale", code, PromoBannerOptions{}) }, 520, 300)
	uitest.Click(t, tt, "Copy code SPRING20")
	tt.Frame()
	shows(t, tt, "Copied")
	code.Set("SUMMER30")
	tt.Frame()
	hides(t, tt, "Copied")
	shows(t, tt, "SUMMER30")
}

func TestRoadmapVotes(t *testing.T) {
	tt := within(t, func() {
		PublicRoadmap([]RoadItem{{ID: "a", Title: "Splits", Votes: 1}, {ID: "b", Title: "Sync", Stage: RoadBuilding, Votes: math.MaxInt},
			{ID: "c", Title: "Tags", Stage: RoadShipped}}, PublicRoadmapOptions{Vote: "%d voto", Votes: "%d votos"})
	}, 520, 600)
	shows(t, tt, "1 voto")
	// A card title fills its card's inner width.
	sync := uitest.Find(t, tt, "Sync")
	inside(t, "huge vote count", uitest.Find(t, tt, "9223372036854775807 votos"), sync.X, sync.X+sync.W)
}

func TestStaggerDelays(t *testing.T) {
	steps := []HowStep{{ID: "a", Title: "Add", Icon: "store"}, {ID: "i", Title: "Invite", Icon: "users"}, {ID: "b", Title: "Book the kiln", Icon: "flame"}}
	d := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	rels := []Release{{ID: "3", Version: "3", Date: d, Changes: []Change{{Text: "a"}}}, {ID: "2", Version: "2", Date: d, Changes: []Change{{Text: "b"}}},
		{ID: "1", Version: "1", Date: d, Changes: []Change{{Text: "Card payments retry"}}}}
	for _, c := range []struct {
		what, probe string
		view        func()
	}{
		{"HowItWorks", "Book the kiln", func() { HowItWorks(steps, HowItWorksOptions{}) }},
		{"Changelog", "Card payments retry", func() { Changelog(rels, ChangelogOptions{}) }},
	} {
		st := within(t, c.view, 520, 600)
		r := uitest.Find(t, st, c.probe)
		tt := uitest.Open(t, fixed(520, c.view), 520, 600)
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		inked := func(img interface {
			RGBAAt(x, y int) color.RGBA
		}) int {
			ink := 0
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				for x := int(r.X); x < int(r.X+r.W); x++ {
					if p := img.RGBAAt(x, y); p.R < 235 || p.G < 235 || p.B < 235 {
						ink++
					}
				}
			}
			return ink
		}
		if inked(st.Image()) == 0 {
			t.Errorf("%s: the third item never shows", c.what)
		}
		if ink := inked(tt.Image()); ink > 0 {
			t.Errorf("%s: third item shows %d inked pixels at 20 ms, before its 80 ms stagger", c.what, ink)
		}
	}
}

func TestCareersReportsOnlyChanges(t *testing.T) {
	roles, team, changes := lists(testRoles()...), sig(""), 0
	tt := open(t, func() { Careers(roles, sig(""), CareersOptions{Team: team}).OnChange(func() { changes++ }) }, 480, 700)
	if changes != 0 {
		t.Fatalf("%d changes at rest", changes)
	}
	uitest.Click(t, tt, "Design")
	settled(tt)
	if team.Peek() != "Design" || changes != 1 {
		t.Fatalf("filter gave team %q after %d changes", team.Peek(), changes)
	}
	roles.Set(testRoles()[:1])
	settled(tt)
	if team.Peek() != "" || changes != 2 {
		t.Errorf("vanished team left %q after %d changes", team.Peek(), changes)
	}
}

func TestLongReadAndVersionFit(t *testing.T) {
	p := Post{ID: "p", Title: "Pricing a membership", Author: "Maya Chen", Tag: "Business", Minutes: 8,
		Date: time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)}
	read := "Approximate reading time: about %d minutes"
	tt := within(t, func() { BlogList([]Post{p}, sig(""), BlogListOptions{PostWords: PostWords{Read: read}}) }, 320, 400)
	r, d := uitest.Find(t, tt, "Approximate reading time: about 8 minutes"), uitest.Find(t, tt, "Oct 14, 2026")
	if d.W <= 0 || r.X+r.W > d.X {
		t.Errorf("read time %v runs into the date %v", r, d)
	}
	rel := Release{ID: "r", Version: "2026.10.0-rc.1+build.12345", Title: "Co-op billing", Date: p.Date,
		Changes: []Change{{ID: "s", Kind: 0, Text: "Split one kiln bill across members"}}}
	tt = within(t, func() { Changelog([]Release{rel}, ChangelogOptions{}) }, 320, 500)
	v, h := uitest.Find(t, tt, rel.Version), uitest.Find(t, tt, rel.Title)
	if v.X+v.W > h.X {
		t.Errorf("version %v runs into the title %v", v, h)
	}
}
