package agent

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/fx"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThinkingOptions tune a Thinking label.
type ThinkingOptions struct {
	Label  string
	Format string
}

var thinkingBase = s.Of(across, s.Gap(8), s.Padding(6, 12))

// Thinking is a shimmering label with the elapsed time.
func Thinking(since time.Time, o ThinkingOptions) ui.Element {
	if since.IsZero() {
		panic("agent: Thinking needs a start time")
	}
	def(&o.Label, "Thinking")
	def(&o.Format, "%ds")
	secs := elapsed(since)
	root := ui.Row().BaseStyle(thinkingBase).Style(hugged, pill, s.Background(s.Palette.Surface)).Role(ui.RoleStatus).Label(o.Label)
	return root.Children(func() {
		pulse := ui.Loop(1400*time.Millisecond, ui.Linear)
		glyph("brain").Style(accent, ui.LivePose(func() s.Transform {
			return s.Transform{Scale: 1 + 0.08*float32(math.Sin(2*math.Pi*float64(pulse.Get())))}
		}))
		fx.ShinyText(o.Label)
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, secs.Get()) }).Style(rem(0.8), muted)
	})
}

// elapsed counts whole seconds since then.
func elapsed(since time.Time) *ui.Signal[int64] {
	c, stop := ui.Current(), func() {}
	ui.OnCleanup(func() { stop() })
	var secs *ui.Signal[int64]
	var tick func()
	step := func() int64 {
		took := max(0, c.Now().Sub(since))
		stop = c.After(time.Second-took%time.Second, tick)
		return int64(took / time.Second)
	}
	tick = func() { secs.Set(step()) }
	secs = ui.NewSignal(step())
	return secs
}
