package media

import (
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
)

// SpeedMenuOptions tune a SpeedMenu.
type SpeedMenuOptions struct {
	// Format writes a speed; "%g×" when empty.
	Format string
}

// SpeedMenu picks a playback speed from a list.
func SpeedMenu(label string, speeds []float64, speed *ui.Signal[float64], open *ui.Signal[bool], o SpeedMenuOptions) ui.Element {
	if label == "" || len(speeds) == 0 || speed == nil || open == nil {
		panic(fmt.Sprintf("media: SpeedMenu %q needs a label, speeds and state", label))
	}
	def(&o.Format, "%g×")
	for i, v := range speeds {
		if !(v > 0) || math.IsInf(v, 0) || slices.Index(speeds, v) != i {
			panic(fmt.Sprintf("media: SpeedMenu %q speeds must be distinct, finite and above 0", label))
		}
	}
	needs(func() bool { return slices.Contains(speeds, speed.Get()) }, fmt.Sprintf("media: SpeedMenu %q speed must be one of its speeds", label))
	return menu("SpeedMenu", label, func() []float64 { return speeds }, func(v float64) float64 { return v },
		func(v float64) string { return fmt.Sprintf(o.Format, v) }, speed, open)
}
