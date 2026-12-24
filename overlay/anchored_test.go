package overlay

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPopoverCardAndQuickView(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		PopoverCard(toggle("Info", open), open, func() { ui.Text("Details") }).OnChange(bump(&changed))
	}, 600, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Info")
	if !tt.HasText("Details") || !tt.Animating() {
		t.Fatalf("did not scale in: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "PopoverCard")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || changed != 1 {
		t.Errorf("Escape: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open)

	open = ui.NewSignal(false)
	tq := uitest.Open(t, func() {
		QuickView(toggle("Row 1", open), "Invoice", open, QuickViewOptions{}, func() { ui.Text("Total") })
	}, 600, 400)
	before = uitest.Baseline()
	uitest.Click(t, tq, "Row 1")
	if !tq.HasText("Total") {
		t.Fatalf("quick view %q", tq.Texts())
	}
	uitest.Click(t, tq, "Close")
	if open.Peek() {
		t.Error("quick view still open")
	}
	uitest.Cues(t, before, sound.Open)
}

func TestQuickViewCoversItsAnchor(t *testing.T) {
	open := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(180, 250)).Children(func() {
			QuickView(toggle("Row 1", open), "Invoice", open, QuickViewOptions{}, func() { ui.Text("Total") })
		})
	}, 600, 400)
	uitest.Rests(t, tt, "QuickView")
	a, card := middle(uitest.Find(t, tt, "Row 1")), middle(uitest.Find(t, tt, "Invoice"))
	if d := a.Y - card.Y; d < -2 || d > 2 {
		t.Errorf("card centered at %+v, anchor at %+v", card, a)
	}
}

func TestHoverCardAndRichTooltip(t *testing.T) {
	tt := uitest.Open(t, func() {
		a := ui.Box().Label("Ada").Style(s.Width(100), s.Height(32)).Children(func() { ui.Text("Ada") })
		HoverCard("Profile", a, func() { ui.Text("Mathematician") })
	}, 600, 400)
	if tt.HasText("Mathematician") {
		t.Fatal("shown before hover")
	}
	r := uitest.Find(t, tt, "Ada")
	tt.MoveTo(middle(r))
	tt.Frame()
	if !tt.HasText("Mathematician") || !tt.Animating() {
		t.Fatalf("hover did not fade it in: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "HoverCard")
	card := uitest.Find(t, tt, "Profile")
	// Cross the gap in steps, a frame apart.
	for _, y := range []float32{r.Y + r.H + 2, r.Y + r.H + 5, card.Y + card.H/2} {
		tt.MoveTo(ui.Point{X: card.X + card.W/2, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	if !tt.HasText("Mathematician") {
		t.Fatal("left on its way into the card")
	}
	tt.MoveTo(ui.Point{X: 590, Y: 390})
	tt.Frame()
	if !tt.HasText("Mathematician") {
		t.Fatal("went before its grace")
	}
	tt.Advance(hoverGrace + 50*time.Millisecond)
	if tt.HasText("Mathematician") {
		t.Error("stayed after the pointer left")
	}

	tr := uitest.Open(t, func() { RichTooltip(block("Share", 100, 32), "Share", "Send a link to others") }, 600, 400)
	tr.MoveTo(middle(uitest.Find(t, tr, "Share")))
	tr.Advance(time.Second)
	if !tr.HasText("Send a link to others") {
		t.Fatalf("tip did not show: %q", tr.Texts())
	}
	if tip := uitest.Find(t, tr, "Send a link to others"); is(tr, tip.X+1, tip.Y+1, ui.LightTheme().Background) {
		t.Error("the tip text is not on the tip")
	}
	panics(t, `overlay: RichTooltip "x" needs a title and text`, func() { RichTooltip(ui.Box(), "x", "") })
}

func TestCoachmark(t *testing.T) {
	open, changed := ui.NewSignal(true), 0
	tt := uitest.Open(t, func() {
		Coachmark(block("Export", 100, 32), "New: export", "Save as PDF here.", open, CoachmarkOptions{}).OnChange(bump(&changed))
	}, 600, 400)
	if !tt.HasText("Save as PDF here.") || !tt.Animating() {
		t.Fatalf("tip %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Got it")
	if open.Peek() || changed != 1 || tt.HasText("Save as PDF here.") {
		t.Errorf("got it: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Close)
}

func TestNotificationPanel(t *testing.T) {
	open := ui.NewSignal(false)
	groups := []NoticeGroup{
		{"today", "Today", []Notice{{"build", "Build passed", "main is green", true}, {"comment", "New comment", "On PR 12", true}}},
		{"earlier", "Earlier", []Notice{{"deploy", "Deployed", "v1.2", false}}}}
	tt := uitest.Open(t, func() { NotificationPanel("Notifications", groups, open, NotificationPanelOptions{}) }, 600, 500)
	if !tt.HasText("2") {
		t.Fatalf("unread badge %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Notifications")
	if !open.Peek() || !tt.HasText("Earlier") || !tt.HasText("On PR 12") {
		t.Fatalf("panel %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Open)
	shut := uitest.Open(t, func() {
		NotificationPanel("Bell", []NoticeGroup(nil), ui.NewSignal(false), NotificationPanelOptions{})
	}, 400, 300)
	uitest.Click(t, shut, "Bell")
	if !shut.HasText("You're all caught up") {
		t.Errorf("empty panel %q", shut.Texts())
	}
}

func TestMenuAndContextMenu(t *testing.T) {
	list := []MenuItem{{"rename", "Rename", "pencil", "F2"}, {"delete", "Delete", "trash-2", ""}}
	chosen, open, changed := ui.NewSignal(""), ui.NewSignal(false), 0
	tt := uitest.Open(t, func() { Menu("Actions", list, chosen, open).OnChange(bump(&changed)) }, 600, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Actions")
	if !open.Peek() || !tt.HasText("F2") {
		t.Fatalf("menu %q", tt.Texts())
	}
	uitest.Click(t, tt, "Delete")
	if chosen.Peek() != "delete" || open.Peek() || changed != 2 {
		t.Errorf("menu pick: chosen %q, open %v, changed %d", chosen.Peek(), open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open, sound.Select)

	chosen, open = ui.NewSignal(""), ui.NewSignal(false)
	atChange := ""
	tc := uitest.Open(t, func() {
		ContextMenu("File actions", block("File", 120, 40), list, chosen, open).OnChange(func() { atChange = chosen.Peek() })
	}, 600, 400)
	before = uitest.Baseline()
	if err := tc.RightClick("File"); err != nil {
		t.Fatal(err)
	}
	tc.Frame()
	if !open.Peek() || !tc.HasText("Rename") {
		t.Fatalf("right click: open %v, %q", open.Peek(), tc.Texts())
	}
	if tc.SystemMenu() != nil {
		t.Error("a system menu opened too")
	}
	uitest.Click(t, tc, "Rename")
	if chosen.Peek() != "rename" || open.Peek() || atChange != "rename" {
		t.Errorf("context pick: chosen %q, open %v, OnChange saw %q", chosen.Peek(), open.Peek(), atChange)
	}
	uitest.Rests(t, tc, "picked")
	if err := tc.Focus("File"); err != nil {
		t.Fatal(err)
	}
	tc.Key(ui.Shift, ui.KeyF10)
	tc.Frame()
	if !open.Peek() {
		t.Error("Shift+F10 did not open the menu")
	}
	uitest.Cues(t, before, sound.Open, sound.Select, sound.Open)
	panics(t, `overlay: Menu "x" needs items and a choice or -1`, func() { Menu("x", list, ui.NewSignal("other"), ui.NewSignal(false)) })
}
