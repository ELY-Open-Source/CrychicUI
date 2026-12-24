package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DonutOptions tune a Donut.
type DonutOptions struct {
	Size float32
	// Format prints values; Total names the sum.
	Format, Total string
}

var centered = s.Of(s.Align(s.Center))

// Donut is a ring with the total in its center.
func Donut[N ui.ListValue[string], V ui.ListValue[float64]](label string, names N, vs V, at *ui.Signal[int], o DonutOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Total, "Total")
	nums := list[float64](vs)
	return pies(label, list[string](names), nums, at, o.Size, 0.62, o.Format, "Donut", func() {
		ui.Column().BaseStyle(centered).Children(func() {
			kit.Numeric(func() string {
				sum := 0.0
				for _, v := range nums() {
					sum += v
				}
				return fmt.Sprintf(o.Format, sum)
			}).Style(s.FontSize(kit.Rem(1.4)), s.FontWeight(s.Bold))
			kit.Muted(o.Total).Style(s.FontSize(kit.Rem(0.8)))
		})
	})
}
