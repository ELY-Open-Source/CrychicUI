package overlay

import (
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCalloutPopover(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		CalloutPopover(toggle("Tip", open), open, feedback.ToneDanger, "Careful", "This cannot be undone.").OnChange(bump(&changed))
	}, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Tip")
	uitest.Rests(t, tt, "callout")
	r, edge := uitest.Find(t, tt, "Careful"), 0
	for y := int(r.Y) + 4; y < int(r.Y+r.H)-4; y++ {
		if is(tt, r.X+2, float32(y), ui.LightTheme().Danger) {
			edge++
		}
	}
	if edge < int(r.H)/2 {
		t.Errorf("danger edge %d px of %v", edge, r.H)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || changed != 1 {
		t.Errorf("Escape: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open)
	panics(t, "overlay: unknown tone", func() { CalloutPopover(ui.Box(), ui.NewSignal(true), 9, "x", "") })
}

func TestInfoPopover(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() { InfoPopover("About tax", "Prices include VAT.", open).OnChange(bump(&changed)) }, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "About tax")
	if !open.Peek() || !tt.HasText("Prices include VAT.") {
		t.Fatalf("open %v, %q", open.Peek(), tt.Texts())
	}
	uitest.Rests(t, tt, "info")
	uitest.Click(t, tt, "About tax")
	if open.Peek() || changed != 2 {
		t.Errorf("second click: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open)
}

func TestConfirmPopover(t *testing.T) {
	open, yes := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		ConfirmPopover(toggle("Delete file", open), open, bump(&yes), ConfirmPopoverOptions{Question: "Delete it?"})
	}, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Delete file")
	uitest.Rests(t, tt, "confirm")
	uitest.Click(t, tt, "No")
	if open.Peek() || yes != 0 {
		t.Fatalf("No: open %v, yes %d", open.Peek(), yes)
	}
	uitest.Click(t, tt, "Delete file")
	if !tt.HasText("Delete it?") {
		t.Fatalf("question %q", tt.Texts())
	}
	uitest.Rests(t, tt, "confirm again")
	uitest.Click(t, tt, "Yes")
	if open.Peek() || yes != 1 {
		t.Errorf("Yes: open %v, yes %d", open.Peek(), yes)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap)
}

func TestSelectMenu(t *testing.T) {
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		SelectMenu("Color", []string{"Red", "Green", "Blue"}, chosen, open, SelectMenuOptions{})
	}, 500, 400)
	if !tt.HasText("Select") {
		t.Fatalf("placeholder %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Color")
	uitest.Rests(t, tt, "menu")
	tt.Type("bl")
	tt.Frame()
	gone(t, tt, "Red")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosen.Peek() != "Blue" || open.Peek() || !tt.HasText("Blue") {
		t.Errorf("Enter: chosen %q, open %v, %q", chosen.Peek(), open.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Select)
}

func TestMentionMenu(t *testing.T) {
	text, chosen, open := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		field := ui.TextInput(text).Label("Message").Style(s.Width(300)).OnChange(func() {
			if strings.HasSuffix(text.Peek(), "@") {
				open.Set(true)
			}
		})
		query := func() string { return text.Get()[strings.LastIndex(text.Get(), "@")+1:] }
		MentionMenu("People", field, query, []string{"Ada", "Adam", "Bob"}, chosen, open, MentionMenuOptions{})
	}, 500, 400)
	uitest.Click(t, tt, "Message")
	tt.Type("hi @")
	tt.Frame()
	if !open.Peek() || !tt.HasText("Bob") {
		t.Fatalf("@ did not open: %q", tt.Texts())
	}
	tt.Type("ad")
	tt.Frame()
	gone(t, tt, "Bob")
	before := uitest.Baseline()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosen.Peek() != "Adam" || open.Peek() {
		t.Fatalf("pick: chosen %q, open %v", chosen.Peek(), open.Peek())
	}
	uitest.Cues(t, before, sound.Select)
	tt.Type(" @")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || !strings.HasSuffix(text.Peek(), " @") {
		t.Errorf("Escape: open %v, text %q", open.Peek(), text.Peek())
	}
}

func TestSlashMenu(t *testing.T) {
	text, chosen, open := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)
	commands := []MenuItem{{"heading", "Heading", "heading", ""}, {"image", "Image", "image", ""}, {"table", "Table", "table", ""}}
	tt := uitest.Open(t, func() {
		field := ui.TextInput(text).Label("Note").Style(s.Width(300)).OnChange(func() {
			if strings.HasPrefix(text.Peek(), "/") {
				open.Set(true)
			}
		})
		query := func() string { return strings.TrimPrefix(text.Get(), "/") }
		SlashMenu("Blocks", field, query, commands, chosen, open, SlashMenuOptions{})
	}, 500, 400)
	uitest.Click(t, tt, "Note")
	tt.Type("/ta")
	tt.Frame()
	r := uitest.Find(t, tt, "Table")
	// A press sliding off a row keeps typing here.
	tt.Press(middle(r), 0)
	off := ui.Point{X: r.X + r.W/2, Y: r.Y - 40}
	tt.MoveTo(off)
	tt.Release(off)
	tt.Frame()
	tt.Type("b")
	tt.Frame()
	if text.Peek() != "/tab" || !open.Peek() {
		t.Fatalf("slid-off press: text %q, open %v", text.Peek(), open.Peek())
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	before := uitest.Baseline()
	tt.ClickAt(middle(uitest.Find(t, tt, "Table")))
	tt.Frame()
	if chosen.Peek() != "table" || open.Peek() {
		t.Fatalf("click: chosen %q, open %v", chosen.Peek(), open.Peek())
	}
	uitest.Cues(t, before, sound.Select)
	tt.Type("x")
	tt.Frame()
	if text.Peek() != "/tax" {
		t.Errorf("the field lost focus to the menu: %q", text.Peek())
	}
}
