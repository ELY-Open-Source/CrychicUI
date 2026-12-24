package datetime

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func TestAnalogClockSweeps(t *testing.T) {
	tt := show(t, 200, 200, func() { AnalogClock(AnalogClockOptions{}) })
	a := shot(tt)
	tt.Advance(250 * time.Millisecond)
	if shot(tt) == a || !tt.FrameRequested() {
		t.Error("second hand did not sweep")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	b := shot(tt)
	tt.Advance((time.Second - time.Duration(tt.Now().Nanosecond())).Truncate(time.Millisecond) - 50*time.Millisecond)
	if shot(tt) != b {
		t.Error("hand moved within a second under reduced motion")
	}
	tt.Advance(time.Second)
	if shot(tt) == b {
		t.Error("hand did not tick under reduced motion")
	}
	panics(t, "datetime: AnalogClock size -1 must be finite and positive", func() { AnalogClock(AnalogClockOptions{Size: -1}) })
}

func TestDigitalClock(t *testing.T) {
	tt := show(t, 400, 100, func() { DigitalClock(DigitalClockOptions{Seconds: true}) })
	first := tt.Texts()
	var frames []uint64
	for range 4 {
		tt.Advance(500 * time.Millisecond)
		frames = append(frames, shot(tt))
	}
	if frames[0] == frames[2] && frames[1] == frames[3] && frames[0] == frames[1] {
		t.Error("colon did not blink")
	}
	tt.Advance(time.Minute)
	if slices.Equal(tt.Texts(), first) {
		t.Errorf("digits stayed %q", first)
	}
}

func TestDigitalClockFollowsTheHourCycle(t *testing.T) {
	tt := show(t, 400, 100, func() { DigitalClock(DigitalClockOptions{}) })
	for _, cycle := range []int{12, 24} {
		tt.SetLocale("en-US")
		tt.SetRegion(i18n.Region{Locale: "en-US", HourCycle: cycle})
		tt.Frame()
		texts := strings.Join(tt.Texts(), " ")
		if shows := strings.Contains(texts, "AM") || strings.Contains(texts, "PM"); shows != (cycle == 12) {
			t.Errorf("%d hours: the clock shows %q", cycle, texts)
		}
	}
}

func TestWorldClock(t *testing.T) {
	_, here := time.Unix(1_000_000, 0).Zone()
	zones := []Zone{{"home", "Home", time.Local}, {"east", "East", time.FixedZone("ahead", here+3*3600)},
		{"west", "West", time.FixedZone("behind", here-90*60)}}
	tt := show(t, 400, 300, func() { WorldClock(zones, WorldClockOptions{}) })
	onMinute(tt)
	settles(t, tt, "WorldClock")
	find(t, tt, "Same time")
	find(t, tt, "3 h ahead")
	find(t, tt, "1.5 h behind")
	texts := tt.Texts()
	tt.Advance(time.Minute)
	if slices.Equal(tt.Texts(), texts) {
		t.Errorf("a minute on the zones still show %q", texts)
	}
	panics(t, `datetime: WorldClock zone "X" needs a name and a location`, func() {
		WorldClock([]Zone{{"x", "X", nil}}, WorldClockOptions{})
	})
	panics(t, "datetime: WorldClock duplicate key a (keys must be unique)", func() {
		WorldClock([]Zone{{"a", "X", time.UTC}, {"a", "Y", time.UTC}}, WorldClockOptions{})
	})
}

func TestStopwatch(t *testing.T) {
	before := uitest.Baseline()
	tt, changes := open(t, 400, 400, func() ui.Element { return Stopwatch(StopwatchOptions{}) })
	find(t, tt, "00:00.00")
	begun := tt.Now()
	click(t, tt, "Start")
	tt.Advance(1500 * time.Millisecond)
	first := tt.Now().Sub(begun)
	click(t, tt, "Lap 1")
	tt.Advance(500 * time.Millisecond)
	whole := tt.Now().Sub(begun)
	click(t, tt, "Stop")
	settles(t, tt, "Stopwatch")
	find(t, tt, stopwatch(whole))
	find(t, tt, stopwatch(first))
	if whole < 2*time.Second || whole > 2100*time.Millisecond {
		t.Errorf("ran for %v", whole)
	}
	click(t, tt, "Reset")
	settles(t, tt, "Stopwatch reset")
	find(t, tt, "00:00.00")
	if tt.HasText(stopwatch(first)) {
		t.Error("laps stayed after reset")
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	changed(t, changes, 4)
	if !tt.Focused("Start") {
		t.Error("Reset turned off and dropped the focus")
	}
}

func TestStopwatchSplitsLaps(t *testing.T) {
	tt := show(t, 400, 400, func() { Stopwatch(StopwatchOptions{}) })
	begun := tt.Now()
	click(t, tt, "Start")
	tt.Advance(time.Second)
	one := tt.Now()
	click(t, tt, "Lap 1")
	tt.Advance(3 * time.Second)
	two := tt.Now()
	click(t, tt, "Lap 2")
	a, b := find(t, tt, stopwatch(one.Sub(begun))), find(t, tt, stopwatch(two.Sub(one)))
	if b.Y >= a.Y {
		t.Errorf("lap 2 at %v is not over lap 1 at %v", b, a)
	}
}

func TestCountdown(t *testing.T) {
	before := uitest.Baseline()
	tt, changes := open(t, 400, 400, func() ui.Element { return Countdown(3*time.Second, CountdownOptions{}) })
	find(t, tt, "0:03")
	click(t, tt, "Start")
	tt.Advance(1200 * time.Millisecond)
	find(t, tt, "0:02")
	tt.Advance(2 * time.Second)
	settles(t, tt, "Countdown done")
	find(t, tt, "0:00")
	click(t, tt, "Reset")
	settles(t, tt, "Countdown reset")
	find(t, tt, "0:03")
	uitest.Cues(t, before, sound.Tap, sound.Warning, sound.Tap)
	changed(t, changes, 3)
	if n := tt.Timers(); n != 0 {
		t.Errorf("%d timers at rest", n)
	}
	panics(t, "datetime: Countdown total 0s must be positive", func() { Countdown(0, CountdownOptions{}) })
}

func TestCountdownPausesAndKeepsTheFocus(t *testing.T) {
	tt, changes := open(t, 400, 400, func() ui.Element { return Countdown(time.Minute, CountdownOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(5500 * time.Millisecond)
	find(t, tt, "0:55")
	if !tt.Focused("Pause") {
		t.Fatal("Pause did not take the focus from Start")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(10 * time.Second)
	find(t, tt, "0:55")
	if !tt.Focused("Start") {
		t.Error("Start did not take the focus from Pause")
	}
	click(t, tt, "Start")
	tt.Advance(2 * time.Second)
	find(t, tt, "0:53")
	click(t, tt, "Reset")
	find(t, tt, "1:00")
	if !tt.Focused("Start") {
		t.Error("Reset turned off and dropped the focus")
	}
	changed(t, changes, 4)
}

func TestPomodoro(t *testing.T) {
	before := uitest.Baseline()
	tt, changes := open(t, 400, 400, func() ui.Element {
		return Pomodoro(PomodoroOptions{Work: 2 * time.Second, Break: time.Second})
	})
	find(t, tt, "Focus")
	click(t, tt, "Start")
	tt.Advance(2200 * time.Millisecond)
	find(t, tt, "Break")
	tt.Advance(1100 * time.Millisecond)
	find(t, tt, "Focus")
	uitest.Cues(t, before, sound.Tap, sound.Notify, sound.Notify)
	changed(t, changes, 3)
	panics(t, "datetime: Pomodoro phases -1s and 5m0s must be positive", func() { Pomodoro(PomodoroOptions{Work: -time.Second}) })
}
