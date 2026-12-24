package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Preset is the last Days days, today included.
type Preset struct {
	Label string
	Days  int
}

// PresetRangeOptions tune a PresetRange.
type PresetRangeOptions struct {
	// Presets default to today, 7 days and 30 days.
	Presets []Preset
	// Custom, From and To label the custom choice.
	Custom, From, To string
}

// PresetRange picks a preset range, or custom dates.
func PresetRange(label string, from, to *ui.Signal[time.Time], o PresetRangeOptions) ui.Element {
	if label == "" || from == nil || to == nil {
		panic("datetime: PresetRange needs a label and dates")
	}
	if o.Presets == nil {
		o.Presets = []Preset{{"Today", 1}, {"7 days", 7}, {"30 days", 30}}
	}
	labels := make([]string, 0, len(o.Presets)+1)
	for _, p := range o.Presets {
		if p.Label == "" || p.Days < 1 {
			panic(fmt.Sprintf("datetime: PresetRange preset %q needs a label and a day or more", p.Label))
		}
		labels = append(labels, p.Label)
	}
	def(&o.Custom, "Custom")
	def(&o.From, "From")
	def(&o.To, "To")
	labels = append(labels, o.Custom)
	c, now, custom := ui.Current(), today(), ui.NewSignal(false)
	picked, sync := mirror(func() string {
		// Of two presets with the same days the last shows.
		shown := o.Custom
		for _, p := range o.Presets {
			if !custom.Get() && sameDay(to.Get(), now()) && sameDay(from.Get(), now().AddDate(0, 0, 1-p.Days)) {
				shown = p.Label
			}
		}
		return shown
	})
	root := ui.Column().BaseStyle(s.Gap(12)).Style(start)
	log := func() { kit.Log("PresetRange", "custom") }
	return root.Children(func() {
		choice.Segments(label, labels, picked).OnChange(func() {
			i := slices.Index(labels, picked.Peek())
			custom.Set(i == len(o.Presets))
			if !custom.Peek() {
				at := c.Now()
				setRange(root, from, to, onDay(at.AddDate(0, 0, 1-o.Presets[i].Days), from.Peek()), onDay(at, to.Peek()))
			}
			sync()
			kit.Log("PresetRange", "picked", "index", i)
		})
		ui.Show(func() bool { return picked.Get() == o.Custom }, func() {
			ui.Row().BaseStyle(side, s.Gap(8)).Style(fluid(ui.Animation{}), s.Enter(s.Y(-8)), s.Exit(s.Collapse(true))).Children(func() {
				input := func(date *ui.Signal[time.Time], name string) {
					in := ui.DateInput(date).Label(name)
					in.OnChange(func() {
						if lo, hi := from.Peek(), to.Peek(); dayBefore(hi, lo) {
							from.Set(onDay(hi, lo))
							to.Set(onDay(lo, hi))
						}
					})
					forward(in, root, sound.Select, log)
				}
				input(from, o.From)
				input(to, o.To)
			})
		})
	})
}
