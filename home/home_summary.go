package home

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HomeStatus is the home at a glance.
type HomeStatus struct {
	Name           string
	Inside, Energy float64
	Lights, On     int
	Locked         bool
	Alerts         int
}

// HomeSummaryOptions word the overview.
type HomeSummaryOptions struct {
	Inside, Lights, Devices, Energy, Degrees, Usage, Locked, Unlocked, Alerts string
}

var statBase = s.Of(s.Gap(4), s.Padding(10))

// HomeSummary is an overview of the home's state.
func HomeSummary(status func() HomeStatus, o HomeSummaryOptions) ui.Element {
	if status == nil {
		panic("home: HomeSummary requires non-nil status")
	}
	def(&o.Inside, "Inside")
	def(&o.Lights, "Lights on")
	def(&o.Devices, "Devices on")
	def(&o.Energy, "Energy today")
	def(&o.Degrees, "%s°")
	def(&o.Usage, "%s kWh")
	def(&o.Locked, "All doors locked")
	def(&o.Unlocked, "A door is unlocked")
	def(&o.Alerts, "%d alerts")
	now := ui.NewMemo(func() HomeStatus {
		v := status()
		if strings.TrimSpace(v.Name) == "" || !(v.Inside >= -60 && v.Inside <= 60) || !(v.Energy >= 0 && v.Energy <= 1e6) ||
			v.Lights < 0 || v.On < 0 || v.Alerts < 0 {
			panic(fmt.Sprintf("home: HomeSummary %q needs -60 to 60 degrees, 0 to 1e6 kWh and counts of 0 or more", v.Name))
		}
		return v
	})
	return card(cardBase).Role(ui.RoleGroup).Children(func() {
		ui.Row().BaseStyle(lineBase).Style(filled).Children(func() {
			tile(always("house"), always(s.Palette.Accent), 11, always(true))
			heading(func() string { return now.Get().Name }, 1, 2, func() { homeAlert(now, o) })
		})
		ui.Box().BaseStyle(pairBase).Style(filled).Children(func() {
			stagger := kit.Stagger()
			stat := func(name, mark string, value func() string) {
				cell := ui.Column().BaseStyle(statBase).Style(s.MinWidth(0), s.Radius(kit.Radius(1)), soft)
				stagger(cell).Children(func() {
					ui.Row().BaseStyle(row, s.Gap(6)).Style(filled, muted).Children(func() {
						glyph(mark, 14)
						line(name, 0.68).Style(s.Grow(1))
					})
					kit.Numeric(value).Style(s.FontSize(kit.Rem(1.1)), bold, filled, s.MinWidth(0), s.SingleLine(true))
				})
			}
			stat(o.Inside, "thermometer", func() string {
				return fmt.Sprintf(o.Degrees, strconv.FormatFloat(math.Round(now.Get().Inside*10)/10, 'f', 1, 64))
			})
			stat(o.Lights, "lightbulb", number(func() int { return now.Get().Lights }))
			stat(o.Devices, "plug", number(func() int { return now.Get().On }))
			stat(o.Energy, "zap", func() string { return fmt.Sprintf(o.Usage, strconv.FormatFloat(now.Get().Energy, 'f', 1, 64)) })
		})
	})
}

// homeAlert is the line under the name: alerts, then locks.
func homeAlert(now *ui.Memo[HomeStatus], o HomeSummaryOptions) {
	type look struct {
		text, mark string
		ink        s.Color
	}
	at := ui.NewMemo(func() look {
		switch v := now.Get(); {
		case v.Alerts > 0:
			return look{fmt.Sprintf(o.Alerts, v.Alerts), "shield-alert", s.Palette.Danger}
		case !v.Locked:
			return look{o.Unlocked, "lock-open", s.Palette.Warning}
		}
		return look{o.Locked, "shield-check", s.Palette.Success}
	})
	ui.Row().BaseStyle(row, s.Gap(6)).Style(filled, s.TextColor(func() s.Color { return at.Get().ink })).Children(func() {
		swap(func() string { return at.Get().mark }, 14)
		line(func() string { return at.Get().text }, 0.76).Style(bold, s.Grow(1))
	})
}
