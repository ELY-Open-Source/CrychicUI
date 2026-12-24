package typography

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

const badLink = "typography: link needs a label and URL"

func TestTextLink(t *testing.T) {
	clicks := 0
	tt := uitest.Open(t, func() {
		TextLink("Documentation", "https://example.com/docs", TextLinkOptions{OnOpen: func() { clicks++ }})
	}, 400, 200)
	r, accent := uitest.Find(t, tt, "Documentation"), ui.LightTheme().Accent
	line := func() int { return inked(tt, bottom(r), accent) }
	if line() > int(r.W)/2 {
		t.Error("underlined at rest")
	}
	tt.MoveTo(r.Center())
	uitest.Settles(t, tt, "TextLink underline")
	if got := line(); got < int(r.W) {
		t.Errorf("underline %d wide, want %v", got, r.W)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Documentation")
	uitest.Cues(t, before, sound.Tap)
	if opened := tt.OpenedURLs(); clicks != 1 || !slices.Equal(opened, []string{"https://example.com/docs"}) {
		t.Errorf("clicks %d, opened %q", clicks, opened)
	}
	tt.MoveTo(ui.Point{X: 390, Y: 190})
	uitest.Settles(t, tt, "TextLink leave")
	if line() > int(r.W)/2 {
		t.Error("the underline stayed")
	}
}

func TestLinkRole(t *testing.T) {
	tt := uitest.Open(t, func() { TextLink("Documentation", "u", TextLinkOptions{}) }, 400, 200)
	if _, ok := tt.AccessByRole(ui.RoleLink, "Documentation"); !ok {
		t.Error("no link for assistive technology")
	}
	if err := tt.Focus("Documentation"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if len(tt.OpenedURLs()) != 1 {
		t.Errorf("Enter opened %q", tt.OpenedURLs())
	}
}

func TestExternalLink(t *testing.T) {
	clicks := 0
	var root ui.Element
	tt := uitest.Open(t, func() {
		root = ExternalLink("Repository", "https://example.com/repo", ExternalLinkOptions{OnOpen: func() { clicks++ }})
	}, 400, 200)
	r, box := uitest.Find(t, tt, "Repository"), root.LayoutBounds()
	arrow := func() int {
		for x := r.X + r.W + 1; x < box.X+box.W+4; x++ {
			if darkness(tt, ui.Rect{X: x, Y: box.Y, W: 1, H: box.H - 2}) > 300 {
				return int(x)
			}
		}
		t.Fatal("no arrow")
		return 0
	}
	rest := arrow()
	tt.MoveTo(r.Center())
	uitest.Settles(t, tt, "ExternalLink hover")
	if got := arrow(); got != rest+2 {
		t.Errorf("arrow at %d, want %d", got, rest+2)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Repository")
	uitest.Cues(t, before, sound.Tap)
	if opened := tt.OpenedURLs(); clicks != 1 || !slices.Equal(opened, []string{"https://example.com/repo"}) {
		t.Errorf("clicks %d, opened %q", clicks, opened)
	}
}

func TestAnchorHeading(t *testing.T) {
	clicks := 0
	tt := uitest.Open(t, func() {
		AnchorHeading("Introduction", "intro", AnchorHeadingOptions{OnCopy: func() { clicks++ }})
	}, 400, 200)
	uitest.Settles(t, tt, "AnchorHeading")
	hash := uitest.Find(t, tt, "Copy anchor")
	if darkness(tt, hash) != 0 {
		t.Error("the anchor shows without a hover")
	}
	tt.MoveTo(uitest.Find(t, tt, "Introduction").Center())
	uitest.Settles(t, tt, "AnchorHeading hash")
	if darkness(tt, hash) == 0 {
		t.Error("a hover does not show the anchor")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy anchor")
	uitest.Cues(t, before, sound.Pop)
	if clicks != 1 || tt.Clipboard() != "#intro" {
		t.Errorf("clicks %d, clipboard %q", clicks, tt.Clipboard())
	}
	tt.MoveTo(ui.Point{X: 390, Y: 190})
	uitest.Settles(t, tt, "AnchorHeading leave")
	if darkness(tt, hash) != 0 {
		t.Error("the anchor stays after the hover")
	}
	refuses(t, "typography: AnchorHeading needs an anchor", func() { AnchorHeading("Title", "", AnchorHeadingOptions{}) })
}

func TestAnchorShowsOnKeyboardFocus(t *testing.T) {
	tt := uitest.Open(t, func() { AnchorHeading("Introduction", "intro", AnchorHeadingOptions{}) }, 400, 200)
	uitest.Settles(t, tt, "AnchorHeading")
	hash := uitest.Find(t, tt, "Copy anchor")
	inner := ui.Rect{X: hash.X + 1, Y: hash.Y + 1, W: hash.W - 2, H: hash.H - 2}
	tt.Key(0, ui.KeyTab)
	uitest.Rests(t, tt, "focus")
	if darkness(tt, inner) == 0 {
		t.Error("the focused anchor is hidden")
	}
}

func TestDisabledLinksIgnoreHover(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name  string
		build func()
	}{
		{"TextLink", func() { TextLink("Docs", "u", TextLinkOptions{}) }},
		{"ExternalLink", func() { ExternalLink("Docs", "u", ExternalLinkOptions{}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			off := ui.NewSignal(true)
			tt := uitest.Open(t, func() { ui.Box().Disabled(off).Children(tc.build) }, 300, 200)
			all, center := ui.Rect{W: 300, H: 200}, uitest.Find(t, tt, "Docs").Center()
			rest := darkness(tt, all)
			tt.MoveTo(center)
			uitest.Rests(t, tt, "hover while disabled")
			if got := darkness(tt, all); got != rest {
				t.Errorf("a disabled link reacts to the pointer: %d, want %d", got, rest)
			}
			tt.MoveTo(ui.Point{X: 290, Y: 190})
			off.Set(false)
			tt.Frame()
			tt.MoveTo(center)
			uitest.Settles(t, tt, "hover while enabled")
			off.Set(true)
			tt.Frame()
			uitest.Settles(t, tt, "disabled under the pointer")
			if got := darkness(tt, all); got != rest {
				t.Errorf("a link disabled under the pointer stays hovered: %d, want %d", got, rest)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestLinkValidation(t *testing.T) {
	refuses(t, badLink, func() { TextLink("", "https://example.com", TextLinkOptions{}) })
	refuses(t, badLink, func() { TextLink("Link", "", TextLinkOptions{}) })
	refuses(t, badLink, func() { ExternalLink("Link", "", ExternalLinkOptions{}) })
}

func TestLinkFollowsItsLabel(t *testing.T) {
	label := ui.NewSignal("Link")
	tt := uitest.Open(t, func() { TextLink(label, "u", TextLinkOptions{}) }, 300, 200)
	// A label that empties later is runtime data.
	label.Set("")
	tt.Frame()
	label.Set("Guide")
	tt.Frame()
	if !tt.HasExactText("Guide") || tt.HasText("Link") {
		t.Errorf("texts %q", tt.Texts())
	}
}
