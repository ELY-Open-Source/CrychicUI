package color

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	fieldsBase = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8))
	fieldChip  = s.Size(36, 36)
)

// popover shows MyGo's picker for value below anchor.
func popover(anchor ui.Element, label string, open *ui.Signal[bool], value *ui.Signal[s.Color]) {
	ui.Popover(anchor, open, func(p ui.Element) {
		// A hidden text names it, unseen by Find.
		p.LabelledBy(ui.Text(label).Hidden(true)).TabStop(false).AutoFocus(ui.FocusOptions{NoRing: true})
		ui.ColorPicker(value).OnChange(func() { anchor.SetChanged() })
	})
}

// channels are the three numbers a color splits into.
type channels struct {
	names      [3]string
	his, steps [3]float64
	split      func(s.Color) [3]float64
	join       func(v [3]float64, alpha uint8) s.Color
}

// edit makes a swatch and inputs; numbers are unrounded.
func (ch channels) edit(component string, root ui.Element, value *ui.Signal[s.Color]) (numbers func() [3]float64) {
	c, col := ui.Current(), follow(value)
	made := col.Peek()
	exact := ui.NewSignal(ch.split(made))
	// NumberInput calls its own rounding an edit, so round first.
	rounded := func(i int) float64 {
		p := math.Round(1 / ch.steps[i])
		return math.Round(exact.Peek()[i]*p) / p
	}
	var vals [3]*ui.Signal[float64]
	for i := range vals {
		vals[i] = ui.NewSignal(rounded(i))
	}
	show := func(v, _ s.Color) {
		if v == made {
			return
		}
		made = v
		exact.Set(ch.split(v))
		for i, val := range vals {
			val.Set(rounded(i))
		}
	}
	ui.Watch(col.Get, show)
	gone := false
	ui.OnCleanup(func() { gone = true })
	swatch(col.Get, fieldChip)
	for i, val := range vals {
		ui.Field(ch.names[i], func() {
			in := kit.OnChange(ui.NumberInput(val, 0, ch.his[i], ch.steps[i]), sound.Tick)
			in.OnChange(func() {
				all := exact.Peek()
				all[i] = val.Peek()
				exact.Set(all)
				next := ch.join(all, made.A)
				if next == made {
					return
				}
				made = next
				value.Set(next)
				root.SetChanged()
				if col.Peek() != next {
					// NumberInput still writes its text after this.
					c.Post(func() {
						if !gone {
							show(col.Peek(), next)
						}
					})
				}
				kit.Log(component, "changed")
			})
		})
	}
	return exact.Get
}
