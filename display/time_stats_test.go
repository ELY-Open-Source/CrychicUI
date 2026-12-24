package display

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLocale(t *testing.T) {
	const bad = "display: Locale needs a label"
	label := ui.NewSignal("EN")
	tt := uitest.Open(t, func() { Locale(label) }, 300, 200)
	uitest.Rests(t, tt, "Locale")
	change(tt, label, "中文")
	uitest.Settles(t, tt, "Locale")
	shows(t, tt, "中文")
	later(t, bad, label, "", "FR")
	refuses(t, bad, func() { Locale("") })
}

func TestPresence(t *testing.T) {
	const bad = "display: Presence needs a status and label"
	th, status, label := ui.LightTheme(), ui.NewSignal(PresenceOffline), ui.NewSignal("Offline")
	tt := uitest.Open(t, func() { Presence(status.Get, label) }, 300, 200)
	uitest.Rests(t, tt, "Presence")
	change(tt, status, PresenceOnline)
	uitest.Settles(t, tt, "Presence color")
	if painted(tt, all, th.Success) < 30 {
		t.Error("the dot did not turn Success")
	}
	change(tt, label, "Online")
	uitest.Settles(t, tt, "Presence label")
	if !tt.HasText("Online") || tt.HasText("Offline") {
		t.Errorf("texts %q", tt.Texts())
	}
	later(t, bad, status, 4, PresenceAway)
	later(t, bad, label, "", "Away")
	refuses(t, bad, func() { Presence(fixed(PresenceStatus(-1)), "Away") })
	refuses(t, bad, func() { Presence(fixed(PresenceAway), "") })
}

func TestOrSeparator(t *testing.T) {
	tt := uitest.Open(t, func() { OrSeparator("OR") }, 300, 200)
	border := ui.LightTheme().Border
	first := painted(tt, all, border)
	uitest.Settles(t, tt, "OrSeparator")
	r := uitest.Find(t, tt, "OR")
	if n := painted(tt, all, border); n < int(300-r.W-24)-2 || first > n/2 {
		t.Errorf("%d line pixels beside %v, %d in the first frame", n, r, first)
	}
}

func TestWatermark(t *testing.T) {
	tt := uitest.Open(t, func() {
		Watermark("DRAFT", func() { ui.Box().Style(s.Size(180, 90)) })
	}, 300, 200)
	tt.Frame()
	uitest.Settles(t, tt, "Watermark")
	count := func() int { return len(tt.Texts()) }
	// 300 by 90, a mark each 72 by 48.
	if !tt.HasText("DRAFT") || count() != 10 {
		t.Errorf("%d marks, want 10", count())
	}
	tt.Resize(150, 200)
	tt.Frame()
	uitest.Rests(t, tt, "Watermark resized")
	if count() != 6 {
		t.Errorf("%d marks in half the width, want 6", count())
	}
}

func TestAccentCard(t *testing.T) {
	tt := uitest.Open(t, func() { AccentCard(func() { ui.Text("Body") }) }, 300, 200)
	accent := ui.LightTheme().Accent
	first := painted(tt, all, accent)
	uitest.Settles(t, tt, "AccentCard")
	if n := painted(tt, all, accent); first > n/2 {
		t.Errorf("the bar has %d of its %d pixels in the first frame", first, n)
	}
	r := uitest.Find(t, tt, "Body")
	if r.X != 29 || !near(tt.Image(), 3, int(r.Y), accent) {
		t.Errorf("Body at %v, want 28 from the border and a bar beside it", r)
	}
}

func TestComparison(t *testing.T) {
	th, before, after := ui.LightTheme(), ui.NewSignal(10.0), ui.NewSignal(12.0)
	tt := uitest.Open(t, func() { Comparison(before, after) }, 300, 200)
	uitest.Rests(t, tt, "Comparison")
	for _, tc := range []struct {
		after float64
		text  string
		color s.Color
	}{{14, "14", th.Success}, {8, "8", th.Danger}} {
		change(tt, after, tc.after)
		uitest.Settles(t, tt, "Comparison")
		if painted(tt, uitest.Find(t, tt, tc.text), tc.color) == 0 {
			t.Errorf("%s is not %v", tc.text, tc.color)
		}
	}
	shows(t, tt, "10")
	change(tt, before, 5)
	uitest.Rests(t, tt, "Comparison before")
	shows(t, tt, "5", "8")
	if painted(tt, uitest.Find(t, tt, "8"), th.Success) == 0 {
		t.Error("8 after 5 is not green")
	}
	later(t, "display: number must be finite", after, math.NaN(), 1)
}

