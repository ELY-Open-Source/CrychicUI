package typography

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// Duration is a human duration with rolling digits.
func Duration(d func() time.Duration) ui.Element {
	need("Duration", "", "d", d)
	return kit.Numeric(func() string {
		d := d()
		switch {
		case d < 0:
			panic("typography: Duration must be non-negative")
		case d >= time.Hour:
			return fmt.Sprintf("%dh %dm", d/time.Hour, (d%time.Hour)/time.Minute)
		case d >= time.Minute:
			return fmt.Sprintf("%dm %ds", d/time.Minute, (d%time.Minute)/time.Second)
		}
		return fmt.Sprintf("%ds", d/time.Second)
	})
}
