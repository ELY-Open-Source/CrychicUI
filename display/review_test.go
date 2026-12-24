package display

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestWatermarkDoesNotBlockContent(t *testing.T) {
	clicks := 0
	tt := uitest.Open(t, func() {
		Watermark("DRAFT", func() { ui.Button("Inside").Style(s.Size(160, 80)).OnClick(func() { clicks++ }) })
	}, 300, 200)
	uitest.Rests(t, tt, "Watermark")
	shows(t, tt, "DRAFT")
	tt.ClickAt(ui.Point{X: 25, Y: 10})
	if clicks != 1 {
		t.Error("watermark blocked the content click")
	}
}

func TestLevelLeavesRoomDuringFill(t *testing.T) {
	progress, accent := ui.NewSignal(0.75), ui.LightTheme().Accent
	tt := uitest.Open(t, func() { Level(fixed(2), progress, LevelOptions{}) }, 300, 200)
	uitest.Rests(t, tt, "Level")
	bar := uitest.Find(t, tt, "Level 2")
	y := int(bar.Y+bar.H) + 8
	if !near(tt.Image(), 215, y, accent) || near(tt.Image(), 235, y, accent) {
		t.Error("the fill does not end at three quarters")
	}
	change(tt, progress, 1)
	tt.Advance(50 * time.Millisecond)
	if near(tt.Image(), 295, y, accent) {
		t.Error("remaining space disappeared before the fill arrived")
	}
	tt.Advance(2 * time.Second)
	if !near(tt.Image(), 295, y, accent) {
		t.Error("fill never completed")
	}
}

func TestCounterKeepsLargeTargets(t *testing.T) {
	tt := uitest.Open(t, func() { Counter(fixed(16777217)) }, 400, 200)
	uitest.Settles(t, tt, "Counter")
	shows(t, tt, "16777217")
}

func TestCounterKeepsHugeTargets(t *testing.T) {
	tt := uitest.Open(t, func() { Counter(fixed(9007199254740993)) }, 500, 200)
	uitest.Settles(t, tt, "Counter")
	shows(t, tt, "9007199254740993")
}

func TestLiveClockSecondBoundary(t *testing.T) {
	tt := uitest.Open(t, func() { LiveClock() }, 300, 200)
	at := tt.Now()
	shown := i18n.FormatDate("en", at, i18n.DateOptions{Time: i18n.MediumStyle})
	wait := time.Second - time.Duration(at.Nanosecond())
	tt.Advance(wait)
	next := i18n.FormatDate("en", tt.Now(), i18n.DateOptions{Time: i18n.MediumStyle})
	if next == shown || !tt.HasText(next) {
		t.Errorf("clock stayed %q, want %q in %q", shown, next, tt.Texts())
	}
}

// tester shows view on a clock that starts at start.
func startingAt(t *testing.T, start time.Time, view func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(view, 400, 200, ui.TesterOptions{Now: start})
	t.Cleanup(tt.Close)
	return tt
}

func TestCountdownTargetFraction(t *testing.T) {
	start := time.Unix(1_000_000, 0)
	target := start.Add(60*time.Second + 250*time.Millisecond)
	tt := startingAt(t, start, func() { CountdownTo(target) })
	shows(t, tt, "0d 00h 01m 00s")
	wait := target.Sub(tt.Now())%time.Second + time.Millisecond
	tt.Advance(wait)
	if !tt.HasText("0d 00h 00m 59s") {
		t.Errorf("wait %v, remaining %v, texts %q", wait, target.Sub(tt.Now()), tt.Texts())
	}
}

func TestCountdownWholeSecondBoundary(t *testing.T) {
	start := time.Unix(1_000_000, 0)
	tt := startingAt(t, start, func() { CountdownTo(start.Add(65 * time.Second)) })
	tt.Advance(time.Second)
	if !tt.HasText("0d 00h 01m 04s") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestClocksStop(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		c := ui.Current()
		ui.Show(shown, func() {
			LiveClock()
			CountdownTo(c.Now().Add(time.Hour))
		})
	}, 400, 200)
	if tt.Timers() != 2 {
		t.Errorf("%d timers for two clocks", tt.Timers())
	}
	change(tt, shown, false)
	if tt.Timers() != 0 {
		t.Errorf("%d timers outlive their clocks", tt.Timers())
	}
}

func TestCountdownEnds(t *testing.T) {
	var target time.Time
	tt := uitest.Open(t, func() {
		target = ui.Current().Now().Add(1500 * time.Millisecond)
		CountdownTo(target)
	}, 400, 200)
	tt.Advance(3 * time.Second)
	shows(t, tt, "0d 00h 00m 00s")
	if tt.Timers() != 0 {
		t.Errorf("%d timers after the end", tt.Timers())
	}
}
