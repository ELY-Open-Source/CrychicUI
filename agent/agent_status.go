package agent

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RunState is where an agent's run stands.
type RunState uint8

// Run states.
const (
	Idle RunState = iota
	Working
	Blocked
	Done
	runStateCount
)

// AgentStatusOptions name the states.
type AgentStatusOptions struct {
	Idle, Working, Blocked, Done string
}

// names are the states' words, defaults filled in.
func (o AgentStatusOptions) names() [runStateCount]string {
	def(&o.Idle, "Idle")
	def(&o.Working, "Working")
	def(&o.Blocked, "Blocked")
	def(&o.Done, "Done")
	return [runStateCount]string{o.Idle, o.Working, o.Blocked, o.Done}
}

var runInks = [runStateCount]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Success}

// AgentStatus shows a state dot and text.
func AgentStatus(state func() RunState, o AgentStatusOptions) ui.Element {
	need("AgentStatus", "state", state)
	now := valid(state, func(v RunState) bool { return v < runStateCount },
		func(v RunState) string { return fmt.Sprintf("agent: AgentStatus state %d unknown", v) })
	names := o.names()
	name := func() string { return names[now.Get()] }
	ink := ui.AnimateColorTo(func() s.Color { return runInks[now.Get()] }, ui.Snappy)
	halo := looping(func() bool { return now.Get() == Working }, 1400*time.Millisecond)
	root := ui.Row().BaseStyle(across, s.Gap(6), s.Padding(2, 8)).Style(hugged, pill, s.TextColor(ink.Get),
		s.Background(func() s.Color { return ink.Get().Alpha(0.12) })).Role(ui.RoleStatus).Label(name)
	return root.Children(func() {
		dot := ui.Box().BaseStyle(s.Size(16), s.Margin(-4)).Style(kept)
		repaint(dot, func() {
			ink.Get()
			halo.Get()
		})
		dot.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy, rad, col := r.X+r.W/2, r.Y+r.H/2, r.W/4, ink.Peek()
			if at := halo.Peek(); at > 0 {
				grow := rad * (1 + float32(math.Sqrt(float64(at))))
				p.Fill(ui.Rect{X: cx - grow, Y: cy - grow, W: 2 * grow, H: 2 * grow}, col.Alpha(0.4*(1-at)), 999)
			}
			p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, col, 999)
		}))
		ui.Text(name).Style(rem(0.8), bold).ContentTransition(ui.ContentTransition{})
	})
}
