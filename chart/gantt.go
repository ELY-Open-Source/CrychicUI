package chart

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Task is a named stretch of time.
type Task struct {
	Name       string
	Start, End time.Time
}

// GanttOptions tune a Gantt.
type GanttOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Date is a Go layout; "Jan 2" default.
	Date string
}

// Gantt draws task bars over time, first on top.
func Gantt[K ui.ListValue[Task]](label string, tasks K, at *ui.Signal[int], o GanttOptions) ui.Element {
	def(&o.Date, "Jan 2")
	read := list[Task](tasks)
	return marked{comp: "Gantt", h: o.Height, lines: posts, shape: flat}.show(label, at, func() board {
		tasks := read()
		if len(tasks) == 0 {
			panic(fmt.Sprintf("chart: Gantt %q needs tasks", label))
		}
		names := make([]string, len(tasks))
		lo, hi := tasks[0].Start, tasks[0].End
		for i, k := range tasks {
			if !k.End.After(k.Start) {
				panic(fmt.Sprintf("chart: Gantt %q tasks must end after they start", label))
			}
			names[i] = k.Name
			lo, hi = minTime(lo, k.Start), maxTime(hi, k.End)
		}
		named("Gantt", label, names)
		b := board{n: len(tasks)}
		x, y := mc.NewTime(lo, hi), upward(names).Padding(0.3, 0.1)
		b.left, b.bottom = y.Ticks(), x.Ticks(5)
		for i, k := range tasks {
			tip := fmt.Sprintf("%s: %s – %s", k.Name, k.Start.Format(o.Date), k.End.Format(o.Date))
			b.bar(k.Name, tip, i, i, x.Span(k.Start, k.End), y.Band(len(tasks)-1-i), x.At(k.Start))
		}
		return b
	})
}
