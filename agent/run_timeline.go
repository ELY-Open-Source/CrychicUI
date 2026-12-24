package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RunStep is one step of a RunTimeline.
type RunStep struct {
	ID, Name string
	Duration time.Duration
	State    StepState
}

// RunTimelineOptions word the summary.
type RunTimelineOptions struct {
	Format string
}

// RunTimeline shows steps of a run as growing waterfall bars.
func RunTimeline[V ui.ListValue[RunStep]](label string, steps V, o RunTimelineOptions) ui.Element {
	missing := fmt.Sprintf("agent: RunTimeline %q needs a label and steps", label)
	read := kit.List[RunStep](steps)
	if label == "" || read == nil {
		panic(missing)
	}
	run := listed(read, func(r RunStep) string { return r.ID }, fmt.Sprintf("agent: RunTimeline %q", label), func(all []RunStep) {
		if len(all) == 0 {
			panic(missing)
		}
		for _, r := range all {
			if r.Name == "" || r.Duration < 0 || r.State > StepFailed {
				panic(fmt.Sprintf("agent: RunTimeline %q step %q needs a name, a duration and a known state", label, r.Name))
			}
		}
		if lasted(all) <= 0 {
			panic(fmt.Sprintf("agent: RunTimeline %q needs a positive total", label))
		}
	})
	def(&o.Format, "%d steps · %s")
	root := ui.Column().BaseStyle(stackBase).Style(panel, rounded()).Role(ui.RoleList).Label(label)
	g := growing(600 * time.Millisecond)
	return root.Children(func() {
		ui.Row().Style(filled).Children(func() {
			ui.Text(label).Style(bold, restLine)
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, len(run.all.Get()), clock(lasted(run.all.Get()))) }).Style(rem(0.8), muted)
		})
		arrive := staggered(kit.From{X: -8, Fade: 1}, 0, 50*time.Millisecond)
		run.each(func(id string, step func() RunStep) {
			var from float32 // kept while the row leaves
			start := func() float32 {
				if i, all := run.index(id), run.all.Get(); i >= 0 {
					from = float32(lasted(all[:i])) / float32(lasted(all))
				}
				return from
			}
			span := func() float32 { return float32(step().Duration) / float32(lasted(run.all.Get())) }
			arrive(runRow(step, start, span, g))
		})
	})
}

// lasted adds up the steps' durations.
func lasted(steps []RunStep) (total time.Duration) {
	for _, r := range steps {
		total += r.Duration
	}
	return total
}

// runRow is a step's mark, name, bar and time.
func runRow(step func() RunStep, start, span func() float32, g *ui.Animated) ui.Element {
	name := func() string { return step().Name }
	row := ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Role(ui.RoleListItem).Label(name)
	return row.Children(func() {
		mark(func() StepState { return step().State })
		ui.Text(name).BaseStyle(s.Width(104)).Style(rem(0.85), kept, oneLine)
		x, w := ui.AnimateTo(start, ui.Smooth), ui.AnimateTo(span, ui.Smooth)
		ink := ui.AnimateColorTo(func() s.Color {
			switch step().State {
			case StepDone:
				return s.Palette.Success
			case StepFailed:
				return s.Palette.Danger
			case StepPending:
				return s.Palette.TextMuted
			}
			return s.Palette.Accent
		}, ui.Snappy)
		track := ui.Box().BaseStyle(laneBase).Style(laneLook)
		repaint(track, func() {
			g.Get()
			x.Get()
			w.Get()
			ink.Get()
		})
		track.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			if at := w.Peek() * g.Peek(); at > 0 {
				p.Fill(ui.Rect{X: r.X + r.W*x.Peek(), Y: r.Y, W: max(r.H, r.W*at), H: r.H}, ink.Peek(), 999)
			}
		}))
		kit.Numeric(func() string { return clock(step().Duration) }).BaseStyle(s.Width(36)).Style(rem(0.8), muted, kept)
	})
}
