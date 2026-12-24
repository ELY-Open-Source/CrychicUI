package content

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestPrevNextSteps(t *testing.T) {
	pages, current, changes := []Page{{"quick", "Quickstart"}, {"setup", "Studio setup"}, {"book", "Book a kiln"}}, ui.NewSignal("quick"), new(int)
	tt := uitest.Open(t, within(480, func() { changes = edits(PrevNext(pages, current, PrevNextOptions{})) }), 480, 300)
	uitest.Rests(t, tt, "the links")
	lacks(t, tt, "Previous")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Studio setup")
	uitest.Click(t, tt, "Book a kiln")
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	keeps(t, "current", current, "book")
	changed(t, changes, 2)
	lacks(t, tt, "Next")
	current.Set("setup")
	tt.Frame()
	shows(t, tt, "Previous", "Quickstart", "Next", "Book a kiln")
	changed(t, changes, 2)
	const bad = "content: PrevNext needs pages and a current one, got 3 pages"
	panics(t, bad, func() { PrevNext(pages, ui.NewSignal("none"), PrevNextOptions{}) })
	panics(t, "content: PrevNext needs pages and a current one, got 0 pages", func() { PrevNext(nil, ui.NewSignal(""), PrevNextOptions{}) })
	panics(t, `content: PrevNext item "A" is blank or repeated`, func() { PrevNext([]Page{{"a", "A"}, {"b", "A"}}, ui.NewSignal("a"), PrevNextOptions{}) })
	refuses(t, tt, bad, func() { current.Set("none") })
}

func TestPrevNextKeepsFocus(t *testing.T) {
	pages, current := []Page{{"a", "One"}, {"b", "Two"}, {"c", "Three"}}, ui.NewSignal("a")
	tt := uitest.Open(t, within(480, func() { PrevNext(pages, current, PrevNextOptions{}) }), 480, 300)
	uitest.Click(t, tt, "Two")
	if !tt.Focused("Three") {
		t.Error("the next link lost the focus as its page changed")
	}
}

