package finance

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlertDirection selects the alert threshold direction.
type AlertDirection uint8

// Alert directions.
const (
	Above AlertDirection = iota
	Below
)

// PriceAlertOptions word the alert; each takes a price.
type PriceAlertOptions struct{ Above, Below, Now, Triggered, Watching string }

// alertPrices are the threshold and the price against it.
type alertPrices struct{ target, current float64 }

// PriceAlert rings its bell when a price crosses; cue Notify.
func PriceAlert[T, P ui.FloatValue](direction AlertDirection, target T, current P, currency string, active *ui.Signal[bool], o PriceAlertOptions) ui.Element {
	readTarget, readCurrent := num(target), num(current)
	now := checked(func() alertPrices {
		v := alertPrices{readTarget(), readCurrent()}
		if direction > Below || v.target <= 0 || v.current < 0 || !finite(v.target) || !finite(v.current) || currency == "" || active == nil {
			panic(fmt.Sprintf("finance: PriceAlert needs a direction, a positive target and bound state, got %v", v.target))
		}
		return v
	})
	def(&o.Above, "Price above %s")
	def(&o.Below, "Price below %s")
	def(&o.Now, "Now %s")
	def(&o.Triggered, "Price alert triggered")
	def(&o.Watching, "Watching")
	triggered := ui.NewMemo(func() bool {
		v := now.Get()
		return direction == Above && v.current >= v.target || direction == Below && v.current <= v.target
	})
	near := func() float64 {
		v := now.Get()
		if direction == Above {
			return v.current / v.target
		}
		if v.current > 0 {
			return v.target / v.current
		}
		return 1
	}
	c, text := ui.Current(), moneyText(currency)
	root := card(4, s.Gap(12), s.Padding(12))
	root.Style(eased, s.When(triggered, s.Background(s.Palette.Warning.Alpha(0.1))))
	live := true
	ui.OnCleanup(func() { live = false })
	ui.Watch(func() bool { return triggered.Get() && !active.Get() }, func(fire, _ bool) {
		if !fire {
			return
		}
		// Posted, so that a first crossing finds the caller's OnChange.
		c.Post(func() {
			if !live || active.Peek() || !triggered.Peek() {
				return
			}
			active.Set(true)
			root.SetChanged()
			sound.Play(sound.Notify)
			kit.Log("PriceAlert", "triggered")
		})
	})
	ink := pick(triggered.Get, s.Palette.Warning, s.Palette.Accent)
	return root.Children(func() {
		row(12, func() {
			alertBell(triggered, ink)
			stack(2, func() {
				rule := o.Above
				if direction == Below {
					rule = o.Below
				}
				ui.Text(func() string { return fmt.Sprintf(rule, text(now.Get().target)) }).Style(bold, rem(0.9), filled)
				line(func() string { return fmt.Sprintf(o.Now, text(now.Get().current)) }, 0.75).Style(muted, filled)
			})
			ui.Show(triggered, func() {
				kit.Arrive(kit.Chip(o.Triggered, s.Palette.Warning), popping, 0)
			}, func() {
				kit.Chip(o.Watching, s.Palette.TextMuted)
			})
		})
		level(func() string { return fmt.Sprintf(o.Now, text(now.Get().current)) }, near, ink, 1.5)
	})
}

// alertBell is a round bell that swings once triggered.
func alertBell(triggered *ui.Memo[bool], ink func() s.Color) {
	ui.Box().BaseStyle(centered, s.Size(40)).Style(kept, pill, eased, s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.14) })).Children(func() {
		ui.Show(triggered, func() {
			swing := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 120 * time.Millisecond, Value: 18},
				{At: 240 * time.Millisecond, Value: -14}, {At: 360 * time.Millisecond, Value: 8}, {At: 480 * time.Millisecond, Value: 0}})
			glyph("bell-ring", 18).Style(ui.LivePose(ui.AnimatedPose{Rotate: swing}))
		}, func() { glyph("bell", 18) })
	})
}
