package typography

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rolls changes a shown value and refuses each bad one.
func rolls[T comparable](t *testing.T, build func(*ui.Signal[T]), first, second T, was, now, panics string, bad ...T) *ui.Tester {
	t.Helper()
	value := ui.NewSignal(first)
	tt := uitest.Open(t, func() { build(value) }, 300, 200)
	uitest.Find(t, tt, was)
	for _, v := range bad {
		refuses(t, panics, func() { build(ui.NewSignal(v)) })
		uitest.Panics(t, panics, func() { value.Set(v) })
	}
	value.Set(first)
	tt.Frame()
	uitest.Rests(t, tt, "first value again")
	value.Set(second)
	tt.Frame()
	uitest.Settles(t, tt, now)
	uitest.Find(t, tt, now)
	return tt
}

func TestNumber(t *testing.T) {
	tt := rolls(t, func(v *ui.Signal[float64]) { Number(v) }, 1234.5, 12345.5, "1,234.5", "12,345.5",
		"typography: Number value must be finite", math.NaN(), math.Inf(1), math.Inf(-1))
	tt.SetLocale("de")
	tt.Frame()
	uitest.Find(t, tt, "12.345,5")
}

func TestMoney(t *testing.T) {
	rolls(t, func(v *ui.Signal[float64]) { Money(v, "USD") }, 1234.5, 5, "USD 1,234.50", "USD 5.00", badMoney, math.NaN())
	refuses(t, badMoney, func() { Money(1, "") })
	refuses(t, badMoney, func() { Money(math.NaN(), "USD") })
}

func TestMoneyFollowsItsCurrency(t *testing.T) {
	currency := ui.NewSignal("USD")
	tt := uitest.Open(t, func() { Money(5, currency) }, 300, 200)
	// A currency that empties later is runtime data.
	for _, tc := range []struct{ currency, text string }{{"EUR", "EUR 5.00"}, {"", " 5.00"}, {"CHF", "CHF 5.00"}} {
		currency.Set(tc.currency)
		tt.Frame()
		uitest.Settles(t, tt, tc.text)
		if !tt.HasExactText(tc.text) {
			t.Errorf("texts %q, want %q", tt.Texts(), tc.text)
		}
	}
	refuses(t, badMoney, func() { Money(5, ui.NewSignal("")) })
}

func TestPercent(t *testing.T) {
	th, value := ui.LightTheme(), ui.NewSignal(0.25)
	tt := uitest.Open(t, func() { Percent(value).Style(s.FontSize(60)) }, 300, 200)
	for _, tc := range []struct {
		value float64
		text  string
		ink   s.Color
	}{{0.25, "25%", th.Success}, {-0.5, "-50%", th.Danger}, {0, "0%", th.Text}} {
		value.Set(tc.value)
		tt.Frame()
		uitest.Rests(t, tt, tc.text)
		if r := uitest.Find(t, tt, tc.text); inked(tt, r, tc.ink) < 20 {
			t.Errorf("%s does not show in %v", tc.text, tc.ink)
		}
	}
	rolls(t, func(v *ui.Signal[float64]) { Percent(v) }, 0.25, -0.5, "25%", "-50%",
		"typography: Percent value must be finite", math.NaN())
}

func TestBytes(t *testing.T) {
	rolls(t, func(n *ui.Signal[int64]) { Bytes(n.Get) }, 1500, 2000000, "1.5 KB", "2 MB",
		"typography: Bytes count must be non-negative", -1)
	rolls(t, func(n *ui.Signal[int64]) { Bytes(n.Get) }, 999, 5e15, "999 B", "5,000 TB", "")
}

func TestDuration(t *testing.T) {
	rolls(t, func(d *ui.Signal[time.Duration]) { Duration(d.Get) }, time.Hour+4*time.Minute, 90*time.Second, "1h 4m", "1m 30s",
		"typography: Duration must be non-negative", -1)
	rolls(t, func(d *ui.Signal[time.Duration]) { Duration(d.Get) }, 0, 59*time.Second, "0s", "59s", "")
}
