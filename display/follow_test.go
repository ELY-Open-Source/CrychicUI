package display

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTwinIDsPanic(t *testing.T) {
	twins := []KeyValuePair{{ID: "a"}, {ID: "a"}}
	for want, view := range map[string]func(){
		"AvatarGroup":     func() { AvatarGroup([]AvatarGroupItem{{"a", "Ada"}, {"a", "Bo"}}, AvatarGroupOptions{}) },
		"Checklist":       func() { Checklist([]ChecklistItem{{ID: "a"}, {ID: "a"}}) },
		"DescriptionList": func() { DescriptionList(twins) },
		`IDCard "Ada"`:    func() { IDCard("Ada", nil, twins) },
		"Legend":          func() { Legend([]LegendItem{{ID: "a"}, {ID: "a"}}) },
		"StepList":        func() { StepList([]StepListItem{{"a", "One"}, {"a", "Two"}}, "a") },
		"Timeline":        func() { Timeline([]TimelineItem{{"a", "One"}, {"a", "Two"}}) },
	} {
		refuses(t, "display: "+want+" duplicate key a (keys must be unique)", view)
	}
	items := ui.NewSignalFunc([]KeyValuePair{{ID: "a"}}, nil)
	uitest.Open(t, func() { DescriptionList(items) }, 200, 100)
	later(t, "display: DescriptionList duplicate key a (keys must be unique)", items, twins, nil)
}

func TestNilsPanic(t *testing.T) {
	var text *ui.Signal[string]
	var number func() float64
	var on *ui.Signal[bool]
	var color func() s.Color
	var steps func() []StepListItem
	body := func() {}
	for want, view := range map[string]func(){
		"AccentCard requires non-nil content":         func() { AccentCard(nil) },
		`Achievement "Won" requires non-nil unlocked`: func() { Achievement("Won", "trophy", on) },
		"Avatar requires non-nil name":                func() { Avatar(text, nil) },
		"AvatarStatus requires non-nil name":          func() { AvatarStatus(text, nil, fixed(PresenceAway)) },
		`AvatarStatus "Ada" requires non-nil status`:  func() { AvatarStatus("Ada", nil, nil) },
		"Badge requires non-nil text":                 func() { Badge(text, BadgeOptions{}) },
		"Comparison requires non-nil before":          func() { Comparison(number, 1) },
		"Comparison requires non-nil after":           func() { Comparison(1, number) },
		"CountBadge requires non-nil count":           func() { CountBadge(nil, body) },
		"CountBadge requires non-nil content":         func() { CountBadge(fixed(1), nil) },
		"Counter requires non-nil target":             func() { Counter(nil) },
		"Delta requires non-nil value":                func() { Delta(number) },
		"DotBadge requires non-nil content":           func() { DotBadge(DotBadgeOptions{}, nil) },
		"IconView requires non-nil name":              func() { IconView(text, IconViewOptions{}) },
		"Indicator requires non-nil color":            func() { Indicator(color) },
		"KeyValue requires non-nil key":               func() { KeyValue(text, "a") },
		`KeyValue "Key" requires non-nil value`:       func() { KeyValue("Key", text) },
		`KPI "Growth" requires non-nil delta`:         func() { KPI("Growth", 1, number) },
		`Level "Level" requires non-nil level`:        func() { Level(nil, 0, LevelOptions{}) },
		`Level "Level" requires non-nil progress`:     func() { Level(fixed(1), number, LevelOptions{}) },
		"Locale requires non-nil label":               func() { Locale(text) },
		`Metric "ms" requires non-nil value`:          func() { Metric(number, "ms") },
		`Persona "Ada" requires non-nil role`:         func() { Persona("Ada", text, nil) },
		"Presence requires non-nil label":             func() { Presence(fixed(PresenceAway), text) },
		`Presence "Away" requires non-nil status`:     func() { Presence(nil, "Away") },
		`Price "USD" requires non-nil old`:            func() { Price(1, number, "USD") },
		`Ribbon "New" requires non-nil content`:       func() { Ribbon("New", nil) },
		"Score requires non-nil value":                func() { Score(number, ScoreOptions{}) },
		"Stars requires non-nil rating":               func() { Stars(number, StarsOptions{}) },
		`Stat "Users" requires non-nil value`:         func() { Stat("Users", number) },
		`StatCard "Users" requires non-nil delta`:     func() { StatCard("Users", 1, number) },
		"StatusBadge requires non-nil text":           func() { StatusBadge(text, true) },
		"StatusBadge requires non-nil live":           func() { StatusBadge("Deploy", on) },
		"StepList requires non-nil items":             func() { StepList(steps, "a") },
		"StepList requires non-nil current":           func() { StepList([]StepListItem{{"a", "One"}}, text) },
		"Streak requires non-nil days":                func() { Streak(nil) },
		"Swatch requires non-nil color":               func() { Swatch(color) },
		"Version requires non-nil version":            func() { Version(text) },
		`Watermark "DRAFT" requires non-nil content`:  func() { Watermark("DRAFT", nil) },
		`Weather "°C" requires non-nil condition`:     func() { Weather(nil, 1, "°C") },
		`Weather "°C" requires non-nil temperature`:   func() { Weather(fixed(WeatherSunny), number, "°C") },
	} {
		refuses(t, "display: "+want, view)
	}
}

