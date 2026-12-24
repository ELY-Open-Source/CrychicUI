package display

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Delta is a signed change colored up or down.
func Delta[V ui.FloatValue](value V) ui.Element {
	at := checked(number(value, "Delta", "value"), finite, "display: Delta value must be finite")
	return kit.Numeric(func() string { return fmt.Sprintf("%+.1f", at.Get()) }).
		Style(s.TextColor(func() s.Color { return trend(at.Get()) }))
}
