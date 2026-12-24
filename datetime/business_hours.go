package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Hours hold one day's opening and closing times.
type Hours struct {
	Open     bool
	From, To time.Duration
}

// BusinessHoursOptions tune a BusinessHours.
type BusinessHoursOptions struct {
	// Closed shows on closed days; From and To name inputs.
	Closed, From, To string
}

var hoursRow = s.Of(line, s.MinHeight(40), s.Gap(12))

// BusinessHours sets open and close times for each weekday.
func BusinessHours(label string, week *ui.Signal[[7]Hours], o BusinessHoursOptions) ui.Element {
	if label == "" || week == nil {
		panic("datetime: BusinessHours needs a label and a week")
	}
	wrong := func(h Hours) bool { return h.From < 0 || h.From >= 24*time.Hour || h.To < 0 || h.To >= 24*time.Hour }
	bad := func() int { w := week.Get(); return slices.IndexFunc(w[:], wrong) }
	always(func() bool { return bad() < 0 }, func() string {
		return fmt.Sprintf("datetime: BusinessHours day %d needs times within a day", bad())
	})
	def(&o.Closed, "Closed")
	def(&o.From, "%s opens")
	def(&o.To, "%s closes")
	where, root := regional(), ui.Column().BaseStyle(s.Gap(4)).Style(wide).Label(label)
	edit := func(d int, field string, change func(h *Hours)) {
		next := week.Peek()
		change(&next[d])
		week.Set(next)
		root.SetChanged()
		kit.Log("BusinessHours", "edited", "day", d, "field", field)
	}
	base := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	input := func(d int, name, field string, of func(h *Hours) *time.Duration) {
		at, sync := mirror(func() time.Time { h := week.Get()[d]; return base.Add(*of(&h)) })
		kit.OnChange(ui.TimeInput(at).Label(name), sound.Tick).OnChange(func() {
			edit(d, field, func(h *Hours) { *of(h) = at.Peek().Sub(base) })
			sync()
		})
	}
	return root.Children(func() {
		ui.DynamicOn(where, func(r region) {
			names := i18n.Weekdays(r.locale, i18n.Wide, true)
			for i := range 7 {
				d := (r.first + i) % 7
				ui.Row().BaseStyle(hoursRow).Style(wide).Children(func() {
					open, sync := mirror(func() bool { return week.Get()[d].Open })
					ui.Box().BaseStyle(s.Width(144)).Style(rigid).Children(func() {
						choice.Toggle(names[d], open).OnChange(func() {
							edit(d, "open", func(h *Hours) { h.Open = open.Peek() })
							sync()
						})
					})
					ui.Show(open, func() {
						ui.Row().BaseStyle(line, s.Gap(8)).Style(kit.Enter).Children(func() {
							input(d, fmt.Sprintf(o.From, names[d]), "from", func(h *Hours) *time.Duration { return &h.From })
							kit.Muted("–")
							input(d, fmt.Sprintf(o.To, names[d]), "to", func(h *Hours) *time.Duration { return &h.To })
						})
					}, func() { kit.Muted(o.Closed).Style(kit.Enter) })
				})
			}
		})
	})
}
