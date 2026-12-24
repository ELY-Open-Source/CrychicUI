package desktop

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Process is a running process; CPU is a percent.
type Process struct {
	// ID stays the same for the life of a process.
	ID, Name, Icon string
	CPU            float64
	Memory         int64
}

func processID(p Process) string { return p.ID }

// TaskManagerOptions word the table; CPU formats a percent.
type TaskManagerOptions struct{ Title, CPU string }

var (
	tasksBase = s.Of(across, s.Gap(8), s.Padding(12, 16))
	taskBase  = s.Of(across, s.Gap(12), s.Padding(6, 16))
)

// TaskManager lists processes busiest first, with CPU and memory.
func TaskManager[V ui.ListValue[Process]](procs V, o TaskManagerOptions) ui.Element {
	def(&o.Title, "Processes")
	def(&o.CPU, "%.1f%%")
	read := listed("TaskManager", "procs", procs, func(all []Process) {
		for _, p := range all {
			if p.Icon == "" || math.IsNaN(p.CPU) || p.CPU < 0 || p.CPU > 100 || p.Memory < 0 {
				panic(fmt.Sprintf("desktop: TaskManager process %q needs an icon, CPU 0 to 100 and memory of 0 or more", p.Name))
			}
		}
		unique("TaskManager", column(all, func(p Process) string { return p.Name }))
		unique("TaskManager", column(all, processID))
	})
	busiest := ui.NewMemoFunc(func() []Process {
		return slices.SortedStableFunc(slices.Values(read()), func(a, b Process) int { return cmp.Compare(b.CPU, a.CPU) })
	}, nil)
	return card().Role(ui.RoleTable).Label(o.Title).Children(func() {
		ui.Box().BaseStyle(tasksBase).Style(filled, under).Children(func() {
			tile("cpu", s.Palette.Accent, 8)
			ui.Text(o.Title).Style(rem(0.92), bold, restLine)
			kit.Chip(func() string { return strconv.Itoa(len(read())) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(s.Padding(4, 0)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			each(busiest.Get, processID, func(_ string, p func() Process) {
				row := ui.Box().BaseStyle(taskBase).Style(filled).Role(ui.RoleRow)
				stagger(row).Children(func() {
					glyph(func() string { return p().Icon }, 16).Style(muted)
					ui.Text(func() string { return p().Name }).Style(rem(0.8), restLine).Role(ui.RoleCell)
					taskLoad(func() float64 { return p().CPU }, o.CPU)
					typography.Bytes(func() int64 { return p().Memory }).BaseStyle(s.Width(72)).
						Style(mono, rem(0.72), muted, hugging, s.TextAlign(s.End)).Role(ui.RoleCell)
				})
			})
		})
	})
}

// taskLoad is a CPU share as text over a bar.
func taskLoad(cpu func() float64, format string) {
	ink := func() s.Color {
		switch v := cpu(); {
		case v >= 50:
			return s.Palette.Danger
		case v >= 20:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
	hue := ui.NewMemo(ink)
	fill := ui.AnimateTo(func() float32 { return float32(cpu() / 100) }, ui.Smooth)
	ui.Column().BaseStyle(s.Width(72), s.Gap(2)).Style(kept).Role(ui.RoleCell).Children(func() {
		kit.Numeric(func() string { return fmt.Sprintf(format, cpu()) }).
			Style(mono, rem(0.72), s.TextColor(hue), fullLine, s.TextAlign(s.End))
		track := ui.Box().BaseStyle(s.Height(3)).Style(filled, pill, bar)
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			if v := fill.Peek(); v > 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * v, H: r.H}, hue.Peek(), r.H/2)
			}
		})
		repaint(track, func() { fill.Get(); hue.Get() })
	})
}
