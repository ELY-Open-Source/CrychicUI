package marketing

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
)

func TestHeroActions(t *testing.T) {
	var picks []bool
	pick := func(first bool) func() { return func() { picks = append(picks, first) } }
	tt := open(t, func() {
		Hero("Run your studio", "One place.", "Start trial", "Book demo", pick(true), pick(false), HeroOptions{Eyebrow: always("New")})
	}, 520, 500)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Start trial")
	uitest.Click(t, tt, "Book demo")
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	if !slices.Equal(picks, []bool{true, false}) {
		t.Errorf("picks %v", picks)
	}
	refuses(t, `marketing: Hero "T" needs a title and two different actions`,
		func() { Hero("T", "", "Go", "Go", nothing, nothing, HeroOptions{}) })
}

func TestHeroSplitAction(t *testing.T) {
	acts := 0
	tt := open(t, func() {
		HeroSplit("Every firing", "Text", "See how", photo(), func() { acts++ }, HeroSplitOptions{Points: []string{"Loads", "Shelves"}})
	}, 520, 500)
	clicked(t, tt, "See how", sound.Tap)
	if acts != 1 {
		t.Errorf("%d actions", acts)
	}
	refuses(t, `marketing: HeroSplit "T" needs a title, an action and media`,
		func() { HeroSplit("T", "", "Go", nil, nothing, HeroSplitOptions{}) })
	refuses(t, `marketing: HeroSplit item "a" is blank or repeated`,
		func() { HeroSplit("T", "", "Go", photo(), nothing, HeroSplitOptions{Points: []string{"a", "a"}}) })
}

func TestFeatureGridChecks(t *testing.T) {
	tt := open(t, func() {
		FeatureGrid([]Feature{{"k", "flame", "Kiln", "Loads"}, {"g", "palette", "Glazes", "Recipes"}}, FeatureGridOptions{Title: "Built for studios"})
	}, 520, 400)
	shows(t, tt, "Built for studios", "Kiln", "Recipes")
	refuses(t, `marketing: FeatureGrid "" needs features and 1 to 4 columns`,
		func() { FeatureGrid([]Feature{{"a", "flame", "A", ""}}, FeatureGridOptions{Columns: 5}) })
	refuses(t, `marketing: FeatureGrid feature "A" needs an icon`,
		func() { FeatureGrid([]Feature{{"a", "", "A", ""}}, FeatureGridOptions{}) })
	refuses(t, `marketing: FeatureGrid item "A" is blank or repeated`,
		func() { FeatureGrid([]Feature{{"a", "flame", "A", ""}, {"b", "sun", "A", ""}}, FeatureGridOptions{}) })
}

func TestFeatureRowAlternates(t *testing.T) {
	rows := []Showcase{{ID: "f", Title: "Fill every wheel", Text: "Classes", Media: photo()}, {ID: "k", Title: "Know who fires", Text: "Members", Media: photo()}}
	tt := open(t, func() { FeatureRow(rows, FeatureRowOptions{}) }, 620, 700)
	first, second := uitest.Find(t, tt, "Fill every wheel"), uitest.Find(t, tt, "Know who fires")
	if !(second.X > first.X+100) {
		t.Errorf("second row's text did not move right: %.1f vs %.1f", second.X, first.X)
	}
	refuses(t, `marketing: FeatureRow row "A" needs media`, func() { FeatureRow([]Showcase{{ID: "a", Title: "A"}}, FeatureRowOptions{}) })
}

func TestBentoWideSpans(t *testing.T) {
	tiles := []Bento{{ID: "a", Icon: "flame", Title: "Wide A", Wide: true}, {ID: "b", Icon: "users", Title: "Left B"},
		{ID: "c", Icon: "sun", Title: "Right C"}, {ID: "d", Icon: "palette", Title: "Wide D", Wide: true}}
	tt := open(t, func() { BentoFeatures(tiles, BentoFeaturesOptions{}) }, 520, 900)
	a, b, c, d := uitest.Find(t, tt, "Wide A"), uitest.Find(t, tt, "Left B"), uitest.Find(t, tt, "Right C"), uitest.Find(t, tt, "Wide D")
	if !(c.X > b.X+100) || b.X != a.X || d.X != a.X || !(b.Y > a.Y) || !(d.Y > b.Y) {
		t.Errorf("tiles out of place: a %v b %v c %v d %v", a, b, c, d)
	}
}

func TestLogoCloudLoops(t *testing.T) {
	tt := open(t, func() { LogoCloud([]Logo{{"c", "Clayworks", "flame"}, {"g", "Greenware", "leaf"}}, LogoCloudOptions{}) }, 520, 300)
	shows(t, tt, "Trusted by teams at")
	if !tt.Animating() && !tt.FrameRequested() {
		t.Error("the marquee stands still")
	}
	refuses(t, `marketing: LogoCloud "Trusted by teams at" needs two logos or more`,
		func() { LogoCloud([]Logo{{"a", "A", "sun"}}, LogoCloudOptions{}) })
}

func TestStatsBandCounts(t *testing.T) {
	stats := []Stat{{ID: "s", Value: 1240, Suffix: "+", Label: "Studios"}, {ID: "f", Value: 3.2, Decimals: 1, Suffix: "M", Label: "Firings"}}
	tt := uitest.Open(t, uitest.Padded(func() { StatsBand(stats, StatsBandOptions{}) }), 520, 400)
	tt.Advance(300 * time.Millisecond)
	hides(t, tt, "1,240+")
	shows(t, settled(tt), "1,240+", "3.2M")
	const bad = `marketing: StatsBand stat "A" needs a value within 1e15 and 0 to 3 places`
	refuses(t, bad, func() { StatsBand([]Stat{{ID: "a", Value: 1, Decimals: 4, Label: "A"}}, StatsBandOptions{}) })
	refuses(t, bad, func() { StatsBand([]Stat{{ID: "a", Value: 1e16, Label: "A"}}, StatsBandOptions{}) })
}

func TestTestimonialsPages(t *testing.T) {
	quotes := []Quote{{ID: "1", Text: "First", Name: "Priya Nair"}, {ID: "2", Text: "Second", Name: "Daniel Okafor", Rating: 5},
		{ID: "3", Text: "Third", Name: "Sofia Rossi"}}
	at := sig("1")
	tt := open(t, func() { Testimonials(quotes, at, TestimonialsOptions{}) }, 480, 500)
	clicked(t, tt, "Previous quote")
	clicked(t, tt, "Next quote", sound.Swipe)
	settled(tt)
	holds(t, "next", at, "2")
	shows(t, tt, "Second")
	uitest.Click(t, tt, "Quote 3")
	tt.Frame()
	clicked(t, tt, "Next quote")
	holds(t, "last", at, "3")
	refuses(t, `marketing: Testimonials "" needs quotes and a position among them`,
		func() { Testimonials(quotes, sig("4"), TestimonialsOptions{}) })
	refuses(t, `marketing: Testimonials quote by "y" needs text, a name and a rating of 0 to 5`,
		func() {
			Testimonials([]Quote{{ID: "1", Text: "x", Name: "y", Rating: 6}}, sig("1"), TestimonialsOptions{})
		})
}
