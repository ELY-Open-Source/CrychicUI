package form

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WizardOptions tune a Wizard.
type WizardOptions struct {
	// Back, Next and Finish are button copy.
	Back, Next, Finish string
}

// Wizard pages through steps with Back and Next; pages slide.
func Wizard(steps []Step, current *ui.Signal[string], page func(id string), onFinish func(), o WizardOptions) ui.Element {
	if current == nil || page == nil {
		panic("form: Wizard needs a current step and pages")
	}
	needs("Wizard", "onFinish", onFinish)
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Finish, "Finish")
	root, at := stack(s.Gap(20)), func() int { return place(steps, current.Get()) }
	last := func() bool { return at() == len(steps)-1 }
	move := func(to int) {
		current.Set(steps[to].ID)
		root.SetChanged()
		kit.Log("Wizard", "step", "index", to)
	}
	return root.Children(func() {
		StepHeader(steps, current)
		kit.Slide(at, func(i int) { stack(s.Gap(12)).Children(func() { page(steps[i].ID) }) }).Style(filled)
		ui.Box().BaseStyle(rowBase, s.Justify(s.End)).Style(filled).Children(func() {
			var back, ahead ui.Element
			first := func() bool { return at() == 0 }
			back = button.Ghost(o.Back, func() {
				move(ui.Untrack(at) - 1)
				handOn(back, ahead, func() bool { return !first() })
			}).Disabled(first)
			ahead = primary(func() string {
				if last() {
					return o.Finish
				}
				return o.Next
			}).OnClick(func() {
				if ui.Untrack(last) {
					sound.Play(sound.Success)
					kit.Log("Wizard", "finish", "steps", len(steps))
					onFinish()
					return
				}
				sound.Play(sound.Tap)
				move(ui.Untrack(at) + 1)
			})
		})
	})
}
