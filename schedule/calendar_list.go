package schedule

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Calendar is one calendar and color index.
type Calendar struct {
	ID, Name string
	Tint     int
}

// CalendarListOptions word the list; Shown takes shown and total.
type CalendarListOptions struct{ Title, Shown string }

var (
	calendarBase = s.Of(across, s.Gap(10), s.Padding(6, 8))
	calendarLook = s.Of(filled, s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.7))))
)

// CalendarList toggles the IDs of visible calendars; cue Toggle.
func CalendarList[V ui.ListValue[Calendar]](calendars V, visible *ui.Signal[[]string], o CalendarListOptions) ui.Element {
	read := kit.List[Calendar](calendars)
	if read == nil || visible == nil {
		panic("schedule: CalendarList needs calendars and visibility")
	}
	def(&o.Title, "My calendars")
	def(&o.Shown, "%d of %d")
	id := func(v Calendar) string { return v.ID }
	all := ui.NewMemoFunc(func() []Calendar {
		list := read()
		if len(list) == 0 {
			panic("schedule: CalendarList needs calendars and visibility")
		}
		seen := map[string]bool{}
		for _, calendar := range list {
			if calendar.Name == "" || calendar.Tint < 0 || calendar.Tint > 3 || seen[calendar.Name] {
				panic(fmt.Sprintf("schedule: CalendarList has an invalid or repeated calendar %q", calendar.Name))
			}
			seen[calendar.Name] = true
		}
		kit.Unique(list, id, fmt.Sprintf("schedule: CalendarList %q", o.Title))
		subset("schedule: CalendarList needs calendars and visibility", list, id, visible.Get())
		return list
	}, nil)
	root := card()
	return root.Children(func() {
		kit.CardHead("calendars", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Shown, len(visible.Get()), len(all.Get())) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(all.Get, id, func(id string, calendar func() Calendar) {
				name := func() string { return calendar().Name }
				on := func() bool { return slices.Contains(visible.Get(), id) }
				b := kit.Press(ui.ButtonBase().BaseStyle(calendarBase).Label(name).Checked(on)).Style(calendarLook, s.Radius(kit.Radius(1)))
				b.OnClick(func() {
					shown := toggle(visible, id)
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("CalendarList", "toggled", "index", slices.IndexFunc(all.Peek(), func(v Calendar) bool { return v.ID == id }), "visible", shown)
				})
				arrive(b).Children(func() {
					ink := func() s.Color { return inks[calendar().Tint] }
					ui.Box().BaseStyle(centered, s.Size(18)).Style(kept, eased, s.Radius(kit.Space(1)), s.BorderWidth(1), s.BorderColor(ink),
						s.TextColor(s.Palette.AccentText), s.Background(func() s.Color {
							if on() {
								return ink()
							}
							return ink().Alpha(0)
						})).Children(func() { check(on, "check", 12) })
					ui.Text(name).Style(rem(0.85), restLine, eased, s.TextColor(pick(on, s.Palette.Text, s.Palette.TextMuted)))
				})
			})
		})
	})
}

// subset panics for a twin or unknown chosen ID.
func subset[T any](text string, list []T, id func(T) string, chosen []string) {
	for i, v := range chosen {
		if slices.Contains(chosen[:i], v) || !slices.ContainsFunc(list, func(it T) bool { return id(it) == v }) {
			panic(text)
		}
	}
}

// toggle adds or removes id; on means added.
func toggle(chosen *ui.Signal[[]string], id string) (on bool) {
	ids := slices.Clone(chosen.Peek())
	i := slices.Index(ids, id)
	if i < 0 {
		chosen.Set(append(ids, id))
		return true
	}
	chosen.Set(slices.Delete(ids, i, i+1))
	return false
}
