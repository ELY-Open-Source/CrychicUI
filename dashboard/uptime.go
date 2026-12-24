package dashboard

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Status is a service health state.
type Status uint8

const (
	Up Status = iota
	Degraded
	Down
)

// UptimeDay is one day's service status.
type UptimeDay struct {
	ID, Label string
	Status    Status
}

// UptimeOptions word the card; States name each status.
type UptimeOptions struct {
	Title, Uptime string
	States        [3]string
}

var daysBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(2), s.Height(40))

// Uptime shows day bars by status; hover names a day.
func Uptime[V ui.ListValue[UptimeDay]](days V, o UptimeOptions) ui.Element {
	def(&o.Title, "Uptime")
	def(&o.Uptime, "%s uptime")
	nameStates(&o.States)
	list := listed(items[UptimeDay](days), func(d UptimeDay) string { return d.ID }, fmt.Sprintf("dashboard: Uptime %q", o.Title), func(all []UptimeDay) {
		if len(all) == 0 || len(all) > 90 {
			panic("dashboard: Uptime needs 1–90 days")
		}
		for _, d := range all {
			if d.Label == "" || d.Status > Down {
				panic(fmt.Sprintf("dashboard: Uptime day %q needs a label and a status", d.Label))
			}
		}
	})
	up := ui.NewMemo(func() float64 {
		n := 0
		for _, d := range list.all.Get() {
			if d.Status != Down {
				n++
			}
		}
		return float64(n) / float64(len(list.all.Get()))
	})
	return card().Children(func() {
		kit.CardHead("activity", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Uptime, fmt.Sprintf("%.2f%%", 100*up.Get())) },
				either(func() bool { return up.Get() < 0.99 }, s.Palette.Danger, s.Palette.Success))
		})
		stack(tightBox).Children(func() {
			over := ui.NewSignal(picked[string]{})
			sweep := drawIn(900 * time.Millisecond)
			ui.Box().BaseStyle(daysBase).Style(filled).Role(ui.RoleImage).Label(o.Title).Children(func() {
				list.each(func(id string, day func() UptimeDay, place func() int) {
					uptimeBar(id, day, place, list.last, over, sweep)
				})
			})
			var last UptimeDay
			shown := func() UptimeDay {
				if i := list.at(over.Get().key); i >= 0 {
					last = list.all.Get()[i]
				}
				return last
			}
			line().Children(func() {
				ui.Show(func() bool { return over.Get().on && list.at(over.Get().key) >= 0 }, func() {
					ui.Box().BaseStyle(s.Size(8)).Style(kept, pill, s.Background(func() s.Color { return statusInk(shown().Status) }))
					ui.Text(func() string { return shown().Label }).Style(rem(0.75), bold, kept)
					kit.Muted(func() string { return o.States[shown().Status] }).Style(rem(0.75), restLine)
				}, func() {
					kit.Muted(func() string { return list.all.Get()[0].Label }).Style(rem(0.7), s.Grow(1))
					kit.Muted(func() string { return list.all.Get()[list.last()].Label }).Style(rem(0.7), kept)
				})
			})
		})
	})
}

// nameStates fills in the default name of each status.
func nameStates(names *[3]string) {
	for i, name := range [...]string{"Operational", "Degraded", "Outage"} {
		def(&names[i], name)
	}
}

// uptimeBar is a day's bar, rising as the sweep comes.
func uptimeBar(id string, day func() UptimeDay, place, last func() int, over *ui.Signal[picked[string]], sweep *ui.Animated) {
	bar := ui.Box().Style(share, s.Height(s.Fill))
	pick(bar, over, id)
	ink := ui.AnimateColorTo(func() s.Color {
		c := statusInk(day().Status)
		if over.Get() == (picked[string]{id, true}) {
			return c
		}
		return c.Alpha(0.75)
	}, ui.Snappy)
	grow := ui.NewMemo(func() float32 { return min(1, max(0, sweep.Get()*float32(last()+7)-float32(place()))/6) })
	bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		h := r.H * grow.Peek()
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ink.Peek(), r.H/20)
	}))
	repaint(bar, ink.Get)
	repaint(bar, grow.Get)
}
