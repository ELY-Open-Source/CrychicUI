package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Plan is a pricing plan; Yearly is billed yearly.
type Plan struct {
	ID, Name, Text  string
	Monthly, Yearly float64
	Features        []string
	Highlight       bool
	Badge           string
}

// PlanWords word a plan card; Choose takes the name.
type PlanWords struct{ Currency, Per, Free, Choose, Start, Current string }

func (w *PlanWords) fill() {
	def(&w.Currency, "$")
	def(&w.Per, "/ month")
	def(&w.Free, "Free")
	def(&w.Choose, "Choose %s")
	def(&w.Start, "Get started")
	def(&w.Current, "Current plan")
}

func validPlan(component string, p Plan) {
	if blank(p.Name) || !(p.Monthly >= 0 && p.Monthly <= 1e9) || !(p.Yearly >= 0 && p.Yearly <= 1e9) {
		panic(fmt.Sprintf("marketing: %s plan %q needs a name and prices of 0 to 1e9", component, p.Name))
	}
	unique(component, p.Features)
}

var chooseBase = s.Of(across, s.Justify(s.Center), s.Padding(9, 12))

// planCard draws one plan; current disables its button.
func planCard(plan func() Plan, yearly, current func() bool, w PlanWords, choose func()) ui.Element {
	price, tint := pricer(), mixed(s.Palette.Background, s.Palette.Accent, 0.04)
	amount := func() float64 {
		if yearly() {
			return plan().Yearly
		}
		return plan().Monthly
	}
	root := card(s.Gap(12), s.Padding(20)).Style(s.Dynamic(func() s.Attr {
		if !plan().Highlight {
			return s.Of()
		}
		return s.Of(s.BorderWidth(2), s.BorderColor(s.Palette.Accent), s.Background(tint()))
	}))
	return root.Children(func() {
		ui.Show(func() bool { return plan().Badge != "" }, func() {
			ui.Row().Children(func() {
				chip := kit.Chip(func() string { return plan().Badge }, s.Palette.Accent)
				kit.Arrive(chip, kit.From{Scale: 0.8, Fade: 1}, 200*time.Millisecond)
			})
		})
		say(func() string { return plan().Name }, 1, bold, fullLine)
		ui.Show(func() bool { return plan().Text != "" }, func() { mute(func() string { return plan().Text }, 0.8, filled) })
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(4)).Style(filled).Children(func() {
			ui.Show(func() bool { return amount() == 0 }, func() { say(w.Free, 1.8, bold, kept) }, func() {
				kit.Numeric(func() string { return w.Currency + price(amount()) }).Style(rem(1.8), bold, line)
				mute(w.Per, 0.78, kept).BaseStyle(s.Padding(0, 0, 4, 0))
			})
		})
		chooseButton(plan, current, w, choose)
		ui.Column().BaseStyle(s.Gap(7), s.Padding(4, 0, 0, 0)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			lines(func() []string { return plan().Features }, func(text func() string) {
				arrive(ui.Box().BaseStyle(across, s.Gap(8)).Style(filled)).Children(func() {
					glyph("check", 14).Style(s.TextColor(s.Palette.Success))
					say(text, 0.8, flexible)
				})
			})
		})
	})
}

// chooseButton picks a plan, solid on a highlighted one.
func chooseButton(plan func() Plan, current func() bool, w PlanWords, choose func()) {
	lit := mixed(s.Palette.Accent, s.Palette.Text, 0.12)
	or := func(text func() string) func() string {
		return func() string {
			if current() {
				return w.Current
			}
			return text()
		}
	}
	b := kit.Press(ui.ButtonBase().BaseStyle(chooseBase).Style(filled, pill, s.Dynamic(func() s.Attr {
		if plan().Highlight {
			return s.Of(s.Background(s.Palette.Accent), s.Hover(s.Background(lit())), s.TextColor(s.Palette.AccentText))
		}
		return quietLook
	}))).Label(or(func() string { return fmt.Sprintf(w.Choose, plan().Name) })).Disabled(current)
	b.OnClick(choose).Children(func() { say(or(always(w.Start)), 0.84, bold, line) })
}
