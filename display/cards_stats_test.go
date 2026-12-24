package display

import (
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func hover(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r := uitest.Find(t, tt, text)
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	return r
}

func TestInfoCard(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() {
		InfoCard("Title", "Body text", func() { ui.Text("Footer") })
	}), 400, 200)
	r := hover(t, tt, "Title")
	uitest.Settles(t, tt, "InfoCard hover")
	if up := r.Y - uitest.Find(t, tt, "Title").Y; up != 2 {
		t.Errorf("hover lifts the card by %v, want 2", up)
	}
	shows(t, tt, "Body text", "Footer")
	plain := uitest.Open(t, func() { InfoCard("Title", "Body text", nil) }, 400, 200)
	shows(t, plain, "Title", "Body text")
}

func TestMediaCard(t *testing.T) {
	split := stripes()
	tt := uitest.Open(t, func() { MediaCard("Photo", "A useful caption", split) }, 400, 250)
	uitest.Rests(t, tt, "MediaCard")
	before := painted(tt, ui.Rect{W: 400, H: 200}, orange)
	hover(t, tt, "Photo")
	uitest.Settles(t, tt, "MediaCard zoom")
	// The outer bands move past the card's edge.
	if after := painted(tt, ui.Rect{W: 400, H: 200}, orange); before == 0 || after >= before {
		t.Errorf("hover shows %d of the edge's %d pixels, want fewer", after, before)
	}
	shows(t, tt, "A useful caption")
	refuses(t, "display: MediaCard needs an image", func() { MediaCard("Photo", "Body", nil) })
}

func TestStatCard(t *testing.T) {
	value, delta, th := ui.NewSignal(1234.5), ui.NewSignal(4.5), ui.LightTheme()
	tt := uitest.Open(t, func() { StatCard("Revenue", value, delta) }, 400, 200)
	uitest.Rests(t, tt, "StatCard")
	shows(t, tt, "Revenue", "1,234.5", "+4.5%")
	if painted(tt, uitest.Find(t, tt, "+4.5%"), th.Success) == 0 {
		t.Error("a rise is not green")
	}
	change(tt, value, 2345.5)
	uitest.Settles(t, tt, "StatCard value")
	shows(t, tt, "2,345.5")
	change(tt, delta, -3)
	uitest.Settles(t, tt, "StatCard delta")
	if painted(tt, uitest.Find(t, tt, "-3.0%"), th.Danger) == 0 {
		t.Error("a fall is not red")
	}
	later(t, "display: StatCard delta must be finite", delta, math.Inf(1), 1)
	later(t, "display: number must be finite", value, math.NaN(), 1)
}

func TestStat(t *testing.T) {
	value := ui.NewSignal(12.0)
	tt := uitest.Open(t, func() { Stat("Users", value) }, 300, 200)
	uitest.Rests(t, tt, "Stat")
	change(tt, value, 42)
	uitest.Settles(t, tt, "Stat value")
	shows(t, tt, "Users", "42")
	refuses(t, "display: number must be finite", func() { Stat("Users", math.Inf(-1)) })
}

func TestKPI(t *testing.T) {
	const bad = "display: KPI delta must be finite"
	value, delta, th := ui.NewSignal(12000.0), ui.NewSignal(2.5), ui.LightTheme()
	tt := uitest.Open(t, func() { KPI("Growth", value, delta) }, 400, 200)
	uitest.Settles(t, tt, "KPI arrow")
	shows(t, tt, "Growth", "12,000")
	arrow := func(name string, c s.Color) {
		t.Helper()
		r := uitest.Find(t, tt, tt.Texts()[1])
		if shape(tt, ui.Rect{X: r.X + r.W, Y: r.Y, W: 40, H: r.H}) != glyph(t, name, 16, c) {
			t.Errorf("a delta of %v does not show %s in %v", delta.Peek(), name, c)
		}
	}
	arrow("trending-up", th.Success)
	change(tt, value, 11000)
	uitest.Settles(t, tt, "KPI value")
	change(tt, delta, -2)
	uitest.Rests(t, tt, "KPI delta")
	shows(t, tt, "11,000")
	arrow("trending-down", th.Danger)
	change(tt, delta, 0)
	uitest.Rests(t, tt, "KPI delta")
	arrow("minus", th.TextMuted)
	later(t, bad, delta, math.NaN(), 0)
	refuses(t, bad, func() { KPI("Growth", 1, math.NaN()) })
}

