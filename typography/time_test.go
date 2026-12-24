package typography

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// from is a time as far from the window's clock.
func from(d time.Duration) func() time.Time {
	at := ui.Current().Now().Add(d)
	return func() time.Time { return at }
}

func TestRelativeTime(t *testing.T) {
	tt := uitest.Open(t, func() { RelativeTime(from(-3*time.Minute), RelativeTimeOptions{}) }, 300, 200)
	uitest.Find(t, tt, "3 min ago")
	tt.Advance(4 * time.Minute)
	uitest.Find(t, tt, "7 min ago")
	custom := uitest.Open(t, func() {
		RelativeTime(from(-3*time.Minute), RelativeTimeOptions{Minute: "分钟", AgoSuffix: " 前"})
	}, 300, 200)
	uitest.Find(t, custom, "3 分钟 前")
}

func TestRelativeTimeBoundaries(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name      string
		at        time.Duration
		was       string
		wait      time.Duration
		now, then string // then is a day and a minute later
	}{
		{"future unit", 65*time.Minute + time.Second, "in 1 hr", 10 * time.Minute, "in 55 min", "23 hr ago"},
		{"past unit", -61 * time.Minute, "1 hr ago", 59 * time.Minute, "2 hr ago", "1 d ago"},
		{"now", 0, "now", time.Minute, "1 min ago", "1 d ago"},
		{"soon", 30 * time.Second, "now", time.Minute, "now", "1 d ago"},
		{"days", 49*time.Hour + time.Second, "in 2 d", 2 * time.Hour, "in 1 d", "in 22 hr"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt := uitest.Open(t, func() { RelativeTime(from(tc.at), RelativeTimeOptions{}) }, 300, 200)
			uitest.Find(t, tt, tc.was)
			tt.Advance(tc.wait)
			uitest.Find(t, tt, tc.now)
			tt.Advance(24*time.Hour + time.Minute)
			uitest.Find(t, tt, tc.then)
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestRelativeTimeFollowsItsTime(t *testing.T) {
	shown := ui.NewSignal(true)
	var when *ui.Signal[time.Time]
	tt := uitest.Open(t, func() {
		when = ui.NewSignal(from(-3 * time.Minute)())
		ui.Show(shown, func() { RelativeTime(when.Get, RelativeTimeOptions{}) })
	}, 300, 200)
	when.Set(when.Peek().Add(-2 * time.Hour))
	tt.Frame()
	uitest.Settles(t, tt, "RelativeTime")
	uitest.Find(t, tt, "2 hr ago")
	if n := tt.Timers(); n != 1 {
		t.Errorf("%d timers, want 1", n)
	}
	tt.Advance(time.Hour)
	uitest.Find(t, tt, "3 hr ago")
	shown.Set(false)
	tt.Frame()
	if n := tt.Timers(); n != 0 {
		t.Errorf("%d timers left behind", n)
	}
}

func TestTimestamp(t *testing.T) {
	when := ui.NewSignal(time.Date(2026, time.January, 5, 13, 7, 0, 0, time.UTC))
	tt := uitest.Open(t, func() { Timestamp(when.Get) }, 500, 200)
	display := func() string {
		return i18n.FormatDate("en", when.Peek(), i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.ShortStyle})
	}
	uitest.Find(t, tt, display())
	when.Set(when.Peek().Add(24 * time.Hour))
	tt.Frame()
	uitest.Settles(t, tt, "Timestamp")
	tt.MoveTo(uitest.Find(t, tt, display()).Center())
	tt.Advance(time.Second)
	full := i18n.FormatDate("en", when.Peek(), i18n.DateOptions{Date: i18n.FullStyle, Time: i18n.LongStyle})
	if !tt.HasText(full) {
		t.Errorf("tooltip %q, want %q", tt.Texts(), full)
	}
}