func TestScore(t *testing.T) {
	const bad = "display: Score value must fit Max"
	value, accent := ui.NewSignal(42.0), ui.LightTheme().Accent
	tt := uitest.Open(t, func() { Score(value, ScoreOptions{}).Label("Health") }, 300, 200)
	uitest.Rests(t, tt, "Score")
	if got := measures(t, tt, ui.RoleMeter, "Health", 100, 42); got.Value != "42" {
		t.Errorf("value %q, want 42", got.Value)
	}
	before := painted(tt, all, accent)
	change(tt, value, 84)
	uitest.Settles(t, tt, "Score ring")
	if after := painted(tt, all, accent); before == 0 || after < before*3/2 {
		t.Errorf("the ring has %d pixels at 42 and %d at 84", before, after)
	}
	shows(t, tt, "84")
	if got := measures(t, tt, ui.RoleMeter, "Health", 100, 84); got.Value != "84" {
		t.Errorf("value %q, want 84", got.Value)
	}
	later(t, bad, value, 101, 100)
	refuses(t, bad, func() { Score(101, ScoreOptions{}) })
	refuses(t, bad, func() { Score(math.NaN(), ScoreOptions{}) })
	refuses(t, bad, func() { Score(0, ScoreOptions{Max: -1}) })
}

func TestLevel(t *testing.T) {
	const bad = "display: Level needs a nonnegative level and progress"
	level, progress := ui.NewSignal(2), ui.NewSignal(0.25)
	tt := uitest.Open(t, func() { Level(level.Get, progress, LevelOptions{Label: "Stage"}) }, 300, 200)
	uitest.Rests(t, tt, "Level")
	measures(t, tt, ui.RoleProgress, "Stage 2", 1, 0.25)
	change(tt, progress, 0.75)
	uitest.Settles(t, tt, "Level fill")
	shows(t, tt, "Stage 2")
	change(tt, level, 3)
	measures(t, tt, ui.RoleProgress, "Stage 3", 1, 0.75)
	later(t, bad, progress, 1.5, 1)
	later(t, bad, level, -1, 0)
	refuses(t, bad, func() { Level(fixed(2), 2, LevelOptions{}) })
	refuses(t, bad, func() { Level(fixed(2), math.NaN(), LevelOptions{}) })
}

func TestStreak(t *testing.T) {
	const bad = "display: Streak days must be non-negative"
	days := ui.NewSignal(4)
	tt := uitest.Open(t, func() { Streak(days.Get) }, 300, 200)
	if !tt.Animating() {
		t.Error("flame did not flicker")
	}
	small := painted(tt, ui.Rect{W: 20, H: 40}, ui.LightTheme().Background)
	tt.Advance(440 * time.Millisecond)
	if big := painted(tt, ui.Rect{W: 20, H: 40}, ui.LightTheme().Background); big == small {
		t.Error("the flame keeps its size")
	}
	change(tt, days, 5)
	tt.Advance(500 * time.Millisecond)
	shows(t, tt, "5")
	if !tt.Animating() {
		t.Error("flame stopped")
	}
	later(t, bad, days, -1, 0)
	refuses(t, bad, func() { Streak(fixed(-1)) })
}

func TestAchievement(t *testing.T) {
	unlocked, th := ui.NewSignal(false), ui.LightTheme()
	tt := uitest.Open(t, func() { Achievement("First ship", "trophy", unlocked) }, 300, 200)
	uitest.Rests(t, tt, "Achievement")
	if painted(tt, all, th.Accent) != 0 {
		t.Error("a locked badge shows Accent")
	}
	change(tt, unlocked, true)
	uitest.Settles(t, tt, "Achievement shine")
	shows(t, tt, "First ship")
	if painted(tt, all, th.Accent) == 0 {
		t.Error("an unlocked badge is not Accent")
	}
	refuses(t, "display: Achievement needs a name", func() { Achievement("", "trophy", false) })
}

func TestAchievementShinesOnlyAsItUnlocks(t *testing.T) {
	unlocked := ui.NewSignal(true)
	tt := uitest.Open(t, func() { Achievement("First ship", "trophy", unlocked) }, 300, 200)
	if tt.Animating() {
		t.Error("a badge unlocked from the start shines")
	}
	rest := tt.Image()
	change(tt, unlocked, false)
	uitest.Rests(t, tt, "Achievement locked")
	change(tt, unlocked, true)
	tt.Advance(100 * time.Millisecond)
	uitest.Settles(t, tt, "Achievement second shine")
	if string(tt.Image().Pix) != string(rest.Pix) {
		t.Error("the shine left something behind")
	}
}

