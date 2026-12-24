package finance

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConverterOptions word errors; Rate takes from, rate and to.
type ConverterOptions struct{ Invalid, Rate string }

// Converter turns an amount into another currency; cue Tick.
func Converter[V ui.FloatValue](amount *ui.Signal[string], rate V, from, to string, o ConverterOptions) ui.Element {
	read := num(rate)
	per := checked(func() float64 {
		v := read()
		if amount == nil || !(v > 0) || !finite(v) || from == "" || to == "" {
			panic(fmt.Sprintf("finance: Converter %s to %s needs a positive rate and bound text, got %v", from, to, v))
		}
		return v
	})
	def(&o.Invalid, "Enter a number")
	def(&o.Rate, "1 %s = %s %s")
	convert := func() (float64, bool) {
		value, err := strconv.ParseFloat(strings.TrimSpace(amount.Get()), 64)
		converted := value * per.Get()
		return converted, err == nil && value >= 0 && finite(value) && finite(converted)
	}
	// The amount keeps its last good value as it leaves.
	var last float64
	converted := func() float64 {
		if v, ok := convert(); ok {
			last = v
		}
		return last
	}
	root := card(4, s.Gap(8), s.Padding(12))
	field := func(content func()) {
		ui.Row().BaseStyle(noteBase).Style(filled, corners(), surface).Children(content)
	}
	return root.Children(func() {
		field(func() {
			ui.TextInputBase(amount).OnChange(func() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Converter", "edited")
			}).Label(from).Style(rest)
			word(from, 0.85).Style(bold)
		})
		ui.Box().BaseStyle(centered, s.Size(32)).Style(kept, pill, outlined, muted, s.AlignSelf(s.Center), s.Background(s.Palette.Background)).
			Children(func() { glyph("arrow-down", 14) })
		field(func() {
			ui.Show(func() bool { _, ok := convert(); return ok }, func() {
				money(converted, to, 1.3).Style(bold, rest)
			}, func() {
				glyph("triangle-alert", 14).Style(s.TextColor(s.Palette.Danger))
				ui.Text(o.Invalid).Style(rem(0.85), s.TextColor(s.Palette.Danger), rest)
			})
		})
		word(func() string { return fmt.Sprintf(o.Rate, from, strconv.FormatFloat(per.Get(), 'f', 4, 64), to) }, 0.75).Style(muted)
	})
}
