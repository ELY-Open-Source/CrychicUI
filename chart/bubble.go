package chart

import (
	"github.com/egoist/mygo/ui"
)

// BubbleOptions tune a Bubble.
type BubbleOptions = LineOptions

// Bubble places points sized by Size.
func Bubble[P ui.ListValue[Point]](label string, points P, at *ui.Signal[int], o BubbleOptions) ui.Element {
	return dots(label, list[Point](points), at, o, true, "Bubble")
}
