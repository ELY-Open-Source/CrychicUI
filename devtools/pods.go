package devtools

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PodStatus is a container's state.
type PodStatus int

const (
	PodRunning PodStatus = iota
	PodPending
	PodFailed
	PodTerminating
)

// Pod is one container; CPU and Memory are 0..1.
type Pod struct {
	Name, Age   string
	Status      PodStatus
	Restarts    int
	CPU, Memory float64
}

// PodsOptions word the panel; Ready takes ready and total.
type PodsOptions struct {
	Title, Ready, Restarts, CPU, Memory string
	Statuses                            [4]string
}

// Pods lists containers with status and load.
func Pods[V ui.ListValue[Pod]](pods V, o PodsOptions) ui.Element {
	read, name := listed[Pod](pods), func(p Pod) string { return p.Name }
	now := checked(func() []Pod {
		all := read()
		if len(all) == 0 {
			panic("devtools: Pods needs pods")
		}
		for _, p := range all {
			if p.Age == "" || p.Status < PodRunning || p.Status > PodTerminating || p.Restarts < 0 ||
				!finite(p.CPU) || !finite(p.Memory) || p.CPU < 0 || p.CPU > 1 || p.Memory < 0 || p.Memory > 1 {
				panic(fmt.Sprintf("devtools: Pods %q needs an age, a status, restarts of at least 0 and loads in 0..1", p.Name))
			}
		}
		unique("Pods", column(all, name))
		return all
	})
	def(&o.Title, "Pods")
	def(&o.Ready, "%d of %d ready")
	def(&o.Restarts, "%d restarts")
	def(&o.CPU, "CPU")
	def(&o.Memory, "Mem")
	for i, name := range [...]string{"Running", "Pending", "Failed", "Terminating"} {
		def(&o.Statuses[i], name)
	}
	ready := func() (n int) {
		for _, p := range now.Get() {
			if p.Status == PodRunning {
				n++
			}
		}
		return n
	}
	return card(ui.RoleList).Children(func() {
		kit.CardHead("box", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Ready, ready(), len(now.Get())) }, func() s.Color {
				if ready() < len(now.Get()) {
					return s.Palette.Warning
				}
				return s.Palette.Success
			})
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, name, func(k string, p func() Pod) {
				arrive(hoverRow(rowBase)).Children(func() {
					podWords(k, p, o)
					podLoad(o.CPU, func() float64 { return p().CPU })
					podLoad(o.Memory, func() float64 { return p().Memory })
				})
			})
		})
	})
}

// podWords is a pod's light, name, status and age.
func podWords(name string, p func() Pod, o PodsOptions) {
	ink := func() s.Color {
		return [...]s.Color{s.Palette.Success, s.Palette.Warning, s.Palette.Danger, s.Palette.TextMuted}[p().Status]
	}
	pulse := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: time.Millisecond, Value: 1}})
	ui.Watch(func() bool { return p().Status == PodPending }, func(pending, _ bool) {
		if pending {
			pulse.Play([]ui.Keyframe{{Value: 0.4}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}},
				ui.KeyframeOptions{Repeat: ui.RepeatForever})
		} else {
			pulse.Jump(1)
		}
	})
	light(ink, 2.5).Style(ui.LiveOpacity(pulse))
	ui.Column().BaseStyle(wordBase).Style(flexible).Children(func() {
		ui.Text(name).Style(mono, rem(0.78), bold, fullLine)
		ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
			ui.Text(func() string { return o.Statuses[p().Status] }).Style(rem(0.7), bold, kept, s.TextColor(ink))
			dot()
			kit.Muted(func() string { return p().Age }).Style(rem(0.7), kept)
			ui.Show(func() bool { return p().Restarts > 0 }, func() {
				dot()
				ui.Text(func() string { return fmt.Sprintf(o.Restarts, p().Restarts) }).
					Style(rem(0.7), thin, s.TextColor(s.Palette.Warning))
			})
		})
	})
}

// podLoad is one named load with its bar.
func podLoad(name string, v func() float64) {
	ui.Column().BaseStyle(s.Width(64), s.Gap(3)).Style(kept).Children(func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal)).Style(filled).Children(func() {
			kit.Muted(name).Style(rem(0.62), restLine)
			kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", v()*100) }).Style(rem(0.62), kept)
		})
		meter(name, v, func() s.Color { return loadInk(v()) }, 1)
	})
}
