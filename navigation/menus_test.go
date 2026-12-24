package navigation

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var heads = []string{"Intro", "Setup", "Usage", "Notes"}

// body is a tall section with a unique marker text.
func body(title string) {
	ui.Box().Style(s.Height(260), s.NoShrink(true)).Children(func() { ui.Text("Body of " + title) })
}

func TestReading(t *testing.T) {
	tops := []float32{0, 300, 600, 900}
	for _, c := range []struct {
		y, max float32
		want   int
	}{{0, 1000, 0}, {295, 1000, 1}, {650, 1000, 2}, {1000, 1000, 3}} {
		if got := reading(tops, c.y, c.max); got != c.want {
			t.Errorf("reading at %v = %d, want %d", c.y, got, c.want)
		}
	}
	if got := reading([]float32{0, 0, 0}, 0, 0); got != 0 {
		t.Errorf("unmeasured reads %d", got)
	}
}

func TestTOC(t *testing.T) {
	jumps := 0
	tt := open(t, func() { TOC("Guide", heads, body, TOCOptions{}).Style(s.Height(300)).OnChange(tally(&jumps)) }, 700, 320)
	uitest.Rests(t, tt, "TOC")
	top := uitest.Find(t, tt, "Body of Intro").Y
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	scrolls(t, tt, "jump")
	if y := uitest.Find(t, tt, "Body of Usage").Y; y < top-1 || y > top+40 || jumps != 1 {
		t.Errorf("Usage's body at %v, the top at %v, jumps %d", y, top, jumps)
	}
	uitest.Cues(t, before, sound.Tap)
	title := uitest.Find(t, tt, "On this page")
	tt.Scroll(ui.Point{X: 40, Y: 150}, 0, 5000)
	uitest.Rests(t, tt, "to the end")
	img, accent := tt.Image(), ui.LightTheme().Accent
	lit := -1
	for y := int(title.Y + title.H); y < 320; y++ {
		if p := img.RGBAAt(int(title.X)+1, y); p.R == accent.R && p.G == accent.G && p.B == accent.B {
			lit = y
			break
		}
	}
	if b := box(t, tt, "Notes"); lit < int(b.Y) || lit >= int(b.Y+b.H) {
		t.Errorf("at the end the marker is at %d, the last heading at %v to %v", lit, b.Y, b.Y+b.H)
	}
}

func TestAnchorNav(t *testing.T) {
	jumps := 0
	tt := open(t, func() { AnchorNav("Guide", heads, body).Style(s.Height(300)).OnChange(tally(&jumps)) }, 600, 320)
	uitest.Rests(t, tt, "AnchorNav")
	top := uitest.Find(t, tt, "Body of Intro").Y
	before := uitest.Baseline()
	tt.ClickAt(middle(box(t, tt, "Notes")))
	scrolls(t, tt, "jump")
	if y := uitest.Find(t, tt, "Body of Notes").Y; y > top+120 || jumps != 1 {
		t.Errorf("Notes' body at %v, the top at %v, jumps %d", y, top, jumps)
	}
	uitest.Cues(t, before, sound.Tap)
}

var menuGroups = []LinkGroup{{"product", "Product", []string{"Pricing", "Changelog"}}, {"company", "Company", []string{"About", "Careers"}}}