func TestEditLinkOpens(t *testing.T) {
	url, opened := "https://github.com/glaze-studio/docs/edit/main/kilns.md", 0
	tt := open(t, func() { EditLink(url, time.Time{}, EditLinkOptions{OnOpen: func() { opened++ }}) }, 480, 200)
	if tt.HasText("Updated") {
		t.Errorf("a zero date still shows: %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Edit this page")
	uitest.Cues(t, before, sound.Tap)
	if !slices.Equal(tt.OpenedURLs(), []string{url}) || opened != 1 {
		t.Errorf("opened %q, reported %d", tt.OpenedURLs(), opened)
	}
	panics(t, `content: EditLink "Edit this page" needs a url`, func() { EditLink(" ", time.Time{}, EditLinkOptions{}) })
}

func TestWasHelpfulVotes(t *testing.T) {
	vote, changes := ui.NewSignal(Unrated), new(int)
	tt := open(t, func() { changes = edits(WasHelpful(vote, WasHelpfulOptions{})) }, 480, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Yes")
	uitest.Click(t, tt, "Yes")
	uitest.Click(t, tt, "No")
	uitest.Cues(t, before, sound.Pop, sound.Pop)
	keeps(t, "vote", vote, NotHelped)
	changed(t, changes, 2)
	shows(t, tt, "Thanks for the feedback.")
	uitest.Rests(t, tt, "the vote")
	redraws(t, tt, "Yes", uitest.Find(t, tt, "Yes"), func() { vote.Set(Helped) })
	checked(t, tt, "Yes", true)
	checked(t, tt, "No", false)
	vote.Set(Unrated)
	tt.Frame()
	lacks(t, tt, "Thanks for the feedback.")
	changed(t, changes, 2)
	const bad = `content: WasHelpful "Was this page helpful?" needs a known vote`
	panics(t, bad, func() { WasHelpful(ui.NewSignal(Helpful(7)), WasHelpfulOptions{}) })
	panics(t, bad, func() { WasHelpful(nil, WasHelpfulOptions{}) })
	refuses(t, tt, bad, func() { vote.Set(7) })
}

func TestDocCrumbsAndEmbed(t *testing.T) {
	tt := open(t, func() {
		DocCrumbs([]string{"Docs", "API", "Webhooks"})
		Embed("Kiln 2", EmbedOptions{Host: "glaze.studio"}, func() { ui.Text("Peak 2232°F") })
	}, 480, 400)
	shows(t, tt, "Webhooks", "glaze.studio", "Peak 2232°F")
	panics(t, "content: DocCrumbs has a blank part", func() { DocCrumbs([]string{"Docs", ""}) })
	panics(t, `content: Embed "Kiln" needs a title and a body`, func() { Embed("Kiln", EmbedOptions{}, nil) })
}

func versions() []DocVersion {
	return []DocVersion{{ID: "32", Name: "v3.2", Latest: true}, {ID: "31", Name: "v3.1"}, {ID: "30", Name: "v3.0"}}
}

func TestVersionSelectPicks(t *testing.T) {
	current, changes := ui.NewSignal("32"), new(int)
	tt := open(t, func() { changes = edits(VersionSelect(versions(), current, VersionSelectOptions{})) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Docs version")
	uitest.Settles(t, tt, "the menu")
	uitest.Click(t, tt, "v3.1")
	uitest.Cues(t, before, sound.Open, sound.Select)
	keeps(t, "current", current, "31")
	// Opening and picking each report.
	changed(t, changes, 2)
	uitest.Rests(t, tt, "the choice")
	shows(t, tt, "v3.1")
	lacks(t, tt, "Latest", "Versions")
	current.Set("32")
	tt.Frame()
	uitest.Rests(t, tt, "the version set from outside")
	shows(t, tt, "v3.2", "Latest")
	changed(t, changes, 2)
	const bad = `content: VersionSelect "Docs version" needs a current version and at most one latest`
	panics(t, bad, func() {
		VersionSelect([]DocVersion{{ID: "a", Name: "a", Latest: true}, {ID: "b", Name: "b", Latest: true}}, ui.NewSignal("a"), VersionSelectOptions{})
	})
	panics(t, bad, func() { VersionSelect(versions(), ui.NewSignal("v9"), VersionSelectOptions{}) })
	refuses(t, tt, bad, func() { current.Set("v9") })
}

func TestVersionSelectLongListScrolls(t *testing.T) {
	var versions []DocVersion
	for i := 40; i >= 1; i-- {
		versions = append(versions, DocVersion{ID: fmt.Sprint(i), Name: fmt.Sprintf("v%d.0", i)})
	}
	tt := open(t, func() { VersionSelect(versions, ui.NewSignal("40"), VersionSelectOptions{}) }, 400, 420)
	uitest.Click(t, tt, "Docs version")
	uitest.Settles(t, tt, "the menu")
	at := uitest.Find(t, tt, "v39.0").Center()
	for range 8 {
		tt.Scroll(at, 0, 400)
		tt.Advance(500 * time.Millisecond)
	}
	if l, ok := tt.Find("v1.0"); !ok || l.H == 0 || l.Y+l.H > 420 {
		t.Errorf("v1.0 out of reach: %v", l)
	}
}

func TestLinkCardOpens(t *testing.T) {
	url, opened := "https://docs.glaze.studio/api", 0
	tt := open(t, func() {
		LinkCard("API reference", "Every endpoint.", url, LinkCardOptions{OnOpen: func() { opened++ }})
	}, 480, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "API reference")
	uitest.Cues(t, before, sound.Tap)
	shows(t, tt, "docs.glaze.studio")
	if !slices.Equal(tt.OpenedURLs(), []string{url}) || opened != 1 {
		t.Errorf("opened %q, reported %d", tt.OpenedURLs(), opened)
	}
	panics(t, `content: LinkCard "API" needs a title and an absolute url: <nil>`, func() { LinkCard("API", "", "/api", LinkCardOptions{}) })
}

func TestCaptionedImageChecks(t *testing.T) {
	img := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	tt := open(t, func() {
		CaptionedImage(img, "A mug after a cone 6 firing.", CaptionedImageOptions{Credit: "Photo: Daniel"})
	}, 480, 500)
	shows(t, tt, "Photo: Daniel")
	const bad = `content: CaptionedImage "Mug" needs an image, a caption and a ratio of 0.25 to 4`
	panics(t, bad, func() { CaptionedImage(nil, "Mug", CaptionedImageOptions{}) })
	panics(t, bad, func() { CaptionedImage(img, "Mug", CaptionedImageOptions{Ratio: 5}) })
}

func TestReadingTimeMinutes(t *testing.T) {
	ran := 0
	for _, c := range []struct {
		words    int
		progress float64
		want     []string
	}{
		{1611, 0, []string{"8 min read"}},
		{0, 0, []string{"1 min read"}},
		{1611, 0.4, []string{"8 min read", "5 min left"}},
		{1611, 1, []string{"8 min read", "0 min left"}},
	} {
		ran++
		tt := uitest.Open(t, uitest.Padded(func() { ReadingTime(c.words, ReadingTimeOptions{Progress: fixed(c.progress)}) }), 400, 200)
		uitest.Rests(t, tt, "the texts")
		shows(t, tt, c.want...)
		if c.progress == 0 && tt.HasText("left") {
			t.Errorf("no progress still shows time left: %q", tt.Texts())
		}
	}
	if ran != 4 {
		t.Errorf("%d cases ran", ran)
	}
	panics(t, "content: ReadingTime needs 0 to 10M words, 50 to 1000 wpm and progress 0 to 1, got 10, 10, 0", func() { ReadingTime(10, ReadingTimeOptions{WPM: 10}) })
	panics(t, "content: ReadingTime needs 0 to 10M words, 50 to 1000 wpm and progress 0 to 1, got 10, 230, NaN", func() {
		ReadingTime(10, ReadingTimeOptions{Progress: fixed(math.NaN())})
	})
}

func TestReadingTimeFollows(t *testing.T) {
	words, share := ui.NewSignal(1611), ui.NewSignal(0.0)
	tt := uitest.Open(t, uitest.Padded(func() {
		ReadingTime(func() float64 { return float64(words.Get()) }, ReadingTimeOptions{Progress: share.Get})
	}), 400, 200)
	uitest.Rests(t, tt, "the texts")
	// The gauge lies left of the text.
	r := uitest.Find(t, tt, "8 min read")
	gauge := ui.Rect{X: 14, Y: r.Y - 4, W: 24, H: 24}
	redraws(t, tt, "the gauge", gauge, func() { share.Set(0.4) })
	shows(t, tt, "5 min left")
	words.Set(230)
	tt.Frame()
	uitest.Rests(t, tt, "the new texts")
	shows(t, tt, "1 min read", "1 min left")
	refuses(t, tt, "content: ReadingTime needs 0 to 10M words, 50 to 1000 wpm and progress 0 to 1, got 230, 230, 2", func() { share.Set(2) })
}

func TestStickyNoteKeepsTilt(t *testing.T) {
	shot := func(tilt float32) []byte {
		return open(t, func() { StickyNote("Wax the feet.", StickyNoteOptions{Tilt: tilt}) }, 300, 300).Image().Pix
	}
	if bytes.Equal(shot(8), shot(-8)) {
		t.Error("tilts 8 and -8 render the same")
	}
	const bad = `content: StickyNote "x" needs text, tint 0 to 3 and tilt -8 to 8`
	panics(t, bad, func() { StickyNote("x", StickyNoteOptions{Tint: 4}) })
	panics(t, bad, func() { StickyNote("x", StickyNoteOptions{Tilt: 9}) })
}

func TestQuoteAndTimelineChecks(t *testing.T) {
	d := func(day int) time.Time { return time.Date(2026, 10, day, 9, 0, 0, 0, time.UTC) }
	tt := open(t, func() {
		Quote("We stopped double-booking.", "Priya Nair", QuoteOptions{Role: "Owner"})
		StoryTimeline([]Beat{{ID: "a", Date: d(2), Title: "Thrown", Icon: "hand"}, {ID: "b", Date: d(9), Title: "Fired", Icon: "flame"}}, StoryTimelineOptions{})
	}, 480, 500)
	shows(t, tt, "Owner", "Oct 2026", "Fired")
	panics(t, `content: Quote by "" needs text and a source`, func() { Quote("x", "", QuoteOptions{}) })
	panics(t, `content: StoryTimeline beat "A" comes before the one above it`, func() {
		StoryTimeline([]Beat{{ID: "b", Date: d(9), Title: "B", Icon: "flame"}, {ID: "a", Date: d(2), Title: "A", Icon: "hand"}}, StoryTimelineOptions{})
	})
}

func TestPrintBarCopies(t *testing.T) {
	const kilns = "https://docs.glaze.studio/kilns"
	link, prints, copies := ui.NewSignal(kilns), 0, 0
	tt := open(t, func() {
		PrintBar(link, func() { prints++ }, PrintBarOptions{OnCopy: func() { copies++ }})
	}, 480, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Print")
	uitest.Click(t, tt, "Copy link")
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	shows(t, tt, "Link copied")
	if tt.Clipboard() != kilns || prints != 1 || copies != 1 {
		t.Errorf("clipboard %q, %d prints, %d copies", tt.Clipboard(), prints, copies)
	}
	link.Set("https://docs.glaze.studio/logs")
	tt.Frame()
	lacks(t, tt, "Link copied")
	link.Set(kilns)
	tt.Frame()
	shows(t, tt, "Link copied")
	tt.Advance(2100 * time.Millisecond)
	lacks(t, tt, "Link copied")
	panics(t, `content: PrintBar "Copy link" needs a link`, func() { PrintBar("", func() {}, PrintBarOptions{}) })
	panics(t, "content: PrintBar requires non-nil onPrint", func() { PrintBar(kilns, nil, PrintBarOptions{}) })
	refuses(t, tt, `content: PrintBar "Copy link" needs a link`, func() { link.Set("") })
}
