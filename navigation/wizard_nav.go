package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WizardNavOptions tune a WizardNav.
type WizardNavOptions struct {
	Back, Next, Finish string
	// OnFinish runs as the user presses Finish.
	OnFinish func()
}

var (
	wizardBase = s.Of(across, s.Gap(16))
	wizardDots = s.Of(center, s.Gap(6))
)

// WizardNav is back, step dots and next or finish.
func WizardNav(label string, step *ui.Signal[int], n int, o WizardNavOptions) ui.Element {
	bad := fmt.Sprintf("navigation: WizardNav %q needs two steps and a current one", label)
	if label == "" || n < 2 || step == nil {
		panic(bad)
	}
	needs(func() bool { return valid(step.Get(), n) }, bad)
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Finish, "Finish")
	root := ui.Row().BaseStyle(wizardBase).Style(fill).Label(label)
	move := func(by int) func() {
		return func() {
			step.Set(step.Peek() + by)
			root.SetChanged()
			kit.Log("WizardNav", "moved", "step", step.Peek())
		}
	}
	return root.Children(func() {
		button.Ghost(o.Back, move(-1)).Disabled(func() bool { return step.Get() == 0 })
		ui.Row().BaseStyle(wizardDots).Style(s.Grow(1)).Children(func() {
			for i := range n {
				pip(func() bool { return step.Get() == i })
			}
		})
		ui.Show(func() bool { return step.Get() == n-1 }, func() {
			button.Solid(o.Finish, func() {
				kit.Log("WizardNav", "finished")
				if o.OnFinish != nil {
					o.OnFinish()
				}
			})
		}, func() { button.Solid(o.Next, move(1)) })
	})
}
