package form

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReviewSection is a titled group of answers to review.
type ReviewSection struct {
	ID, Title string
	Items     []display.KeyValuePair
}

// ReviewStepOptions tune a ReviewStep.
type ReviewStepOptions struct {
	// Edit is the link text; EditFor formats its accessible name.
	Edit, EditFor string
}

// ReviewStep summarizes sections; onEdit takes the ID of one.
func ReviewStep(sections []ReviewSection, onEdit func(id string), o ReviewStepOptions) ui.Element {
	if len(sections) == 0 || onEdit == nil {
		panic("form: ReviewStep needs sections and an edit index")
	}
	kit.Unique(sections, func(p ReviewSection) string { return p.ID }, "form: ReviewStep")
	def(&o.Edit, "Edit")
	def(&o.EditFor, "Edit %s")
	return stack(s.Gap(20)).Children(func() {
		for i, p := range sections {
			stack(s.Gap(8)).Children(func() {
				ui.Row().Style(filled).Children(func() {
					ui.Text(p.Title).Style(s.FontWeight(600), share)
					button.Ghost(o.Edit, func() {
						kit.Log("ReviewStep", "edit", "section", i)
						onEdit(p.ID)
					}).Label(fmt.Sprintf(o.EditFor, p.Title))
				})
				display.DescriptionList(p.Items)
			})
		}
	})
}
