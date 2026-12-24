package agent

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TaskProgressOptions word the step count and the finish.
type TaskProgressOptions struct {
	Format, Finished string
}

// TaskProgress shows the current step and a filling bar.
func TaskProgress(label string, steps []string, current func() int, o TaskProgressOptions) ui.Element {
	bad, n := fmt.Sprintf("agent: TaskProgress %q needs a label, steps and a current step", label), len(steps)
	if label == "" || n == 0 || current == nil {
		panic(bad)
	}
	at := valid(current, func(i int) bool { return i >= 0 && i <= n }, func(int) string { return bad })
	if slices.Contains(steps, "") {
		panic(fmt.Sprintf("agent: TaskProgress %q steps must not be empty", label))
	}
	def(&o.Format, "Step %d of %d")
	def(&o.Finished, "Finished")
	finished := func() bool { return at.Get() == n }
	root := ui.Column().BaseStyle(stackBase).Style(panel, rounded()).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			mark(pick(finished, StepDone, StepRunning))
			ui.Text(label).Style(bold, restLine)
			kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", 100*float64(at.Get())/float64(n)) }).Style(bold, accent)
		})
		feedback.SegmentProgress(label, n, at.Get)
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(func() string {
				if finished() {
					return o.Finished
				}
				return steps[at.Get()]
			}).Style(rem(0.85), restLine).ContentTransition(ui.ContentTransition{})
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, min(at.Get()+1, n), n) }).Style(rem(0.8), muted)
		})
	})
}
