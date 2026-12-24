package input

import (
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PercentField is a percent suffix clamped from zero to 100.
func PercentField(label string, value *ui.Signal[float64]) ui.Element {
	if value == nil {
		panic("input: PercentField needs a finite value")
	}
	needFinite(value, "input: PercentField needs a finite value")
	root := stack(4)
	// change reports whether the clamped number was new.
	change := func(v float64) bool {
		v = min(100, max(0, v))
		if v == value.Peek() {
			return false
		}
		value.Set(v)
		root.SetChanged()
		sound.Play(sound.Tick)
		return true
	}
	return root.Children(func() {
		name := caption(label)
		frame().Children(func() {
			text := ui.NewSignal("")
			show := func() { text.Set(strconv.FormatFloat(value.Peek(), 'f', -1, 64)) }
			in := bare(text, "", s.Padding(8, 0, 8, 12))
			in.LabelledBy(name)
			in.OnTextKey(func(k ui.TextKey) bool {
				way := map[ui.Key]float64{ui.KeyUp: 1, ui.KeyDown: -1}[k.Key]
				if way != 0 && change(value.Peek()+way) {
					show()
				}
				return way != 0
			})
			in.OnChange(func() {
				if v, err := strconv.ParseFloat(strings.TrimSpace(text.Peek()), 64); err == nil && finite(v) {
					change(v)
				}
			})
			mirror(in.Element, value, show)
			kit.Muted("%").BaseStyle(s.Padding(8, 12, 8, 4))
		})
	})
}

// mirror runs show on blur and on changes while unfocused.
func mirror[T comparable](in ui.Element, value *ui.Signal[T], show func()) {
	ui.Watch(value.Get, func(_, _ T) {
		if !in.Focused() {
			show()
		}
	})
	in.OnFocus(func(on bool) {
		if !on {
			show()
		}
	})
}
