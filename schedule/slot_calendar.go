package schedule

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlotDay is one date and available count.
type SlotDay struct {
	ID, Date  string
	Available int
}

// SlotCalendarOptions word the counts.
type SlotCalendarOptions struct{ Full, Left, One string }

var (
	slotBase = s.Of(s.Gap(4), s.Padding(6), s.Height(60))
	slotLook = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.12)), s.BorderColor(s.Palette.Accent)))
)

// SlotCalendar picks the ID of a free date; cue Select.
func SlotCalendar[V ui.ListValue[SlotDay]](days V, picked *ui.Signal[string], o SlotCalendarOptions) ui.Element {
	read := kit.List[SlotDay](days)
	if read == nil || picked == nil {
		panic("schedule: SlotCalendar needs days and a pick")
	}
	def(&o.Full, "Full")
	def(&o.Left, "%d left")
	def(&o.One, "1 left")
	id := func(d SlotDay) string { return d.ID }
	all := ui.NewMemoFunc(func() []SlotDay {
		list, now := read(), picked.Get()
		seen := map[string]bool{}
		for _, day := range list {
			// A blank ID stands for no pick.
			if day.ID == "" || day.Date == "" || day.Available < 0 || seen[day.Date] {
				panic(fmt.Sprintf("schedule: SlotCalendar has an invalid or repeated day %q", day.Date))
			}
			seen[day.Date] = true
		}
		kit.Unique(list, id, "schedule: SlotCalendar")
		if len(list) == 0 || now != "" && !slices.ContainsFunc(list, func(d SlotDay) bool { return d.ID == now }) {
			panic("schedule: SlotCalendar needs days and a pick")
		}
		return list
	}, nil)
	root := ui.Box().BaseStyle(s.Gap(4)).Style(filled, seven).Role(ui.RoleGroup)
	return root.Children(func() {
		arrive := wave()
		at := func(id string) int { return slices.IndexFunc(all.Peek(), func(d SlotDay) bool { return d.ID == id }) }
		rows(all.Get, id, func(id string, day func() SlotDay) {
			date := func() string { return day().Date }
			b := ui.ButtonBase().BaseStyle(slotBase).Label(date).Checked(func() bool { return picked.Get() == id }).
				Disabled(func() bool { return day().Available == 0 })
			kit.Press(b).Style(slotLook, s.Radius(kit.Space(1.5)))
			b.OnClick(func() {
				if picked.Peek() == id {
					return
				}
				picked.Set(id)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("SlotCalendar", "picked", "index", at(id))
			})
			arrive(b, at(id)/7).Children(func() {
				ui.Text(date).Style(rem(0.7), bold, oneLine)
				ink := func() s.Color {
					switch n := day().Available; {
					case n == 0:
						return s.Palette.TextMuted
					case n <= 2:
						return s.Palette.Warning
					}
					return s.Palette.Success
				}
				ui.Row().Style(s.Gap(kit.Space(1))).Children(func() {
					ui.Box().BaseStyle(s.Size(6)).Style(kept, round, s.Background(ink))
					ui.Text(func() string {
						switch n := day().Available; n {
						case 0:
							return o.Full
						case 1:
							return o.One
						default:
							return fmt.Sprintf(o.Left, n)
						}
					}).Style(rem(0.6), oneLine, s.TextColor(ink))
				})
			})
		})
	})
}
