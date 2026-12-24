package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stat is a label, a whole value and a unit.
type Stat struct {
	ID, Label string
	Value     int64
	Unit      string
}

// StatList shows label and value rows; values roll.
func StatList[V ui.ListValue[Stat]](label string, stats V) ui.Element {
	name := who("StatList", label)
	bad := name + " needs stats"
	if label == "" {
		panic(bad)
	}
	f := some(name, bad, stats, func(st Stat) string { return st.ID }, func(all []Stat) {
		unique("StatList", label, all, func(st Stat) string { return st.Label })
	})
	return ruledFrame(label).Children(func() {
		f.each(func(_ string, now func() Stat) {
			ui.Row().BaseStyle(across, s.Gap(8), s.Padding(10, 12)).Style(filled).Children(func() {
				kit.Muted(func() string { return now().Label }).Style(rest)
				motion.RollingDigits(func() int64 { return now().Value }).Style(rem(1))
				ui.Show(func() bool { return now().Unit != "" }, func() { kit.Muted(func() string { return now().Unit }) })
			})
		})
	})
}
