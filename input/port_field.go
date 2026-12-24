package input

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// PortFieldOptions tune a PortField.
type PortFieldOptions struct {
	// Label and Error are caller copy.
	Label, Error string
}

// PortField edits a port from 1 through 65535.
func PortField(label string, value *ui.Signal[int], o PortFieldOptions) ui.Element {
	if value == nil {
		panic("input: PortField needs a value")
	}
	ui.Effect(func() {
		if value.Get() < 0 {
			panic("input: PortField needs a value")
		}
	})
	def(&o.Label, label)
	def(&o.Error, "Use a port from 1 through 65535.")
	root := stack(4)
	return root.Children(func() {
		name := caption(o.Label)
		text := ui.NewSignal("")
		in := themed(text, "")
		in.LabelledBy(name)
		in.OnChange(func() {
			if port, ok := parsePort(text.Peek()); ok && port != value.Peek() {
				value.Set(port)
				root.SetChanged()
				sound.Play(sound.Tick)
			}
		})
		mirror(in.Element, value, func() { text.Set(strconv.Itoa(value.Peek())) })
		problem(func() bool {
			_, ok := parsePort(text.Get())
			return text.Get() != "" && !ok
		}, o.Error)
	})
}

// parsePort reads a port; false when it is none.
func parsePort(text string) (int, bool) {
	port, err := strconv.Atoi(text)
	return port, err == nil && port >= 1 && port <= 65535
}
