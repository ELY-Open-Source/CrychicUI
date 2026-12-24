package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyValuePair is one key and value row.
type KeyValuePair struct{ ID, Key, Value string }

func (p KeyValuePair) id() string { return p.ID }

var pairBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(12))

// KeyValue is one key and value pair; value cross-fades.
func KeyValue[K, V ui.StringValue](key K, value V) ui.Element {
	name := text(key, "KeyValue", "key")
	need(value, named("KeyValue", ui.Untrack(name)), "value")
	return ui.Box().BaseStyle(pairBase).Children(func() {
		kit.Muted(name).Style(s.Width(kit.Rem(10)))
		ui.Text(value).Style(s.Grow(1)).ContentTransition(ui.ContentTransition{})
	})
}
