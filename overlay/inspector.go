package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Prop is one named value an Inspector lists.
type Prop struct{ ID, Name, Value string }

// InspectorOptions tune an Inspector.
type InspectorOptions struct {
	// Close names the close button.
	Close string
}

// Inspector is a right panel of properties; it slides in.
func Inspector[V ui.ListValue[Prop]](title string, props V, open *ui.Signal[bool], o InspectorOptions) ui.Element {
	name := fmt.Sprintf("overlay: Inspector %q", title)
	if title == "" || open == nil {
		panic(name + " needs open")
	}
	def(&o.Close, "Close")
	read, id := kit.List[Prop](props), func(p Prop) string { return p.ID }
	list := ui.NewMemoFunc(func() []Prop {
		if read == nil {
			return nil
		}
		all := read()
		for _, p := range all {
			if p.Name == "" {
				panic(name + " props need names")
			}
		}
		identified(name, idsOf(all, id))
		return all
	}, nil)
	// It checks props while closed too.
	ui.Effect(func() { list.Get() })
	moved(open.Get, "Inspector", sound.Open)
	from := fromEnd(288)
	root := ui.Box()
	return root.Children(func() {
		shut := closer(open, func() { root.SetChanged() })
		ui.Show(open, func() {
			ui.Overlay(func() {
				panel := ui.Column().BaseStyle(s.Width(288), s.Padding(16), s.Gap(12)).
					Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetEnd(0), paper, edged)
				panel.Role(ui.RoleDialog).Label(title).OverlayShortcut(0, ui.KeyEscape, shut)
				enter(panel)
				kit.Arrive(panel, from(), 0).Children(func() {
					heading(title, o.Close, shut)
					ui.For(list, id, func(p Prop) {
						ui.Box().BaseStyle(line, s.Gap(12), s.Padding(6, 0)).Style(filled).Children(func() {
							kit.Muted(p.Name).BaseStyle(s.Width(96), s.NoShrink(true))
							ui.Text(p.Value).Style(growing)
						})
					})
				})
			})
		})
	})
}
