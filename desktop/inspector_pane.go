package desktop

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InspectorRow is a labeled value; its ID lasts.
type InspectorRow struct{ ID, Label, Value string }

// InspectorSection is a titled group of rows; its ID lasts.
type InspectorSection struct {
	ID, Title string
	Rows      []InspectorRow
}

func inspectorRowID(r InspectorRow) string { return r.ID }

func sectionID(v InspectorSection) string { return v.ID }

var (
	inspectorLook = s.Of(filled, bar, s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border))
	sectionBase   = s.Of(middle, s.Padding(8, 12))
	valuesBase    = s.Of(s.Gap(6), s.Padding(0, 12, 12, 12))
	valueBase     = s.Padding(2, 6)
)

// InspectorPane is folding sections of values; folds report; cue Toggle.
func InspectorPane[V ui.ListValue[InspectorSection]](sections V) ui.Element {
	read := listed("InspectorPane", "sections", sections, func(all []InspectorSection) {
		for _, v := range all {
			if len(v.Rows) == 0 {
				panic(fmt.Sprintf("desktop: InspectorPane section %q needs rows", v.Title))
			}
			unique("InspectorPane", column(v.Rows, func(r InspectorRow) string { return r.Label }))
			unique("InspectorPane", column(v.Rows, inspectorRowID))
		}
		unique("InspectorPane", column(all, func(v InspectorSection) string { return v.Title }))
		unique("InspectorPane", column(all, sectionID))
		if len(all) == 0 {
			panic("desktop: InspectorPane needs sections")
		}
	})
	root := ui.Column().Style(inspectorLook).Role(ui.RoleGroup)
	kit.Arrive(root, kit.From{X: 12, Fade: 1}, 0)
	closed := ui.NewSet[string]()
	return root.Children(func() {
		each(read, sectionID, func(id string, section func() InspectorSection) {
			shown := func() bool { return !closed.Has(id) }
			title := func() string { return section().Title }
			ui.Column().Style(filled, under).Children(func() {
				ui.ButtonBase().BaseStyle(sectionBase).Label(title).Expanded(shown).
					Style(filled, eased, hovers(s.Palette.Border, 0.4)).OnClick(func() {
					closed.Toggle(id)
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("InspectorPane", "section", "open", !closed.PeekHas(id))
				}).Children(func() {
					ui.Row().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
						glyph("chevron-right", 12).Style(muted, eased, s.When(shown, s.Rotate(90)))
						ui.Text(title).Style(rem(0.74), bold, restLine)
						kit.Muted(func() string { return strconv.Itoa(len(section().Rows)) }).Style(rem(0.68), kept)
					})
				})
				layout.Collapse(shown, func() { inspectorValues(func() []InspectorRow { return section().Rows }) })
			})
		})
	})
}

func inspectorValues(rows func() []InspectorRow) {
	ui.Column().BaseStyle(valuesBase).Style(filled).Children(func() {
		each(rows, inspectorRowID, func(_ string, row func() InspectorRow) {
			ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				kit.Muted(func() string { return row().Label }).BaseStyle(s.Width(88)).Style(rem(0.74), hugging)
				ui.Text(func() string { return row().Value }).BaseStyle(valueBase).
					Style(mono, rem(0.74), restLine, rounded(0.5), paper, edged)
			})
		})
	})
}
