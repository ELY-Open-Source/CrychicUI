package agent

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SearchStep is one phase of a SearchSteps list.
type SearchStep struct {
	ID, Label, Detail string
	Count             int
	State             StepState
}

var (
	phaseBase = s.Of(across, s.Gap(6), s.Padding(4, 10, 4, 6))
	phaseLook = s.Of(pill, s.Background(s.Palette.Surface), snappy)
)

// SearchSteps shows search phases; the running one spins.
func SearchSteps[V ui.ListValue[SearchStep]](label string, steps V) ui.Element {
	missing := fmt.Sprintf("agent: SearchSteps %q needs a label and steps", label)
	read := kit.List[SearchStep](steps)
	if label == "" || read == nil {
		panic(missing)
	}
	phases := listed(read, func(p SearchStep) string { return p.ID }, fmt.Sprintf("agent: SearchSteps %q", label), func(all []SearchStep) {
		if len(all) == 0 {
			panic(missing)
		}
		seen := map[string]bool{}
		for _, p := range all {
			if p.Label == "" || seen[p.Label] || p.Count < 0 || p.State > StepFailed {
				panic(fmt.Sprintf("agent: SearchSteps %q step %q needs a unique label, a count and a known state", label, p.Label))
			}
			seen[p.Label] = true
		}
	})
	root := ui.Row().BaseStyle(across, s.Wrap(true), s.Gap(6)).Style(filled).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		arrive := staggered(kit.From{X: -8, Fade: 1}, 0, 60*time.Millisecond)
		phases.each(func(id string, step func() SearchStep) {
			ui.Row().BaseStyle(across, s.Gap(6)).Children(func() {
				ui.Show(func() bool { return phases.index(id) > 0 }, func() {
					ui.Box().BaseStyle(s.Width(16)).Style(s.Height(1), s.Background(s.Palette.Border))
				})
				arrive(searchStep(step))
			})
		})
	})
}

// searchStep is one phase's pill.
func searchStep(step func() SearchStep) ui.Element {
	on, label := func() bool { return step().State == StepRunning }, func() string { return step().Label }
	root := ui.Row().BaseStyle(phaseBase).Style(phaseLook, s.When(on, tinted)).Role(ui.RoleListItem).Label(label)
	return root.Children(func() {
		mark(func() StepState { return step().State })
		ui.Text(label).Style(rem(0.85), kept, s.When(func() bool { return !on() }, muted))
		ui.Show(func() bool { return step().Count > 0 }, func() {
			kit.Numeric(func() string { return strconv.Itoa(step().Count) }).BaseStyle(countBase).Style(countLook, rem(0.7))
		})
		ui.Show(func() bool { return step().Detail != "" }, func() { note(func() string { return step().Detail }, 0.75).Style(kept) })
	})
}
