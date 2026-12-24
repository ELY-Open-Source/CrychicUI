package overlay

import (
	"image"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCommandPalette(t *testing.T) {
	commands := []MenuItem{{"open", "Open file", "", "Ctrl O"}, {"save", "Save file", "", ""}, {"all", "Save all", "", ""}}
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		ui.Text("Editor")
		CommandPalette("Commands", commands, chosen, open, CommandPaletteOptions{})
	}, 600, 500)
	before := uitest.Baseline()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !open.Peek() || !tt.HasText("Open file") {
		t.Fatalf("Cmd+K: open %v, %q", open.Peek(), tt.Texts())
	}
	tt.Type("save")
	tt.Frame()
	if tt.HasText("Open file") {
		t.Fatalf("filter %q", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosen.Peek() != "all" || open.Peek() {
		t.Fatalf("chose %q, open %v", chosen.Peek(), open.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosen.Peek() != "open" {
		t.Errorf("reopened palette kept its query or highlight: chose %q", chosen.Peek())
	}
	uitest.Cues(t, before, sound.Open, sound.Select, sound.Open, sound.Select)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("zzz")
	tt.Frame()
	if !tt.HasText("No matching commands") {
		t.Errorf("empty %q", tt.Texts())
	}
}

func TestSpotlightSearch(t *testing.T) {
	groups := []ResultGroup{{"Files", []Result{{"main", "main.go"}, {"notes", "notes.md"}}}, {"People", []Result{{"ada", "Ada"}, {"alan", "Alan"}}}}
	chosen, open, changed := ui.NewSignal(""), ui.NewSignal(true), 0
	tt := uitest.Open(t, func() {
		SpotlightSearch("Search", groups, chosen, open, SpotlightSearchOptions{OnAction: heard(&changed), OnClose: bump(&changed)})
	}, 800, 600)
	if !tt.HasText("Files") || !tt.HasText("People") {
		t.Fatalf("groups %q", tt.Texts())
	}
	before := uitest.Baseline()
	tt.Type("a")
	tt.Frame()
	if tt.HasText("notes.md") || !tt.HasText("main.go") {
		t.Fatalf("filter a %q", tt.Texts())
	}
	tt.Type("d")
	tt.Frame()
	if tt.HasText("Files") || !tt.HasText("Ada") {
		t.Fatalf("filter ad %q", tt.Texts())
	}
	uitest.Click(t, tt, "Ada")
	if chosen.Peek() != "ada" || open.Peek() || changed != 1 {
		t.Errorf("chose %q, open %v, changed %d", chosen.Peek(), open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
}

func TestLightbox(t *testing.T) {
	img := func() *ui.Bitmap { return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 8, 8))) }
	photos := []Photo{{"beach", img(), "Beach"}, {"hills", img(), "Hills"}}
	at, open, changed := ui.NewSignal("beach"), ui.NewSignal(true), 0
	tt := uitest.Open(t, func() {
		Lightbox("Photos", photos, at, open, LightboxOptions{OnChange: bump(&changed), OnClose: bump(&changed)})
	}, 800, 600)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Next")
	if at.Peek() != "hills" || !tt.Animating() || !tt.HasText("Hills") {
		t.Fatalf("next: at %q, %q", at.Peek(), tt.Texts())
	}
	uitest.Rests(t, tt, "slide")
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if at.Peek() != "beach" {
		t.Errorf("Left: at %q", at.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || changed != 3 {
		t.Errorf("Escape: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Swipe, sound.Swipe)
	panics(t, `overlay: Lightbox "x" needs images, a caption each or none, a shown one and open`, func() {
		Lightbox("x", []Photo{{"a", img(), "one"}, {"b", img(), ""}}, ui.NewSignal("a"), ui.NewSignal(true), LightboxOptions{})
	})
}