// Fixed values make no binding that a report could find.
func TestFixedValues(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() {
		Achievement("Won", "trophy", true)
		Level(fixed(1), 0.5, LevelOptions{})
		Score(float32(0.5), ScoreOptions{Max: 1})
		Counter(fixed(7))
		Stat("Users", 12)
		Swatch(orange)
		Indicator(orange)
		StatusBadge("Deploy", false)
		Badge(func() string { return "Live" }, BadgeOptions{})
	}), 400, 700)
	uitest.Rests(t, tt, "fixed values")
	shows(t, tt, "Won", "Level 1", "0.5", "7", "12", "#F07814", "Deploy", "Live")
}

func TestRowsKeepTheirPlaceInAList(t *testing.T) {
	items := ui.NewSignalFunc([]KeyValuePair{{"a", "A", "1"}, {"b", "B", "2"}}, nil)
	tt := uitest.Open(t, func() { DescriptionList(items) }, 300, 200)
	uitest.Rests(t, tt, "DescriptionList")
	line := ui.LightTheme().Border
	between := func() int { return painted(tt, ui.Rect{X: 2, Y: 5, W: 290, H: uitest.Find(t, tt, "1").Y + 30}, line) }
	if n := between(); n < 280 || n > 300 {
		t.Errorf("%d pixels between two rows, want one line", n)
	}
	change(tt, items, []KeyValuePair{{"b", "B", "2"}, {"a", "A", "1"}})
	uitest.Rests(t, tt, "turned round")
	if uitest.Find(t, tt, "2").Y >= uitest.Find(t, tt, "1").Y {
		t.Error("the rows did not change places")
	}
	if n := painted(tt, ui.Rect{X: 2, Y: 2, W: 290, H: 10}, line); n != 0 {
		t.Errorf("%d line pixels above the new first row", n)
	}
}

func TestMetricsFollowAnotherSpacing(t *testing.T) {
	var c *ui.Context
	view := func() {
		c = ui.Current()
		ui.Column().Style(s.Padding(20), s.Gap(20)).Children(func() {
			Avatar("Ada", testBitmap).Label("avatar")
			ui.Row().Children(func() { CountBadge(fixed(3), func() { ui.Box().Style(s.Size(40, 20)).Label("corner") }) })
			Tag("Design", TagOptions{Icon: "tag"}).Label("tag")
			Watermark("DRAFT", func() { ui.Box().Style(s.Size(100, 50)) }).Style(s.Width(150))
		})
	}
	at := func(spacing float32) (avatar, badge, tag ui.Rect, marks int) {
		tt := uitest.Open(t, view, 400, 400)
		th := *ui.LightTheme()
		th.Spacing = spacing
		c.SetTheme(&th)
		tt.Frame()
		uitest.Rests(t, tt, "spacing")
		for _, text := range tt.Texts() {
			if text == "DRAFT" {
				marks++
			}
		}
		corner, count := uitest.Find(t, tt, "corner"), uitest.Find(t, tt, "3")
		count.X, count.Y = count.X+count.W-corner.X-corner.W, count.Y-corner.Y
		return uitest.Find(t, tt, "avatar"), count, uitest.Find(t, tt, "tag"), marks
	}
	avatar, badge, tag, marks := at(4)
	wideAvatar, wideBadge, wideTag, wideMarks := at(6)
	if avatar.W != 40 || wideAvatar.W != 60 {
		t.Errorf("avatars %v and %v wide, want 40 and 60", avatar.W, wideAvatar.W)
	}
	// Inset less padding and border: 6-4-1, then 9-6-1.
	if badge.X != 1 || wideBadge.X != 2 {
		t.Errorf("counts end %v and %v past the corner, want 1 and 2", badge.X, wideBadge.X)
	}
	if wideTag.H-tag.H != 4 || wideTag.W-tag.W != 10 {
		t.Errorf("tags %v and %v, want 10 by 4 more", tag, wideTag)
	}
	// A mark each 72 by 48, then 108 by 72.
	if marks != 6 || wideMarks != 2 {
		t.Errorf("%d and %d marks, want 6 and 2", marks, wideMarks)
	}
}
