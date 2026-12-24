package typography

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestHugsText(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name  string
		build func() ui.Element
	}{
		{"InlineCode", func() ui.Element { return InlineCode("x") }},
		{"Highlight", func() ui.Element { return Highlight("mm") }},
		{"Abbr", func() ui.Element { return Abbr("API", "Application Programming Interface") }},
		{"TextLink", func() ui.Element { return TextLink("Docs", "u", TextLinkOptions{}) }},
		{"AnchorHeading", func() ui.Element { return AnchorHeading("Docs", "a", AnchorHeadingOptions{}) }},
		{"Footnote", func() ui.Element { return Footnote(1, "Note", ui.NewSignal(false)) }},
		{"LoadingDots", func() ui.Element { return LoadingDots("Loading") }},
		{"DiffText", func() ui.Element { return DiffText("a", "b") }},
		{"Monogram", func() ui.Element { return Monogram("Jane") }},
		{"Ruby", func() ui.Element { return Ruby("base", "note") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			var root ui.Element
			uitest.Open(t, func() { root = tc.build() }, 300, 200)
			if w := root.LayoutBounds().W; w <= 0 || w >= 200 {
				t.Errorf("%v wide in a column of 300", w)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestMetricsFollowTheTheme(t *testing.T) {
	two := []Item{{"a", "One"}, {"b", "Two"}}
	ran := 0
	for _, tc := range []struct {
		name  string
		w, h  float32 // growth from Spacing 4 to 8
		build func() ui.Element
	}{
		{"Monogram", 40, 40, func() ui.Element { return Monogram("Jane") }},
		{"Kbd", 16, 8, func() ui.Element { return Kbd("S", false) }},
		{"KeyCombo", 40, 8, func() ui.Element { return KeyCombo([]string{"Ctrl", "K"}, false) }},
		{"InlineCode", 8, 4, func() ui.Element { return InlineCode("x") }},
		{"Label", 4, 0, func() ui.Element { return Label("Email", LabelOptions{Required: true}) }},
		{"DiffText", 8, 0, func() ui.Element { return DiffText("a", "b") }},
		{"LoadingDots", 6, 0, func() ui.Element { return LoadingDots("Loading") }},
		{"AnchorHeading", 8, 0, func() ui.Element { return AnchorHeading("Docs", "a", AnchorHeadingOptions{}) }},
		{"ExternalLink", 4, 0, func() ui.Element { return ExternalLink("Docs", "u", ExternalLinkOptions{}) }},
		{"PullQuote", 0, 12, func() ui.Element { return PullQuote("Quote", "Author") }},
		{"BulletList", 0, 8, func() ui.Element { return BulletList(two) }},
		{"NumberedList", 0, 8, func() ui.Element { return NumberedList(two) }},
		{"DefinitionList", 0, 12, func() ui.Element { return DefinitionList([]Definition{{"a", "A", "B"}, {"b", "C", "D"}}) }},
		{"Prose", 0, 16, func() ui.Element { return Prose(two) }},
		{"Clamp", 0, 16, func() ui.Element { return Clamp("Text", 2, ui.NewSignal(false), ClampOptions{}) }},
		{"ReadMore", 0, 16, func() ui.Element { return ReadMore("Text", 2, ui.NewSignal(false), ReadMoreOptions{}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			var c *ui.Context
			var root ui.Element
			tt := uitest.Open(t, func() {
				c = ui.Current()
				ui.Row().Children(func() { root = tc.build() })
			}, 400, 300)
			before := root.LayoutBounds()
			th := ui.LightTheme()
			th.Spacing = 8
			c.SetTheme(th)
			tt.Advance(2 * time.Second)
			after := root.LayoutBounds()
			if w, h := after.W-before.W, after.H-before.H; !same(w, tc.w) || !same(h, tc.h) {
				t.Errorf("grew by %v x %v, want %v x %v", w, h, tc.w, tc.h)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func same(a, b float32) bool { return a-b < 0.01 && b-a < 0.01 }

func TestBlockquoteBarAtAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		Blockquote("Quoted words")
	}, 300, 200)
	if x := uitest.Find(t, tt, "Quoted words").X; x != 14 {
		t.Errorf("text at %v, want 14 behind bar and gap", x)
	}
	th := ui.LightTheme()
	th.Spacing = 8
	c.SetTheme(th)
	tt.Advance(time.Second)
	if x := uitest.Find(t, tt, "Quoted words").X; x != 28 {
		t.Errorf("text at %v with double spacing, want 28", x)
	}
}

// large has another font size and radius.
func large() *ui.Theme {
	th := ui.LightTheme()
	th.FontSize, th.Radius = 20, 12
	return th
}

func TestTypeFollowsTheTheme(t *testing.T) {
	size := func(v float32) s.Attr { return s.FontSize(v) }
	mono := s.Font("monospace")
	ran := 0
	for _, tc := range []struct {
		name  string
		build func()
		want  s.Attr // the look of "Words" at font size 20
	}{
		{"Caption", func() { Caption("Words") }, size(17)},
		{"Display", func() { Display("Words") }, s.Of(bold, size(60))},
		{"Eyebrow", func() { Eyebrow("Words") }, s.Of(bold, size(17))},
		{"Heading 1", func() { Heading("Words", 1) }, s.Of(bold, size(40))},
		{"Heading 6", func() { Heading("Words", 6) }, s.Of(bold, size(17))},
		{"InlineCode", func() { InlineCode("Words") }, s.Of(mono, s.Padding(2, 4), size(17))},
		{"Kbd", func() { Kbd("Words", false) }, s.Of(mono, size(17))},
		{"Lead", func() { Lead("Words") }, size(25)},
		{"Overline", func() { Overline("Words") }, s.Of(size(15), s.LetterSpacing(1.6))},
		{"PullQuote", func() { PullQuote("Words", "Author") }, size(30)},
		{"Ruby", func() { Ruby("Base", "Words") }, size(15)},
		{"Title", func() { Title("Words") }, s.Of(bold, size(25))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			text := "Words"
			if tc.name == "Overline" {
				text = "WORDS"
			}
			var c *ui.Context
			var want ui.Element
			tt := uitest.Open(t, func() {
				c = ui.Current()
				ui.Row().Children(tc.build)
				want = ui.Text(text).Style(hugged, tc.want).Label("reference")
			}, 400, 300)
			c.SetTheme(large())
			tt.Advance(2 * time.Second)
			got, ref := uitest.Find(t, tt, text), want.LayoutBounds()
			if !same(got.W, ref.W) || !same(got.H, ref.H) {
				t.Errorf("%v x %v, want %v x %v", got.W, got.H, ref.W, ref.H)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestSizesFollowTheTheme(t *testing.T) {
	var c *ui.Context
	var number ui.Element
	tt := uitest.Open(t, func() {
		c = ui.Current()
		Kbd("S", false)
		DefinitionList([]Definition{{"a", "Term", "Description"}})
		Footnote(1, longText, ui.NewSignal(true))
		number = ui.Text("1").Style(hugged, s.FontSize(15))
	}, 700, 600)
	c.SetTheme(large())
	tt.Advance(2 * time.Second)
	if w := uitest.Find(t, tt, "Term").W; w != 200 {
		t.Errorf("term %v wide, want 200", w)
	}
	if w := uitest.Find(t, tt, longText).W; w <= 24*16 || w > 24*20 {
		t.Errorf("note %v wide, want up to 480", w)
	}
	if h, want := uitest.Find(t, tt, "1").H, number.LayoutBounds().H; !same(h, want) {
		t.Errorf("number %v high, want %v", h, want)
	}
	// The default radius of 6 covers this pixel.
	if !near(tt.Image(), 2, 2, large().Background) {
		t.Errorf("the cap's corner is %v", tt.Image().RGBAAt(2, 2))
	}
}
