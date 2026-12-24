package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ServerLoadOptions word the card; Host names the machine.
type ServerLoadOptions struct{ Title, CPU, Memory, Host string }

// ServerLoad shows CPU and memory bars that warm with load.
func ServerLoad[C, M ui.FloatValue](cpu C, memory M, o ServerLoadOptions) ui.Element {
	def(&o.Title, "Server load")
	def(&o.CPU, "CPU")
	def(&o.Memory, "Memory")
	reads := [2]func() float64{num(cpu), num(memory)}
	loads := ui.NewMemo(func() (v [2]float64) {
		for i, read := range reads {
			v[i] = read()
			if v[i] < 0 || v[i] > 100 || !finite(v[i]) {
				panic("dashboard: ServerLoad needs CPU and memory in [0,100]")
			}
		}
		return v
	})
	return card().Children(func() {
		kit.CardHead("server", o.Title, func() {
			if o.Host != "" {
				kit.Chip(o.Host, s.Palette.TextMuted)
			}
		})
		stack(bodyBase).Children(func() {
			arrive := kit.Stagger()
			for i, row := range [...]struct{ name, mark string }{{o.CPU, "cpu"}, {o.Memory, "memory-stick"}} {
				ink := func() s.Color { return heat(loads.Get()[i]) }
				arrive(line(s.Gap(12))).Children(func() {
					tile(always(row.mark), ink)
					ui.Column().BaseStyle(s.Gap(6)).Style(flexible).Children(func() {
						line().Children(func() {
							ui.Text(row.name).Style(rem(0.85), restLine)
							kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", loads.Get()[i]) }).Style(rem(0.85), bold, kept, s.TextColor(ink))
						})
						progress(always(row.name), func() float64 { return loads.Get()[i] / 100 }, ui.AnimateColorTo(ink, ui.Snappy))
					})
				})
			}
		})
	})
}

// heat colors a load in percent.
func heat(v float64) s.Color {
	switch {
	case v >= 90:
		return s.Palette.Danger
	case v >= 70:
		return s.Palette.Warning
	}
	return s.Palette.Accent
}
