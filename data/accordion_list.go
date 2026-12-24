package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccordionList opens one row's detail at a time.
func AccordionList[V ui.ListValue[string]](label string, titles V, open *ui.Signal[string], detail func(title string)) ui.Element {
	bad := who("AccordionList", label) + " needs titles, an open row or -1, and a detail"
	if label == "" || open == nil || detail == nil {
		panic(bad)
	}
	f := texts("AccordionList", label, bad, titles)
	if len(ui.Untrack(f.all)) == 0 {
		panic(bad)
	}
	one(bad, f, open)
	root := ruledFrame(label)
	return root.Children(func() {
		f.rows(func(title string) {
			on := func() bool { return open.Get() == title }
			ui.Column().Style(filled).Children(func() {
				b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(8), s.Padding(10, 12)).Label(title)).Style(filled, lights).Expanded(on)
				kit.OnClick(b, sound.Toggle, func() {
					to := title
					if open.Peek() == title {
						to = ""
					}
					open.Set(to)
					root.SetChanged()
					kit.Log("AccordionList", "toggled", "index", f.index(title), "open", to != "")
				}).Children(func() {
					ui.Text(title).Style(bold, rest)
					chevron(on)
				})
				ui.Show(on, func() {
					ui.Column().BaseStyle(s.Gap(4), s.Padding(0, 12, 12, 12)).Style(filled, springing).Children(func() { detail(title) })
				})
			})
		})
	})
}
