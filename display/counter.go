package display

import (
	"math"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Counter is a big number counting toward its target.
func Counter(target func() int) ui.Element {
	need(target, "Counter", "target")
	goal := checked(target, natural, "display: Counter target must be non-negative")
	from, to := 0, 0
	// A float32 holds the way, not the number itself.
	way := ui.NewAnimated(0, ui.Smooth)
	at := func(p float32) int {
		if p == 1 {
			return to
		}
		return from + int(math.Round(float64(to-from)*float64(p)))
	}
	ui.Watch(goal.Get, func(next, _ int) {
		from, to = at(way.Peek()), next
		way.Jump(0)
		way.Set(1)
	})
	return ui.Box().Style(s.AlignSelf(s.Start)).Children(func() {
		ui.Text(func() string { return strconv.Itoa(at(way.Get())) }).
			Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(2)), s.FontFeatures("tnum"))
	})
}
