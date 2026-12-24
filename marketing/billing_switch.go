package marketing

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BillingSwitchOptions word the switch; Save takes the percent saved.
type BillingSwitchOptions struct{ Monthly, Yearly, Save, Currency, Per, Billed string }

// bill is a price by month and by year.
type bill struct{ monthly, yearly float64 }

// save is the whole percent a year saves.
func (b bill) save() int {
	// Whole cents, so 10 and 96 save exactly 20.
	year := 12 * int64(math.Round(b.monthly*100))
	return int(max(0, (year-int64(math.Round(b.yearly*100)))*100/year))
}

var (
	billingBase = s.Of(across, s.Justify(s.Center), s.Width(96), s.Padding(6, 8))
	billingLook = s.Of(pill, muted, s.Hover(s.TextColor(s.Palette.Text)), s.Checked(s.TextColor(s.Palette.Text)))
)

// BillingSwitch flips monthly and yearly billing; cue Toggle.
func BillingSwitch[M, Y ui.FloatValue](monthly M, perYear Y, yearly *ui.Signal[bool], o BillingSwitchOptions) ui.Element {
	month, year := num(monthly), num(perYear)
	costs := ui.NewMemo(func() bill {
		b := bill{month(), year()}
		if yearly == nil || !(b.monthly >= 0.01 && b.monthly <= 1e9) || !(b.yearly >= 0.01 && b.yearly <= 1e10) {
			panic(fmt.Sprintf("marketing: BillingSwitch needs a yearly state and prices of at least 0.01, got %v and %v", b.monthly, b.yearly))
		}
		return b
	})
	def(&o.Monthly, "Monthly")
	def(&o.Yearly, "Yearly")
	def(&o.Save, "Save %d%%")
	def(&o.Currency, "$")
	def(&o.Per, "/ month")
	def(&o.Billed, "%s billed yearly")
	price := pricer()
	root := ui.Column().BaseStyle(s.Gap(12), s.Align(s.Center)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8)).Children(func() {
			billingPill(root, yearly, [2]string{o.Monthly, o.Yearly})
			ui.Show(func() bool { return costs.Get().save() >= 1 }, func() {
				lit := ui.AnimateTo(func() float32 { return 0.45 + 0.55*unit(yearly.Get()) }, ui.Smooth)
				ui.Box().Style(kept, ui.LiveOpacity(lit)).Children(func() {
					kit.Chip(func() string { return fmt.Sprintf(o.Save, costs.Get().save()) }, s.Palette.Success)
				})
			})
		})
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(4)).Children(func() {
			kit.Numeric(func() string {
				amount := costs.Get().monthly
				if yearly.Get() {
					amount = costs.Get().yearly / 12
				}
				return o.Currency + price(math.Round(amount*100)/100)
			}).Style(rem(2.2), bold, kept)
			mute(o.Per, 0.82, kept).BaseStyle(s.Padding(0, 0, 5, 0))
		})
		mute(func() string {
			if !yearly.Get() {
				return ""
			}
			return fmt.Sprintf(o.Billed, o.Currency+price(costs.Get().yearly))
		}, 0.76, midText).ContentTransition(ui.ContentTransition{})
	})
}

// billingPill is two choices with a thumb sliding between.
func billingPill(root ui.Element, yearly *ui.Signal[bool], names [2]string) {
	var sides [2]ui.Element
	pillow := ui.Box().BaseStyle(across, s.Padding(4)).Style(kept, pill, s.Background(s.Palette.SurfaceHover))
	x := ui.AnimateTo(func() float32 { return unit(yearly.Get()) }, ui.Snappy)
	pillow.Draw(func(p *ui.Painter, _ ui.Rect) {
		at, to := sides[0].LayoutBounds(), sides[1].LayoutBounds()
		at.X += (to.X - at.X) * x.Peek()
		p.Fill(at, s.Palette.Background, 999)
	})
	repaint(pillow, x.Get)
	pillow.Children(func() {
		for i, name := range names {
			year := i == 1
			sides[i] = kit.Press(ui.ButtonBase().BaseStyle(billingBase).Style(kept, billingLook).Label(name).
				Checked(func() bool { return yearly.Get() == year }))
			sides[i].OnClick(func() {
				if yearly.Peek() == year {
					return
				}
				yearly.Set(year)
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("BillingSwitch", "switched", "yearly", year)
			}).Children(func() { say(name, 0.8, bold, line) })
		}
	})
}
