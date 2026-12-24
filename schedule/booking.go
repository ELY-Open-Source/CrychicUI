package schedule

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BookingOptions are the booking labels; Done takes day and slot.
type BookingOptions struct{ Title, Confirm, DayFormat, Done string }

var (
	confirmBase = s.Of(across, s.Justify(s.Center), s.Gap(6), s.Padding(8, 12))
	primary     = s.Of(s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent), s.Hover(s.Background(s.Palette.AccentHover)))
	bannerBase  = s.Of(across, s.Gap(8), s.Padding(8))
	bannerLook  = s.Of(filled, s.Background(s.Palette.Success.Alpha(0.12)), s.TextColor(s.Palette.Success))
)

// bookable is the checked days and slots.
type bookable struct {
	days  []time.Time
	slots []string
}

// Booking picks a day (zero: none) and slot; cue Success.
func Booking[D ui.ListValue[time.Time], S ui.ListValue[string]](days D, slots S, day *ui.Signal[time.Time], slot *ui.Signal[string],
	confirmed *ui.Signal[bool], o BookingOptions) ui.Element {
	readDays, readSlots := kit.List[time.Time](days), kit.List[string](slots)
	if readDays == nil || readSlots == nil || day == nil || slot == nil || confirmed == nil {
		panic("schedule: Booking has invalid data")
	}
	all := ui.NewMemoFunc(func() bookable {
		v, now := bookable{readDays(), readSlots()}, day.Get()
		if len(v.days) == 0 || len(v.slots) == 0 || !now.IsZero() && !slices.ContainsFunc(v.days, now.Equal) {
			panic("schedule: Booking has invalid data")
		}
		for i, value := range v.slots {
			if value == "" || slices.Contains(v.slots[:i], value) {
				panic(fmt.Sprintf("schedule: Booking slot %q is empty or repeated", value))
			}
		}
		for i, date := range v.days {
			if slices.ContainsFunc(v.days[:i], date.Equal) {
				panic(fmt.Sprintf("schedule: Booking day %v repeats", date))
			}
		}
		return v
	}, nil)
	def(&o.Title, "Book a time")
	def(&o.Confirm, "Book")
	def(&o.DayFormat, "Mon 02")
	def(&o.Done, "Booked for %s at %s")
	ready := func() bool { return !day.Get().IsZero() && slices.Contains(all.Get().slots, slot.Get()) }
	root := card()
	picked := func(event string, index int) {
		confirmed.Set(false)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("Booking", event, "index", index)
	}
	return root.Children(func() {
		kit.CardHead("calendar-check", o.Title, nil)
		ui.Column().BaseStyle(s.Gap(12), s.Padding(12)).Style(filled).Children(func() {
			ui.Box().BaseStyle(chipsBase).Style(filled).Children(func() {
				rows(func() []time.Time { return all.Get().days }, instant, func(_ [2]int64, date func() time.Time) {
					text := func() string { return date().Format(o.DayFormat) }
					pill(text, func() bool { return day.Get().Equal(date()) }, s.Palette.Accent, func() {
						ui.Text(text).Style(rem(0.75), bold, kept)
					}).OnClick(func() {
						if at := date(); !day.Peek().Equal(at) {
							day.Set(at)
							picked("day", slices.IndexFunc(all.Peek().days, at.Equal))
						}
					})
				})
			})
			ui.Box().BaseStyle(s.Gap(6)).Style(filled, s.Columns(s.Repeat(3, s.Fr(1)))).Children(func() {
				arrive := kit.Stagger()
				ui.For(func() []string { return all.Get().slots }, func(v string) string { return v }, func(value string) {
					arrive(pill(value, func() bool { return slot.Get() == value }, s.Palette.Accent, func() {
						glyph("clock", 12)
						ui.Text(value).Style(rem(0.75), kept)
					}).OnClick(func() {
						if slot.Peek() != value {
							slot.Set(value)
							picked("slot", slices.Index(all.Peek().slots, value))
						}
					}))
				})
			})
			confirm := ui.ButtonBase().BaseStyle(confirmBase).Label(o.Confirm).Disabled(func() bool { return !ready() || confirmed.Get() })
			kit.Press(confirm).Style(primary, filled, s.Radius(kit.Radius(1))).OnClick(func() {
				confirmed.Set(true)
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("Booking", "confirmed")
			}).Children(func() {
				glyph("calendar-check", 16)
				ui.Text(o.Confirm).Style(bold, kept)
			})
			ui.Show(func() bool { return confirmed.Get() && ready() }, func() {
				banner := ui.Box().BaseStyle(bannerBase).Style(bannerLook, s.Radius(kit.Radius(1)))
				kit.Arrive(banner, kit.From{Y: 4, Scale: 0.97, Fade: 1}, 0).Children(func() {
					glyph("circle-check", 16)
					ui.Text(func() string { return fmt.Sprintf(o.Done, day.Get().Format(o.DayFormat), slot.Get()) }).Style(rem(0.8), bold, flexible)
				})
			})
		})
	})
}
