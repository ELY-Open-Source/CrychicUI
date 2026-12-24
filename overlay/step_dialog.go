package overlay

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DialogStep is one step of a StepDialog.
type DialogStep struct{ ID, Name string }

// StepDialogOptions tune a StepDialog.
type StepDialogOptions struct {
	Back, Next, Done string
	// Count formats the step and total.
	Count string
	// OnChange runs as the user turns to another step.
	OnChange func()
	// OnAction runs with "done".
	OnAction func(id string)
	// OnClose runs as the user closes it before the end.
	OnClose func()
}

// StepDialog pages through steps; page builds the step id.
func StepDialog(title string, steps []DialogStep, step *ui.Signal[string], open *ui.Signal[bool], page func(id string), o StepDialogOptions) {
	bad := fmt.Sprintf("overlay: StepDialog %q needs steps, a step, open and a page", title)
	if title == "" || len(steps) == 0 || step == nil || open == nil || page == nil {
		panic(bad)
	}
	if slices.ContainsFunc(steps, func(p DialogStep) bool { return p.Name == "" }) {
		panic(fmt.Sprintf("overlay: StepDialog %q steps need names", title))
	}
	ids := idsOf(steps, func(p DialogStep) string { return p.ID })
	identified(fmt.Sprintf("overlay: StepDialog %q", title), ids)
	oneOf(bad, ids, step, false)
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Done, "Done")
	def(&o.Count, "Step %d of %d")
	p := turning("StepDialog", ids, step, sound.Tick, o.OnChange)
	moved(open.Get, "StepDialog")
	dialog(open, o.OnClose, title, 440, func() {
		ui.Text(title).Style(bold, s.FontSize(kit.Rem(1.1)))
		ui.Box().BaseStyle(line, s.Gap(4)).Style(filled).Children(func() {
			for i := range steps {
				ui.Box().BaseStyle(s.Height(4)).Style(s.Grow(1), round, snappy, lit(func() bool { return i <= p.index() }))
			}
		})
		ui.Box().BaseStyle(line, s.Gap(8)).Style(filled).Children(func() {
			tiny := s.FontSize(kit.Rem(0.8))
			kit.Numeric(func() string { return fmt.Sprintf(o.Count, p.index()+1, len(steps)) }).Style(tiny, s.TextColor(s.Palette.TextMuted))
			ui.Text(func() string { return steps[p.index()].Name }).ContentTransition(ui.ContentTransition{}).Style(tiny, bold)
		})
		kit.Slide(p.index, func(i int) {
			ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() { page(ids[i]) })
		}).Style(filled)
		ui.Box().BaseStyle(atEnd).Style(filled).Children(func() {
			p.buttons(o.Back, o.Next, func() {
				primary(o.Done, accent, func() {
					open.Set(false)
					sound.Play(sound.Tick)
					kit.Log("StepDialog", "done")
					tell(o.OnAction, "done")
				})
			})
		})
	})
}
