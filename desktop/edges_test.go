package desktop

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// focusHolds clicks name, shows optional copy, then presses Space.
func focusHolds(t *testing.T, what, name string, more func(), hits *int, view func()) {
	t.Helper()
	tt := show(t, view, 520, 700)
	click(t, tt, name)
	more()
	tt.Frame()
	uitest.Rests(t, tt, what)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if *hits != 2 {
		t.Errorf("%s: %d activations after copy appeared, want 2", what, *hits)
	}
}

func TestActionsKeepFocus(t *testing.T) {
	hits, detail := 0, ui.NewSignal("")
	hit := func() { hits++ }
	focusHolds(t, "ProgressWindow", "Cancel", func() { detail.Set("Exporting kiln logs to the studio drive") }, &hits, func() {
		ProgressWindow("Export", 3, 10, hit, ProgressWindowOptions{Detail: detail.Get})
	})
	hits = 0
	notes := list[string]()
	focusHolds(t, "UpdatePrompt", "Install update", func() { notes.Set([]string{"Faster kiln calendar"}) }, &hits, func() {
		UpdatePrompt("Glaze", "3.2", notes, hit, nothing, UpdatePromptOptions{})
	})
}

func TestStatusBarLongFactsWrap(t *testing.T) {
	left := []StatusItem{{ID: "sync", Icon: "cloud", Text: "Everything is synced to the studio", Tone: 1}}
	right := []StatusItem{{ID: "fire", Icon: "flame", Text: "Three firings scheduled for today", Tone: 2}}
	tt := show(t, within(320, func() { StatusBar(left, right) }), 520, 400)
	a := uitest.Find(t, tt, left[0].Text)
	b := uitest.Find(t, tt, right[0].Text)
	inside(t, "left fact", a, 10, 330)
	inside(t, "right fact", b, 10, 330)
	if a.Y < b.Y+b.H && b.Y < a.Y+a.H && a.X < b.X+b.W && b.X < a.X+a.W {
		t.Errorf("facts overlap: %v and %v", a, b)
	}
}

func TestWifiItemEmpty(t *testing.T) {
	current := ui.NewSignal("")
	tt := show(t, func() { WifiItem([]Network(nil), current, WifiItemOptions{}) }, 520, 500)
	click(t, tt, "Wi-Fi")
	uitest.Rests(t, tt, "menu")
	if !exact(tt, "No networks found") {
		t.Errorf("empty menu shows %q", tt.Texts())
	}
}

func TestSpacingScales(t *testing.T) {
	var c *ui.Context
	tt := show(t, func() {
		c = ui.Current()
		TitleTabs([]string{"Kiln"}, ui.NewSignal("Kiln"), nothing, TitleTabsOptions{})
		SnapLayouts(ui.NewSignal(Snap{Layout: -1}), SnapLayoutsOptions{})
	}, 600, 600)
	tab, zone := uitest.Find(t, tt, "Kiln"), uitest.Find(t, tt, "Layout 1, area 1")
	theme := *ui.LightTheme()
	theme.Spacing = 8
	c.SetTheme(&theme)
	tt.Frame()
	uitest.Rests(t, tt, "spacing")
	if r := uitest.Find(t, tt, "Kiln"); r.H <= tab.H {
		t.Errorf("tab %v at 4, %v at 8", tab, r)
	}
	if r := uitest.Find(t, tt, "Layout 1, area 1"); r.H < zone.H*1.9 {
		t.Errorf("zone %v at 4, %v at 8", zone, r)
	}
}
