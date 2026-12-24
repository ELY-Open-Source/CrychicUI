package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// Subtitle is muted text whose changes cross-fade.
func Subtitle[V ui.StringValue](text V) ui.Element {
	need("Subtitle", "", "text", text)
	return crossFade(kit.Muted(text))
}
