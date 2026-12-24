package typography

import (
	"fmt"
	"image"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func near(img *image.RGBA, x, y int, want s.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) bool { return a-b < 4 || b-a < 4 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}

// inked counts pixels of r that show exactly ink.
func inked(tt *ui.Tester, r ui.Rect, ink s.Color) int {
	n, img := 0, tt.Image()
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); p.R == ink.R && p.G == ink.G && p.B == ink.B {
				n++
			}
		}
	}
	return n
}

// darkness sums how far r is from white.
func darkness(tt *ui.Tester, r ui.Rect) int {
	n, img := 0, tt.Image()
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			n += 3*255 - int(p.R) - int(p.G) - int(p.B)
		}
	}
	return n
}

// bottom is the pixel row of a line under r.
func bottom(r ui.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: float32(math.Round(float64(r.Y + r.H - 1))), W: r.W, H: 1}
}

func textCount(tt *ui.Tester, want string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == want {
			n++
		}
	}
	return n
}

// refuses checks that view panics with want.
func refuses(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 10, 10, 1) })
}

func TestNilValuesPanic(t *testing.T) {
	var (
		text, words = (func() string)(nil), "Words"
		sig         *ui.Signal[string]
		num         *ui.Signal[float64]
		on          *ui.Signal[bool]
	)
	ran := 0
	for _, tc := range []struct {
		name, param string
		view        func()
	}{
		{"Abbr", "abbr", func() { Abbr(sig, words) }},
		{`Abbr "Words"`, "full", func() { Abbr(words, text) }},
		{"AnchorHeading", "text", func() { AnchorHeading(sig, "a", AnchorHeadingOptions{}) }},
		{"Blockquote", "quote", func() { Blockquote(sig) }},
		{"BulletList", "items", func() { BulletList((func() []Item)(nil)) }},
		{"Bytes", "n", func() { Bytes(nil) }},
		{"Caption", "text", func() { Caption(text) }},
		{"Clamp", "text", func() { Clamp(text, 2, ui.NewSignal(false), ClampOptions{}) }},
		{"DefinitionList", "items", func() { DefinitionList((*ui.Signal[[]Definition])(nil)) }},
		{"DiffText", "deleted", func() { DiffText(sig, words) }},
		{`DiffText "Words"`, "inserted", func() { DiffText(words, sig) }},
		{"Display", "text", func() { Display(sig) }},
		{"Duration", "d", func() { Duration(nil) }},
		{"ExternalLink", "label", func() { ExternalLink(sig, "u", ExternalLinkOptions{}) }},
		{"Eyebrow", "text", func() { Eyebrow(sig) }},
		{`Footnote "1"`, "note", func() { Footnote(1, sig, ui.NewSignal(false)) }},
		{"Heading", "text", func() { Heading(sig, 1) }},
		{"Highlight", "text", func() { Highlight(sig) }},
		{"InlineCode", "text", func() { InlineCode(sig) }},
		{"Kbd", "label", func() { Kbd(sig, false) }},
		{`Kbd "Words"`, "pressed", func() { Kbd(words, on) }},
		{`KeyCombo "Ctrl+K"`, "matched", func() { KeyCombo([]string{"Ctrl", "K"}, on) }},
		{"Label", "text", func() { Label(sig, LabelOptions{}) }},
		{"Lead", "text", func() { Lead(sig) }},
		{"LoadingDots", "label", func() { LoadingDots(sig) }},
		{"Mark", "text", func() { Mark(sig) }},
		{`Money "USD"`, "amount", func() { Money(num, "USD") }},
		{"Money", "currency", func() { Money(num, sig) }},
		{"Monogram", "name", func() { Monogram(sig) }},
		{"Number", "value", func() { Number(num) }},
		{"NumberedList", "items", func() { NumberedList((*ui.Memo[[]Item])(nil)) }},
		{"Overline", "text", func() { Overline(sig) }},
		{"Paragraph", "text", func() { Paragraph(sig) }},
		{"Percent", "value", func() { Percent(num) }},
		{"Prose", "paragraphs", func() { Prose((func() []Item)(nil)) }},
		{"PullQuote", "quote", func() { PullQuote(sig, words) }},
		{`PullQuote "Words"`, "attribution", func() { PullQuote(words, sig) }},
		{"ReadMore", "text", func() { ReadMore(sig, 2, ui.NewSignal(false), ReadMoreOptions{}) }},
		{"RelativeTime", "when", func() { RelativeTime(nil, RelativeTimeOptions{}) }},
		{"Ruby", "base", func() { Ruby(sig, words) }},
		{`Ruby "Words"`, "annotation", func() { Ruby(words, sig) }},
		{"Subtitle", "text", func() { Subtitle(sig) }},
		{"TextLink", "label", func() { TextLink(text, "u", TextLinkOptions{}) }},
		{"Timestamp", "when", func() { Timestamp(nil) }},
		{"Title", "text", func() { Title(sig) }},
		{"Truncate", "text", func() { Truncate(sig) }},
	} {
		t.Run(tc.name+" "+tc.param, func(t *testing.T) {
			ran++
			refuses(t, fmt.Sprintf(nilValue, tc.name, tc.param), tc.view)
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

type name string

// Every form a caller may give shows the same.
func TestValueForms(t *testing.T) {
	uitest.Open(t, func() {
		text, n := ui.NewSignal("a"), ui.NewSignal(2.0)
		for i, got := range []string{str("a")(), str(name("a"))(), str(func() string { return "a" })(),
			ui.Untrack(str(text)), ui.Untrack(str(ui.NewMemo(text.Get)))} {
			if got != "a" {
				t.Errorf("text form %d reads %q", i, got)
			}
		}
		for i, got := range []float64{num(2)(), num(float32(2))(), num(2.0)(), num(func() float64 { return 2 })(),
			ui.Untrack(num(n)), ui.Untrack(num(ui.NewMemo(n.Get)))} {
			if got != 2 {
				t.Errorf("number form %d reads %v", i, got)
			}
		}
	}, 100, 100)
}

// openWith is uitest.Open for a window with settings.
func openWith(t *testing.T, view func(), o ui.TesterOptions) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(view, 300, 200, o)
	t.Cleanup(func() {
		if bad := slices.Concat(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites()); len(bad) > 0 {
			t.Errorf("reports: %q", bad)
		}
		tt.Close()
	})
	return tt
}

// Drawn and bound colors follow a switch to dark.
func TestDark(t *testing.T) {
	open, th := ui.NewSignal(false), ui.DarkTheme()
	tt := openWith(t, func() {
		Monogram("Jane doe")
		ReadMore(longText, 2, open, ReadMoreOptions{})
	}, ui.TesterOptions{})
	uitest.Settles(t, tt, "arrival")
	tt.SetDark(true)
	uitest.Rests(t, tt, "dark")
	if want := th.Background.Mix(th.Resolve(monogramOf("Jane doe").ink), 0.16); !near(tt.Image(), 20, 4, want) {
		t.Errorf("circle is %v, want %v", tt.Image().RGBAAt(20, 4), want)
	}
	// Outside the letters the faded tail is the background.
	r := uitest.Find(t, tt, longText)
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		if !near(tt.Image(), 299, y, th.Background) {
			t.Fatalf("tail is %v at %d, want %v", tt.Image().RGBAAt(299, y), y, th.Background)
		}
	}
}

// Reduce Motion stops what moves; fades go on.
func TestReduceMotion(t *testing.T) {
	tt := openWith(t, func() { Mark("match") }, ui.TesterOptions{ReduceMotion: true})
	back, corner := ui.LightTheme().Background, ui.Rect{W: 2, H: 2}
	start := darkness(tt, corner)
	uitest.Settles(t, tt, "Mark")
	if rest := darkness(tt, corner); start >= rest/2 {
		t.Errorf("the mark's fade was skipped: %d at first, %d at rest", start, rest)
	}
	sweep := openWith(t, func() { Highlight("mm") }, ui.TesterOptions{ReduceMotion: true})
	r := uitest.Find(t, sweep, "mm")
	if near(sweep.Image(), int(r.X+r.W)-1, int(r.Y+r.H)-2, back) {
		t.Error("the highlight still sweeps")
	}
	dots := openWith(t, func() { LoadingDots("Loading") }, ui.TesterOptions{ReduceMotion: true})
	dots.Advance(time.Second)
	if !dots.Animating() && !dots.FrameRequested() {
		t.Error("the dots stopped")
	}
}

func TestDotsFadeUnderReduceMotion(t *testing.T) {
	abbr := openWith(t, func() { Abbr("API", "Full term") }, ui.TesterOptions{ReduceMotion: true})
	line := bottom(uitest.Find(t, abbr, "API"))
	start := darkness(abbr, line)
	uitest.Settles(t, abbr, "Abbr")
	if rest := darkness(abbr, line); rest == 0 || start >= rest/2 {
		t.Errorf("Abbr's dots did not fade in: %d at first, %d at rest", start, rest)
	}
	dots := openWith(t, func() { LoadingDots("") }, ui.TesterOptions{ReduceMotion: true})
	// Skipped fades would show only the two end looks.
	looks := map[int]bool{}
	for range 60 {
		dots.Advance(16 * time.Millisecond)
		looks[darkness(dots, uitest.Find(t, dots, "."))] = true
	}
	if len(looks) < 4 {
		t.Errorf("a loading dot jumps between %d looks", len(looks))
	}
}
