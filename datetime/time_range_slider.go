package datetime

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeRangeSliderOptions tune a TimeRangeSlider.
type TimeRangeSliderOptions struct {
	// Step divides a day; 30 minutes when zero.
	Step time.Duration
}

// TimeRangeSlider is two thumbs over one day.
func TimeRangeSlider(label string, from, to *ui.Signal[time.Duration], o TimeRangeSliderOptions) ui.Element {
	const day = 24 * time.Hour
	if o.Step == 0 {
		o.Step = 30 * time.Minute
	}
	bad := fmt.Sprintf("datetime: TimeRangeSlider %q needs 0 <= from <= to <= 24h on a %v step", label, o.Step)
	if label == "" || from == nil || to == nil || o.Step < time.Minute || day%o.Step != 0 {
		panic(bad)
	}
	always(func() bool {
		lo, hi := from.Get(), to.Get()
		return lo >= 0 && lo <= hi && hi <= day && lo%o.Step == 0 && hi%o.Step == 0
	}, says(bad))
	where := regional()
	write := func(d func() time.Duration) func() string {
		return func() string { return where().write(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC).Add(d()), "jm") }
	}
	lo, syncLow := mirror(func() float64 { return from.Get().Minutes() })
	hi, syncHigh := mirror(func() float64 { return to.Get().Minutes() })
	root := ui.Column().BaseStyle(s.Gap(8)).Style(wide)
	return root.Children(func() {
		ui.Row().BaseStyle(line, s.Gap(4)).Children(func() {
			kit.Numeric(write(from.Get)).Style(s.FontWeight(600))
			kit.Muted("–")
			kit.Numeric(write(to.Get)).Style(s.FontWeight(600))
		})
		kit.OnChange(ui.RangeSlider(lo, hi, 0, day.Minutes(), o.Step.Minutes()).Label(label).Style(wide), sound.Tick).OnChange(func() {
			from.Set(onStep(lo.Peek(), o.Step))
			to.Set(onStep(hi.Peek(), o.Step))
			root.SetChanged()
			syncLow()
			syncHigh()
			kit.Log("TimeRangeSlider", "changed")
		})
		ui.Row().BaseStyle(apart).Style(wide).Children(func() {
			for h := 0; h <= 24; h += 6 {
				kit.Muted(write(func() time.Duration { return time.Duration(h) * time.Hour })).Style(s.FontSize(kit.Rem(0.75)))
			}
		})
	})
}

// onStep turns slider minutes into the nearest step.
func onStep(minutes float64, step time.Duration) time.Duration {
	return time.Duration(math.Round(minutes*float64(time.Minute)/float64(step))) * step
}
