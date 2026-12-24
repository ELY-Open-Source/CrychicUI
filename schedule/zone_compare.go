package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Zone is one timezone and hour offset from UTC.
type Zone struct {
	ID, Name string
	Offset   int
}

// ZoneCompareOptions word the day shifts.
type ZoneCompareOptions struct{ Next, Prev string }

var zoneBase = s.Of(s.Gap(8), s.Padding(10, 12))

// ZoneCompare shows one UTC hour across zones, with work hours.
func ZoneCompare[H ui.FloatValue, V ui.ListValue[Zone]](hour H, zones V, o ZoneCompareOptions) ui.Element {
	at, read := whole(hour), kit.List[Zone](zones)
	if read == nil {
		panic("schedule: ZoneCompare has invalid data")
	}
	def(&o.Next, "+1 day")
	def(&o.Prev, "−1 day")
	id := func(z Zone) string { return z.ID }
	all := ui.NewMemoFunc(func() []Zone {
		list := read()
		if h := at(); h < 0 || h > 23 || len(list) == 0 {
			panic("schedule: ZoneCompare has invalid data")
		}
		for _, zone := range list {
			if zone.Name == "" || zone.Offset < -23 || zone.Offset > 23 {
				panic(fmt.Sprintf("schedule: ZoneCompare has an invalid zone %q", zone.Name))
			}
		}
		kit.Unique(list, id, "schedule: ZoneCompare")
		return list
	}, nil)
	return ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup).Children(func() {
		arrive := kit.Stagger()
		rows(all.Get, id, func(_ string, zone func() Zone) {
			arrive(zoneRow(zone, func() int { return at() + zone().Offset }, o))
		})
	})
}

// zoneRow is a zone's clock; raw may leave 0-23.
func zoneRow(zone func() Zone, raw func() int, o ZoneCompareOptions) ui.Element {
	local := ui.NewMemo(func() int { return (raw() + 24) % 24 })
	light := func() bool { return local.Get() >= 6 && local.Get() < 18 }
	work := func() bool { return local.Get() >= 9 && local.Get() < 17 }
	name := func() string { return zone().Name }
	return kit.Card().BaseStyle(zoneBase).Style(filled).Children(func() {
		ui.Row().Style(filled, s.Gap(kit.Space(3))).Children(func() {
			tile(pick(light, "sun", "moon"), pick(light, s.Palette.Warning, s.Palette.TextMuted))
			ui.Column().Style(flexible).Children(func() {
				ui.Text(name).Style(rem(0.85), bold, oneLine)
				kit.Muted(func() string { return fmt.Sprintf("UTC%+d", zone().Offset) }).Style(rem(0.7))
			})
			ui.Show(func() bool { return raw() >= 24 || raw() < 0 }, func() {
				kit.Chip(pick(func() bool { return raw() < 0 }, o.Prev, o.Next), s.Palette.TextMuted)
			})
			kit.Numeric(func() string { return time.Date(2000, 1, 1, local.Get(), 0, 0, 0, time.UTC).Format("15:04") }).
				Style(rem(1.2), bold, s.TextColor(pick(work, s.Palette.Success, s.Palette.Text)))
		})
		strip := ui.Box().BaseStyle(s.Height(8)).Style(filled, round, s.Overflow(s.Clip)).Role(ui.RoleImage).Label(name)
		ui.Effect(func() {
			local.Get()
			strip.Repaint()
		})
		strip.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			step := r.W / 24
			for h := range 24 {
				fill := s.Palette.SurfaceHover
				if h >= 9 && h < 17 {
					fill = s.Palette.Success.Alpha(0.3)
				}
				if h == local.Peek() {
					fill = s.Palette.Accent
				}
				p.Fill(ui.Rect{X: r.X + float32(h)*step + 0.5, Y: r.Y, W: step - 1, H: r.H}, fill, 0)
			}
		}))
	})
}