// Under Reduce Motion the colors fade alike, without the shine.
func TestAchievementShineLightensTheBadge(t *testing.T) {
	unlocked := ui.NewSignal(false)
	view := func() { Achievement("First ship", "trophy", unlocked) }
	tt := uitest.Open(t, view, 300, 200)
	plain := ui.NewTesterWith(view, 300, 200, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(plain.Close)
	unlocked.Set(true)
	lighter := func(d time.Duration) (n int) {
		tt.Advance(d)
		plain.Advance(d)
		with, without := tt.Image().Pix, plain.Image().Pix
		for i := range with {
			if with[i] > without[i] {
				n++
			}
		}
		return n
	}
	if n := lighter(100 * time.Millisecond); n < 100 {
		t.Errorf("the shine lightens %d channels, want a band", n)
	}
	if n := lighter(2 * time.Second); n != 0 {
		t.Errorf("%d channels stay lighter after the shine", n)
	}
}

func TestCounter(t *testing.T) {
	const bad = "display: Counter target must be non-negative"
	target := ui.NewSignal(100)
	tt := uitest.Open(t, func() { Counter(target.Get) }, 300, 200)
	tt.Advance(300 * time.Millisecond)
	if tt.HasExactText("0") || tt.HasExactText("100") {
		t.Fatalf("counter did not count: %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	shows(t, tt, "100")
	change(tt, target, 200)
	uitest.Settles(t, tt, "Counter target")
	shows(t, tt, "200")
	later(t, bad, target, -1, 0)
	refuses(t, bad, func() { Counter(fixed(-1)) })
}

func TestCounterGoesOnFromWhatItShows(t *testing.T) {
	target := ui.NewSignal(100)
	tt := uitest.Open(t, func() { Counter(target.Get) }, 300, 200)
	last := 0
	climbs := func(to int) {
		t.Helper()
		for range 80 {
			n, err := strconv.Atoi(tt.Texts()[0])
			if err != nil || n < last || n > to {
				t.Fatalf("%q after %d on the way to %d", tt.Texts(), last, to)
			}
			last = n
			tt.Frame()
		}
	}
	tt.Advance(100 * time.Millisecond)
	change(tt, target, 1000)
	climbs(1000)
	change(tt, target, 2000)
	climbs(2000)
	shows(t, tt, "2000")
}

func TestLiveClock(t *testing.T) {
	tt := uitest.Open(t, func() { LiveClock() }, 300, 200)
	expected := func(at time.Time) string {
		return i18n.FormatDate("en", at, i18n.DateOptions{Time: i18n.MediumStyle})
	}
	for range 3 {
		uitest.Find(t, tt, expected(tt.Now()))
		tt.Advance(time.Second)
	}
	uitest.Find(t, tt, expected(tt.Now()))
}

func TestCountdownTo(t *testing.T) {
	tt := uitest.Open(t, func() { CountdownTo(ui.Current().Now().Add(65 * time.Second)) }, 400, 200)
	shows(t, tt, "0d 00h 01m 05s")
	tt.Advance(2 * time.Second)
	shows(t, tt, "0d 00h 01m 03s")
}

func TestCountdownFormatsDays(t *testing.T) {
	tt := uitest.Open(t, func() { CountdownTo(ui.Current().Now().Add(49 * time.Hour)) }, 400, 200)
	shows(t, tt, "2d 01h 00m 00s")
	past := uitest.Open(t, func() { CountdownTo(ui.Current().Now().Add(-time.Hour)) }, 400, 200)
	shows(t, past, "0d 00h 00m 00s")
}

func TestWeather(t *testing.T) {
	const bad = "display: Weather needs a condition, finite temperature and unit"
	condition, temperature := ui.NewSignal(WeatherSunny), ui.NewSignal(22.5)
	tt := uitest.Open(t, func() { Weather(condition.Get, temperature, "°C") }, 300, 200)
	uitest.Rests(t, tt, "Weather")
	shows(t, tt, "22.5°C")
	accent := ui.LightTheme().Accent
	for _, sky := range []struct {
		condition WeatherCondition
		icon      string
	}{{WeatherCloudy, "cloud"}, {WeatherRainy, "cloud-rain"}, {WeatherSnowy, "snowflake"}, {WeatherSunny, "sun"}} {
		change(tt, condition, sky.condition)
		uitest.Settles(t, tt, "Weather icon")
		if shape(tt, ui.Rect{W: 24, H: 40}) != glyph(t, sky.icon, 20, accent) {
			t.Errorf("condition %d does not show %s", sky.condition, sky.icon)
		}
	}
	change(tt, temperature, 18)
	uitest.Settles(t, tt, "Weather temperature")
	shows(t, tt, "18°C")
	later(t, bad, condition, 9, WeatherSnowy)
	later(t, bad, temperature, math.Inf(1), 0)
	refuses(t, bad, func() { Weather(fixed(WeatherCondition(9)), 20, "°C") })
	refuses(t, bad, func() { Weather(fixed(WeatherSunny), 20, "") })
}

func TestIDCard(t *testing.T) {
	fields := ui.NewSignalFunc([]KeyValuePair{{"role", "Role", "Engineer"}, {"team", "Team", "Interface"}}, nil)
	name := ui.NewSignal("Ada Lovelace")
	tt := uitest.Open(t, func() { IDCard(name, nil, fields) }, 500, 300)
	uitest.Settles(t, tt, "IDCard")
	shows(t, tt, "AL", "Ada Lovelace", "Role", "Engineer", "Interface")
	change(tt, fields, []KeyValuePair{{"role", "Title", "Lead"}, {"team", "Team", "Interface"}})
	uitest.Settles(t, tt, "IDCard value")
	shows(t, tt, "Title", "Lead")
	change(tt, name, "Grace Hopper")
	shows(t, tt, "GH", "Grace Hopper")
	refuses(t, "display: IDCard needs fields", func() { IDCard("Ada", nil, []KeyValuePair(nil)) })
}

func TestMetricRejectsNaN(t *testing.T) {
	refuses(t, "display: number must be finite", func() { Metric(math.NaN(), "ms") })
}
