package chart

import "github.com/egoist/mygo/ui"

// PieOptions tune a Pie.
type PieOptions struct {
	// Size is the pie's width; zero gives the default.
	Size float32
	// Format prints a value; "%g" when empty.
	Format string
}

// Pie slices a circle; the chosen slice lifts.
func Pie[N ui.ListValue[string], V ui.ListValue[float64]](label string, names N, vs V, at *ui.Signal[int], o PieOptions) ui.Element {
	return pies(label, list[string](names), list[float64](vs), at, o.Size, 0, o.Format, "Pie", nil)
}
