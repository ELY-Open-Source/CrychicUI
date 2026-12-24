package datetime

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Unit is a step of calendar time.
type Unit int

// Units of calendar time.
const (
	UnitDay Unit = iota
	UnitWeek
	UnitMonth
	UnitYear
)

// Rule repeats every Every units, on Days for weeks.
type Rule struct {
	Every int
	Unit  Unit
	// Days are weekdays, Sunday first.
	Days [7]bool
}

// RecurrenceOptions tune a Recurrence.
type RecurrenceOptions struct {
	// Units name the units in the select.
	Units [4]string
	// One summarizes a single unit; Many formats a count.
	One, Many [4]string
	// On joins a summary and its weekdays.
	On string
	// Interval, Unit and Days name the three controls.
	Interval, Unit, Days string
}

// Recurrence edits a repeat rule and summarizes it.
func Recurrence(label string, rule *ui.Signal[Rule], o RecurrenceOptions) ui.Element {
	const bad = "datetime: Recurrence needs a label and a rule of 1 to 99 known units"
	if label == "" || rule == nil {
		panic(bad)
	}
	always(func() bool {
		r := rule.Get()
		return r.Every >= 1 && r.Every <= 99 && r.Unit >= UnitDay && r.Unit <= UnitYear
	}, says(bad))
	if o.Units == ([4]string{}) {
		o.Units = [4]string{"Days", "Weeks", "Months", "Years"}
	}
	if o.One == ([4]string{}) {
		o.One = [4]string{"Every day", "Every week", "Every month", "Every year"}
	}
	if o.Many == ([4]string{}) {
		o.Many = [4]string{"Every %d days", "Every %d weeks", "Every %d months", "Every %d years"}
	}
	def(&o.On, "%s on %s")
	def(&o.Interval, "Interval")
	def(&o.Unit, "Unit")
	def(&o.Days, "Days")
	where := regional()
	every, syncEvery := mirror(func() float64 { return float64(rule.Get().Every) })
	unit, syncUnit := mirror(func() string { return o.Units[rule.Get().Unit] })
	on, syncDays := mirror(func() [7]bool { return rule.Get().Days })
	root := ui.Column().BaseStyle(s.Gap(12)).Style(start).Label(label)
	edit := func() {
		next := Rule{int(every.Peek()), Unit(slices.Index(o.Units[:], unit.Peek())), on.Peek()}
		rule.Set(next)
		root.SetChanged()
		syncEvery()
		syncUnit()
		syncDays()
		kit.Log("Recurrence", "changed", "every", next.Every, "unit", int(next.Unit))
	}
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		ui.Row().BaseStyle(line, s.Gap(8)).Children(func() {
			choice.NumberStepper(o.Interval, every, 1, 99, 1, choice.NumberStepperOptions{}).OnChange(edit)
			choice.Dropdown(o.Unit, o.Units[:], unit).OnChange(edit)
		})
		ui.Show(func() bool { return rule.Get().Unit == UnitWeek }, func() {
			ui.Box().Style(kit.Enter).Children(func() {
				ui.DynamicOn(where, func(r region) {
					choice.DayToggles(o.Days, on, choice.DayTogglesOptions{
						Letters: i18n.Weekdays(r.locale, i18n.Narrow, true), Names: i18n.Weekdays(r.locale, i18n.Wide, true),
					}).OnChange(edit)
				})
			})
		})
		fades(kit.Muted(func() string { return summary(where(), rule.Get(), o) }))
	})
}

// summary writes a rule in words.
func summary(where region, r Rule, o RecurrenceOptions) string {
	text := o.One[r.Unit]
	if r.Every > 1 {
		text = fmt.Sprintf(o.Many[r.Unit], r.Every)
	}
	if r.Unit != UnitWeek {
		return text
	}
	names := i18n.Weekdays(where.locale, i18n.Abbreviated, true)
	var on []string
	for i := range 7 {
		if d := (where.first + i) % 7; r.Days[d] {
			on = append(on, names[d])
		}
	}
	if len(on) == 0 {
		return text
	}
	return fmt.Sprintf(o.On, text, strings.Join(on, ", "))
}
