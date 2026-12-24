package shop

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlashSaleOptions word the banner; Hours, Minutes, Seconds name the tiles.
type FlashSaleOptions struct {
	Subtitle, Ended         string
	Hours, Minutes, Seconds string
}

var (
	saleBase = s.Of(row, s.Gap(12), s.Padding(12))
	saleLook = s.Of(filled, s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText))
	saleTile = s.Background(s.Palette.AccentText.Alpha(0.18))
	saleSoft = s.TextColor(s.Palette.AccentText.Alpha(0.85))
	timeBase = s.Of(s.MinWidth(36), s.Padding(4, 6))
)

// FlashSale is a sale banner counting down in rolling tiles.
func FlashSale(title string, ends func() time.Time, o FlashSaleOptions) ui.Element {
	text := fmt.Sprintf("shop: FlashSale %q needs a title and an end time", title)
	if title == "" || ends == nil {
		panic(text)
	}
	def(&o.Ended, "Sale ended")
	def(&o.Hours, "hrs")
	def(&o.Minutes, "min")
	def(&o.Seconds, "sec")
	left := secondsLeft(valid(ends, func(at time.Time) {
		if at.IsZero() {
			panic(text)
		}
	}))
	root := ui.Row().BaseStyle(saleBase).Style(saleLook, round()).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: -8, Fade: 1}, 0).Children(func() {
		tile(10, pill, saleTile).Children(func() { glyph("zap", 18) })
		ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
			ui.Text(title).Style(bold, size(1.05), line)
			if o.Subtitle != "" {
				ui.Text(o.Subtitle).Style(size(0.8), saleSoft, filled)
			}
		})
		ui.Show(func() bool { return left.Get() == 0 }, func() {
			ui.Text(o.Ended).BaseStyle(s.Padding(4, 10)).Style(bold, kept, pill, saleTile)
		}, func() {
			ui.Row().BaseStyle(topRow, s.Gap(4)).Style(kept).Children(func() {
				saleTime(o.Hours, func() int64 { return left.Get() / 3600 })
				saleColon()
				saleTime(o.Minutes, func() int64 { return left.Get() / 60 % 60 })
				saleColon()
				saleTime(o.Seconds, func() int64 { return left.Get() % 60 })
			})
		})
	})
}

func saleColon() { ui.Text(":").BaseStyle(s.Padding(4, 0, 0, 0)).Style(bold) }

func saleTime(name string, v func() int64) {
	ui.Column().BaseStyle(s.Gap(2), s.Align(s.Center)).Children(func() {
		kit.Numeric(func() string { return fmt.Sprintf("%02d", v()) }).BaseStyle(timeBase).
			Style(bold, size(1.05), s.TextAlign(s.Center), s.Radius(kit.Space(1.5)), saleTile)
		ui.Text(name).Style(size(0.65), saleSoft, kept)
	})
}

// secondsLeft counts whole seconds down to ends, zero after.
func secondsLeft(ends func() time.Time) *ui.Signal[int64] {
	c, stop := ui.Current(), func() {}
	// Whole seconds from Unix times: Sub saturates past 292 years.
	read := func(end time.Time) (int64, time.Duration) {
		now := c.Now()
		if !end.After(now) {
			return 0, 0
		}
		secs := end.Unix() - now.Unix()
		frac := time.Duration((end.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
		if end.Nanosecond() > now.Nanosecond() {
			secs++
		}
		if frac == 0 {
			frac = time.Second
		}
		return secs, min(end.Sub(now), frac+time.Millisecond)
	}
	first, _ := read(ui.Untrack(ends))
	left := ui.NewSignal(first)
	ui.OnCleanup(func() { stop() })
	ui.Watch(ends, func(end, _ time.Time) {
		var tick func()
		tick = func() {
			stop()
			secs, wait := read(end)
			left.Set(secs)
			if wait > 0 {
				stop = c.After(wait, tick)
			}
		}
		tick()
	})
	return left
}
