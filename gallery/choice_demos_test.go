package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestChoiceDemosLog(t *testing.T) {
	type act func(*testing.T, *ui.Tester)
	click := func(names ...string) act {
		return func(t *testing.T, tt *ui.Tester) {
			for _, name := range names {
				uitest.Click(t, tt, name)
				tt.Advance(500 * time.Millisecond)
			}
		}
	}
	key := func(mods ui.Modifiers, k ui.Key) act {
		return func(_ *testing.T, tt *ui.Tester) {
			tt.Key(0, ui.KeyTab)
			tt.Key(mods, k)
			tt.Advance(500 * time.Millisecond)
		}
	}
	right := key(0, ui.KeyRight)
	acts := map[string]struct {
		do   act
		want string
	}{
		"Check":            {click("Sync across devices", "Show hidden files"), "sync: false|hidden: true"},
		"CheckCard":        {click("Nightly backups"), "backups: true"},
		"CheckGroup":       {click("Calendar", "Select all", "Select all"), "selected: 2|selected: 3|selected: 0"},
		"Toggle":           {click("Wi-Fi"), "wi-fi: false"},
		"ToggleRow":        {click("Sound cues", "Dim at night"), "sound: false|dim: true"},
		"Option":           {click("Large", "Small"), "size: Large|size: Small"},
		"OptionCard":       {click("Team", "Pro"), "plan: Team|plan: Pro"},
		"OptionGroup":      {click("Center"), "align: Center"},
		"Segments":         {click("Month", "Day"), "view: 2|view: 0"},
		"IconSegments":     {click("Columns", "Grid"), "layout: Columns|layout: Grid"},
		"ToggleSet":        {click("Underline", "Bold"), "style: Bold, Underline|style: Underline"},
		"ChipChoice":       {click("XL"), "size: XL"},
		"FilterChips":      {click("Open", "Stale", "Open"), "filters: 1|filters: 2|filters: 1"},
		"Dropdown":         {click("Plan", "Team"), "plan: Team"},
		"MultiDropdown":    {click("Labels", "Docs", "UI"), "labels: 2|labels: 3"},
		"GroupedDropdown":  {click("City", "Seoul"), "city: Seoul"},
		"SearchDropdown":   {click("Language", "Swift"), "language: Swift"},
		"TreeDropdown":     {click("Section", "Expand Docs", "Expand API", "GraphQL"), "section: GraphQL"},
		"Cascade":          {click("Japan", "Osaka", "France"), "place: Japan|place: Japan / Osaka|place: France"},
		"Listbox":          {click("Plum"), "fruit: Plum"},
		"Transfer":         {click("Beta", "Gamma"), "chosen: 2|chosen: 1"},
		"ValueSlider":      {right, "volume: 41"},
		"RangeSlider":      {right, "price: 250–800"},
		"TickSlider":       {right, "size: L"},
		"VerticalSlider":   {key(0, ui.KeyUp), "level: 31"},
		"Knob":             {right, "gain: 45"},
		"StarRating":       {right, "stars: 4"},
		"EmojiRating":      {click("Great"), "mood: 5"},
		"NPS":              {click("9"), "score: 9"},
		"Likert":           {click("Agree"), "answer: 3"},
		"Thumbs":           {click("Helpful", "Not helpful"), "vote: 1|vote: -1"},
		"NumberStepper":    {click("Increase Guests", "Decrease Guests"), "guests: 3|guests: 2"},
		"Wheel":            {key(0, ui.KeyDown), "month: April"},
		"YesNo":            {click("Yes", "No"), "answer: 1|answer: 0"},
		"ImageChoice":      {click("Forest"), "cover: Forest"},
		"ColorChoice":      {click("Danger"), "color: Danger"},
		"SizeChoice":       {click("L", "XL"), "size: L"},
		"PlanChoice":       {click("Team"), "plan: Team"},
		"ChoiceMatrix":     {click("Fair"), "answers: [1 -1 -1]"},
		"Ranking":          {key(ui.Alt, ui.KeyDown), "order: Price, Speed, Support, Design"},
		"IconToggle":       {click("Favorite"), "favorite: true"},
		"VisibilityToggle": {click("Show password"), "visible: true"},
		"LockToggle":       {click("Unlock layer"), "unlocked: true"},
		"MuteToggle":       {click("Mute"), "muted: true"},
		"DayToggles":       {click("Sunday"), "days: [true true false true false true false]"},
		"SlotPicker":       {click("10:00", "11:00"), "slot: 10:00"},
		"OptionTiles":      {click("Food", "Sleep"), "goals: Sleep, Food|goals: Food"},
		"TriCheck":         {click("Select all files", "Select all files"), "state: 1|state: 0"},
		"LabeledSwitch":    {click("Autosave"), "autosave: false"},
		"PickN":            {click("Rust", "Zig", "Swift"), "picked: Go, Rust|picked: Go, Rust, Zig|refused: three at most"},
	}
	ran := 0
	for _, e := range Entries() {
		if e.Category != "choice" {
			continue
		}
		t.Run(e.Name, func(t *testing.T) {
			ran++
			var logs []string
			tt := uitest.Open(t, uitest.Padded(func() { e.Demo(func(l string) { logs = append(logs, l) }) }), 700, 600)
			tt.Advance(time.Second)
			acts[e.Name].do(t, tt)
			if got := strings.Join(logs, "|"); got != acts[e.Name].want {
				t.Errorf("logs %q, want %q", got, acts[e.Name].want)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}