func TestMegaMenu(t *testing.T) {
	var picked, heard [2]string
	shown, changed := ui.NewSignal(false), 0
	tt := open(t, func() {
		MegaMenu("Explore", menuGroups, func(g, l string) { picked = [2]string{g, l} }, shown).OnChange(func() { changed++; heard = picked })
	}, 700, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Explore")
	if !shown.Peek() || changed != 1 || !tt.HasText("Company") {
		t.Fatalf("open %v, changed %d, %q", shown.Peek(), changed, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	uitest.Rests(t, tt, "Escape")
	if shown.Peek() || changed != 2 {
		t.Errorf("Escape: open %v, changed %d", shown.Peek(), changed)
	}
	uitest.Click(t, tt, "Explore")
	uitest.Click(t, tt, "Careers")
	uitest.Rests(t, tt, "picked")
	want := [2]string{"company", "Careers"}
	if picked != want || heard != want || shown.Peek() || tt.HasText("Careers") || changed != 4 {
		t.Errorf("picked %v, heard %v, open %v, changed %d", picked, heard, shown.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open, sound.Open, sound.Tap)
	shown.Set(true)
	tt.Frame()
	if !tt.HasText("Careers") || changed != 4 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
	uitest.Cues(t, before, sound.Open, sound.Open, sound.Tap)
	panics(t, "navigation: MegaMenu needs a label, groups and a pick", func() { MegaMenu("x", menuGroups, nil, shown) })
	panics(t, `navigation: MegaMenu "x" needs open`, func() { MegaMenu("x", menuGroups, func(string, string) {}, nil) })
}

func TestMenuStrip(t *testing.T) {
	var picked [2]string
	opened, changed := ui.NewSignal(""), 0
	tt := open(t, func() {
		MenuStrip("Menu", menuGroups, func(g, l string) { picked = [2]string{g, l} }, opened).OnChange(tally(&changed))
	}, 700, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Company")
	if opened.Peek() != "company" || changed != 1 {
		t.Errorf("open %q, changed %d", opened.Peek(), changed)
	}
	uitest.Click(t, tt, "About")
	uitest.Rests(t, tt, "picked")
	if picked != [2]string{"company", "About"} || opened.Peek() != "" || tt.HasText("About") || changed != 2 {
		t.Errorf("picked %v, open %q, changed %d", picked, opened.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open, sound.Tap)
	opened.Set("product")
	tt.Frame()
	if !tt.HasText("Pricing") || changed != 2 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
	uitest.Click(t, tt, "Company")
	if opened.Peek() != "company" || !tt.HasText("About") {
		t.Errorf("from menu to menu: open %q, %q", opened.Peek(), tt.Texts())
	}
	panics(t, `navigation: MenuStrip "x" needs an open menu or -1`, func() { MenuStrip("x", menuGroups, func(string, string) {}, ui.NewSignal("none")) })
}

func TestNavDropdown(t *testing.T) {
	link, shown, changed := "", ui.NewSignal(false), 0
	tt := open(t, func() {
		NavDropdown("Docs", []string{"Guides", "API"}, func(l string) { link = l }, shown).OnChange(tally(&changed))
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Docs")
	uitest.Click(t, tt, "API")
	if link != "API" || shown.Peek() || changed != 2 {
		t.Errorf("picked %q, open %v, changed %d", link, shown.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open, sound.Tap)
}

func TestCommander(t *testing.T) {
	var chosen []string
	commands := []string{"Open file", "Save file", "Save all", "Close tab"}
	tt := open(t, func() {
		Commander("Commands", commands, func(c string) { chosen = append(chosen, c) }, CommanderOptions{})
	}, 500, 400)
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("save")
	if tt.HasText("Open file") || !tt.HasText("Save all") {
		t.Fatalf("filter %q", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(chosen, []string{"Save all", "Save all"}) {
		t.Errorf("chose %q", chosen)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	tt.Command("selectAll")
	tt.Type("zzz")
	if !tt.HasText("No matches") {
		t.Errorf("empty %q", tt.Texts())
	}
}

func TestCommanderParkedPointer(t *testing.T) {
	chosen := ""
	commands := []string{"Open file", "Save file", "Save all"}
	tt := open(t, func() { Commander("Commands", commands, func(c string) { chosen = c }, CommanderOptions{}) }, 500, 400)
	tt.MoveTo(middle(uitest.Find(t, tt, "Open file")))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if chosen != "Save file" {
		t.Errorf("a parked pointer kept the highlight: chose %q", chosen)
	}
}

func TestCommanderOneHighlight(t *testing.T) {
	commands := []string{"Open file", "Save file", "Save all"}
	tt := open(t, func() { Commander("Commands", commands, func(string) {}, CommanderOptions{}) }, 500, 400)
	uitest.Rests(t, tt, "Commander")
	tt.MoveTo(middle(uitest.Find(t, tt, "Save all")))
	uitest.Settles(t, tt, "hover")
	img, bg := tt.Image(), ui.LightTheme().Background
	var lit []string
	for _, cmd := range commands {
		r := box(t, tt, cmd)
		if p := img.RGBAAt(int(r.X)+3, int(r.Y+r.H/2)); p.R != bg.R || p.G != bg.G || p.B != bg.B {
			lit = append(lit, cmd)
		}
	}
	if len(lit) != 1 || lit[0] != "Save all" {
		t.Errorf("highlighted %q", lit)
	}
}
