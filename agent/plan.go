package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlanStep is one step of a Plan.
type PlanStep struct {
	ID, Title, Detail string
	State             StepState
}

// PlanOptions word the done count.
type PlanOptions struct {
	Format string
}

var (
	planBase = s.Of(s.Gap(12), s.Padding(12, 16))
	stepBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12))
	railLook = s.Of(s.Width(2), s.Grow(1), s.Radius(1), s.Background(s.Palette.Border),
		ui.Animate(&ui.Transition{Animation: ui.Smooth, Colors: true}))
)

// Plan shows steps with pending, running and done marks.
func Plan[V ui.ListValue[PlanStep]](label string, steps V, o PlanOptions) ui.Element {
	missing := fmt.Sprintf("agent: Plan %q needs a label and steps", label)
	read := kit.List[PlanStep](steps)
	if label == "" || read == nil {
		panic(missing)
	}
	all := listed(read, func(p PlanStep) string { return p.ID }, fmt.Sprintf("agent: Plan %q", label), func(now []PlanStep) {
		if len(now) == 0 {
			panic(missing)
		}
		for _, p := range now {
			if p.Title == "" || p.State > StepFailed {
				panic(fmt.Sprintf("agent: Plan %q step %q needs a title and a known state, got %d", label, p.Title, p.State))
			}
		}
	})
	def(&o.Format, "%d of %d done")
	done := all.where(func(p PlanStep) bool { return p.State == StepDone })
	root := ui.Column().BaseStyle(planBase).Style(panel, rounded()).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		ui.Row().Style(filled).Children(func() {
			ui.Text(label).Style(bold, restLine)
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, len(done.all.Get()), len(all.all.Get())) }).Style(rem(0.8), muted)
		})
		ui.Column().Style(filled).Children(func() {
			arrive := staggered(kit.From{Y: 6, Fade: 1}, 0, 40*time.Millisecond)
			all.each(func(id string, step func() PlanStep) {
				arrive(planRow(step, func() bool { return all.index(id) < len(all.all.Get())-1 }))
			})
		})
	})
}

// planRow is a step's mark, rail, title and detail.
func planRow(step func() PlanStep, more func() bool) ui.Element {
	is := func(state StepState) func() bool { return func() bool { return step().State == state } }
	title := func() string { return step().Title }
	row := ui.Row().BaseStyle(stepBase).Style(filled).Role(ui.RoleListItem).Label(title)
	return row.Children(func() {
		ui.Column().Style(s.Align(s.Center), kept).Children(func() {
			mark(func() StepState { return step().State })
			ui.Show(more, func() {
				ui.Box().BaseStyle(s.MinHeight(12)).Style(railLook, s.When(is(StepDone), s.Background(s.Palette.Success)))
			})
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(0, 0, 12, 0)).Style(flexible).Children(func() {
			ui.Text(title).Style(s.When(is(StepRunning), bold), s.When(is(StepDone), muted), s.When(is(StepFailed), s.TextColor(s.Palette.Danger)))
			ui.Show(func() bool { return step().Detail != "" }, func() { note(func() string { return step().Detail }, 0.8) })
		})
	})
}