func TestDelta(t *testing.T) {
	value, th := ui.NewSignal(1.5), ui.LightTheme()
	tt := uitest.Open(t, func() { Delta(value) }, 300, 200)
	uitest.Rests(t, tt, "Delta")
	for _, tc := range []struct {
		value float64
		text  string
		color s.Color
	}{{-2, "-2.0", th.Danger}, {0, "+0.0", th.TextMuted}, {3, "+3.0", th.Success}} {
		change(tt, value, tc.value)
		uitest.Settles(t, tt, "Delta value")
		if painted(tt, uitest.Find(t, tt, tc.text), tc.color) == 0 {
			t.Errorf("%s is not %v", tc.text, tc.color)
		}
	}
	later(t, "display: Delta value must be finite", value, math.NaN(), 1)
}

func TestListItem(t *testing.T) {
	ran := 0
	t.Run("clickable", func(t *testing.T) {
		ran++
		clicks := 0
		o := ListItemOptions{Icon: "inbox", OnClick: func() { clicks++ }}
		tt := uitest.Open(t, func() { ListItem("Inbox", "Three messages", o, func() { ui.Text("Now") }) }, 500, 200)
		if got, ok := tt.AccessByRole(ui.RoleButton, "Inbox"); !ok {
			t.Errorf("no button named Inbox: %v", got)
		}
		shows(t, tt, "Inbox", "Three messages", "Now")
		hover(t, tt, "Three messages")
		uitest.Settles(t, tt, "ListItem hover")
		if !near(tt.Image(), 250, 5, ui.LightTheme().SurfaceHover) {
			t.Error("the hovered row is not filled")
		}
		before := uitest.Baseline()
		uitest.Click(t, tt, "Inbox")
		if clicks != 1 {
			t.Errorf("clicks %d, want 1", clicks)
		}
		uitest.Cues(t, before, sound.Tap)
	})
	t.Run("static", func(t *testing.T) {
		ran++
		tt := uitest.Open(t, func() { ListItem("Inbox", "", ListItemOptions{}, nil) }, 500, 200)
		hover(t, tt, "Inbox")
		uitest.Settles(t, tt, "ListItem hover")
		before := uitest.Baseline()
		uitest.Click(t, tt, "Inbox")
		uitest.Cues(t, before)
		if _, ok := tt.AccessByRole(ui.RoleButton, "Inbox"); ok || len(tt.Texts()) != 1 {
			t.Errorf("static row is a button %v, texts %q", ok, tt.Texts())
		}
	})
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestDescriptionList(t *testing.T) {
	items := ui.NewSignalFunc([]KeyValuePair{{ID: "name", Key: "Name", Value: "Crychic"}, {ID: "kind", Key: "Kind", Value: "UI"}}, nil)
	tt := uitest.Open(t, func() { DescriptionList(items) }, 500, 200)
	uitest.Settles(t, tt, "DescriptionList")
	shows(t, tt, "Name", "Crychic", "Kind", "UI")
	made := tt.Stats().Made
	change(tt, items, []KeyValuePair{{ID: "name", Key: "Library", Value: "Mujica"}, {ID: "kind", Key: "Kind", Value: "UI"}})
	shows(t, tt, "Library", "Mujica")
	if n := tt.Stats().Made - made; n != 0 {
		t.Errorf("a new key and value made %d nodes, want none", n)
	}
}

func TestKeyValue(t *testing.T) {
	key, value := ui.NewSignal("Status"), ui.NewSignal("Old")
	tt := uitest.Open(t, func() { KeyValue(key, value) }, 300, 200)
	uitest.Rests(t, tt, "KeyValue")
	change(tt, value, "New")
	uitest.Settles(t, tt, "KeyValue")
	shows(t, tt, "Status", "New")
	change(tt, key, "State")
	shows(t, tt, "State", "New")
}

func TestTimeline(t *testing.T) {
	events := ui.NewSignalFunc([]TimelineItem{{"a", "Created"}, {"b", "Shipped"}}, nil)
	tt := uitest.Open(t, func() { Timeline(events) }, 400, 200)
	uitest.Settles(t, tt, "Timeline")
	shows(t, tt, "Created", "Shipped")
	border := ui.LightTheme().Border
	if n := painted(tt, all, border); n != 24 {
		t.Errorf("%d line pixels between two events, want one line of 24", n)
	}
	change(tt, events, []TimelineItem{{"a", "Drafted"}, {"b", "Shipped"}, {"c", "Praised"}})
	shows(t, tt, "Drafted", "Shipped", "Praised")
	uitest.Settles(t, tt, "Timeline event")
	if n := painted(tt, all, border); n != 48 {
		t.Errorf("%d line pixels between three events, want 48", n)
	}
}

func TestActivity(t *testing.T) {
	tt := uitest.Open(t, func() { Activity("Ada", "edited", "Spec", "now") }, 500, 200)
	uitest.Settles(t, tt, "Activity")
	shows(t, tt, "Ada", "edited", "Spec", "now")
	if r := uitest.Find(t, tt, "now"); r.X+r.W < 495 {
		t.Errorf("the time ends at %v, want the row's end", r.X+r.W)
	}
}

func TestRibbon(t *testing.T) {
	tt := uitest.Open(t, func() { Ribbon("New", func() { ui.Box().Style(s.Size(120, 80)) }) }, 300, 200)
	uitest.Settles(t, tt, "Ribbon")
	shows(t, tt, "New")
	accent := ui.LightTheme().Accent
	if in, every := painted(tt, ui.Rect{W: 120, H: 80}, accent), painted(tt, all, accent); in < 100 || every != in {
		t.Errorf("%d of %d ribbon pixels inside the content", in, every)
	}
}

func TestIndicator(t *testing.T) {
	th, color := ui.LightTheme(), ui.NewSignal(s.Palette.Accent)
	tt := uitest.Open(t, func() { Indicator(color) }, 100, 100)
	if !near(tt.Image(), 5, 5, th.Accent) {
		t.Error("the dot is not Accent")
	}
	change(tt, color, s.Palette.Success)
	uitest.Settles(t, tt, "Indicator color")
	if !near(tt.Image(), 5, 5, th.Success) {
		t.Error("the dot did not turn Success")
	}
}

func TestIconView(t *testing.T) {
	const bad = "display: IconView size must be finite and positive"
	name := ui.NewSignal("house")
	tt := uitest.Open(t, func() { IconView(name, IconViewOptions{}).Label("icon") }, 100, 100)
	uitest.Rests(t, tt, "IconView")
	if r := uitest.Find(t, tt, "icon"); r != (ui.Rect{W: 16, H: 16}) {
		t.Errorf("icon at %v, want 16 at the start", r)
	}
	change(tt, name, "settings")
	uitest.Settles(t, tt, "IconView swap")
	ink := ui.LightTheme().Text
	if shape(tt, ui.Rect{W: 100, H: 100}) != glyph(t, "settings", 16, ink) {
		t.Error("the icon did not turn to settings")
	}
	big := uitest.Open(t, func() { IconView("house", IconViewOptions{Size: 40}).Label("icon") }, 100, 100)
	if r := uitest.Find(t, big, "icon"); r != (ui.Rect{W: 40, H: 40}) {
		t.Errorf("icon at %v, want 40 at the start", r)
	}
	for _, size := range []float32{-1, float32(math.NaN()), float32(math.Inf(1))} {
		refuses(t, bad, func() { IconView("house", IconViewOptions{Size: size}) })
	}
}

func TestIconBox(t *testing.T) {
	th, color := ui.LightTheme(), ui.NewSignal(s.Color{})
	tt := uitest.Open(t, func() { IconBox("bell", IconBoxOptions{Color: color.Get}) }, 100, 100)
	uitest.Rests(t, tt, "IconBox")
	if painted(tt, all, th.Accent) == 0 {
		t.Error("the bell is not Accent without a color")
	}
	change(tt, color, s.Palette.Success)
	uitest.Settles(t, tt, "IconBox tint")
	if painted(tt, all, th.Accent) != 0 || painted(tt, all, th.Success) == 0 {
		t.Error("the bell did not turn Success")
	}
	change(tt, color, s.Color{R: 9, A: 255})
	uitest.Settles(t, tt, "IconBox tint")
	if painted(tt, all, th.Accent) == 0 {
		t.Error("a color that cannot paint is not Accent")
	}
}

func TestLogo(t *testing.T) {
	tt := uitest.Open(t, func() { Logo("sparkles", "CrychicUI") }, 300, 200)
	uitest.Settles(t, tt, "Logo turn")
	shows(t, tt, "CrychicUI")
}

func TestPlaceholder(t *testing.T) {
	const bad = "display: Placeholder size must be finite and positive"
	tt := uitest.Open(t, func() { Placeholder("Drop files", 160, 80) }, 300, 200)
	accent := ui.LightTheme().Accent
	if painted(tt, all, accent) != 0 {
		t.Error("the dashes are Accent at rest")
	}
	hover(t, tt, "Drop files")
	uitest.Settles(t, tt, "Placeholder hover")
	// The top edge between its round corners.
	if n := painted(tt, ui.Rect{X: 10, W: 140, H: 1}, accent); n < 20 || n > 110 {
		t.Errorf("%d of 140 pixels of the edge are dashes, want gaps between them", n)
	}
	refuses(t, bad, func() { Placeholder("Drop", 0, 10) })
	refuses(t, bad, func() { Placeholder("Drop", 10, float32(math.NaN())) })
}
