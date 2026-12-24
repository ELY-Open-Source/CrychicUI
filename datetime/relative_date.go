package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Relative is a choice some days from today.
type Relative struct {
	Label string
	Days  int
}

// RelativeDateOptions tune a RelativeDate.
type RelativeDateOptions struct {
	// Choices default to today through next week.
	Choices []Relative
}

var relativeChip = s.Of(line, s.Justify(s.Center), s.Padding(4, 12))

// RelativeDate picks "in N days" chips and shows the date.
func RelativeDate(label string, date *ui.Signal[time.Time], o RelativeDateOptions) ui.Element {
	if label == "" || date == nil {
		panic("datetime: RelativeDate needs a label and a date")
	}
	if o.Choices == nil {
		o.Choices = []Relative{{"Today", 0}, {"Tomorrow", 1}, {"In 3 days", 3}, {"Next week", 7}}
	}
	for _, r := range o.Choices {
		if r.Label == "" {
			panic(fmt.Sprintf("datetime: RelativeDate choice of %d days needs a label", r.Days))
		}
	}
	c, now, where := ui.Current(), today(), regional()
	root := ui.Column().BaseStyle(s.Gap(8)).Style(start).Role(ui.RoleRadioGroup).Label(label)
	return root.Children(func() {
		ui.Row().BaseStyle(side, s.Gap(6)).Children(func() {
			for _, r := range o.Choices {
				kit.Press(ui.ButtonBase().Label(r.Label).BaseStyle(relativeChip)).
					Style(rigid, pill, s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.Checked(chosen)).
					Checked(func() bool { return sameDay(now().AddDate(0, 0, r.Days), date.Get()) }).
					OnClick(func() {
						pick(root, date, onDay(c.Now().AddDate(0, 0, r.Days), date.Peek()), "RelativeDate", "days", r.Days)
					}).Children(func() { ui.Text(r.Label) })
			}
		})
		fades(kit.Muted(func() string { return where().write(date.Get(), "yMMMEd") }))
	})
}
