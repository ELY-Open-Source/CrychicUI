package data

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RowActions is a "…" button opening actions.
func RowActions(label string, actions []Action, act func(id string), open *ui.Signal[bool]) ui.Element {
	actionsValid("RowActions", actions)
	if label == "" || act == nil || open == nil {
		panic("data: RowActions needs a label, a choice and open")
	}
	root := ui.Box().Style(kept)
	return root.Children(func() {
		b := square(label, 32, func() { glyph("ellipsis") }).Tooltip(label).Style(lights, s.When(open, s.Background(s.Palette.SurfaceHover)))
		menu(root, b, "RowActions", label, func() []Action { return actions }, open, func(id string) {
			sound.Play(sound.Select)
			kit.Log("RowActions", "chose", "index", slices.IndexFunc(actions, func(a Action) bool { return a.ID == id }))
			act(id)
		})
	})
}
