package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is one getting-started task; Detail is optional.
type Step struct {
	ID, Title, Detail string
	Done              bool
}

// OnboardingOptions word the card; Count takes done and total.
type OnboardingOptions struct{ Title, Count, Finished string }

// Onboarding is a getting-started checklist; cue Toggle.
func Onboarding(steps *ui.Signal[[]Step], o OnboardingOptions) ui.Element {
	const bad = "account: Onboarding needs steps"
	if steps == nil {
		panic(bad)
	}
	all := listed("Onboarding", steps.Get, func(it Step) string { return it.ID }, func(list []Step) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, it := range list {
			if it.Title == "" {
				panic(fmt.Sprintf("account: Onboarding %q needs a title", it.ID))
			}
		}
	})
	def(&o.Title, "Get started")
	def(&o.Count, "%d of %d done")
	def(&o.Finished, "You're all set")
	total := func() int { return len(all.all.Get()) }
	done := func() int { return all.count(func(it Step) bool { return it.Done }) }
	finished := func() bool { return done() == total() }
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		ui.Column().BaseStyle(s.Gap(10), s.Padding(16, 16, 8, 16)).Style(filled).Children(func() {
			ui.Row().BaseStyle(row, s.Gap(12)).Style(filled).Children(func() {
				tile(always("rocket"), always(s.Palette.Accent), 10)
				lines(func() {
					ui.Text(o.Title).Style(size(1.02), bold, filled)
					kit.Numeric(func() string { return fmt.Sprintf(o.Count, done(), total()) }).Style(size(0.78), muted)
				})
			})
			meter(func() float32 { return float32(done()) / float32(total()) }, pick(finished, s.Palette.Success, s.Palette.Accent))
			ui.Show(finished, func() { note("party-popper", o.Finished, s.Palette.Success) })
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			stagger := kit.Stagger()
			all.each(func(id string, item func() Step) {
				ticked := func() bool { return item().Done }
				b := kit.Press(ui.ButtonBase().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10), s.Padding(8)).
					Role(ui.RoleCheckBox).Label(func() string { return item().Title }).Checked(ticked).Group().Style(filled, rounded(1), plain))
				stagger(b).Children(func() {
					tick(ticked)
					lines(func() {
						ui.Text(func() string { return item().Title }).
							Style(size(0.85), bold, filled, eased, s.When(ticked, muted, s.Strikethrough(true)))
						kit.Muted(func() string { return item().Detail }).Style(size(0.75), filled).
							Hidden(func() bool { return item().Detail == "" })
					})
				}).OnClick(func() {
					i := all.index(id)
					change(steps, i, func(it *Step) { it.Done = !it.Done })
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Onboarding", "toggled", "index", i, "done", ui.Untrack(ticked))
				})
			})
		})
	})
}
