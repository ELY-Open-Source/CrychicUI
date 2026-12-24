package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Export is a format name and the text it copies.
type Export struct{ ID, Name, Data string }

// ExportMenu opens formats; choosing one copies its data.
func ExportMenu[V ui.ListValue[Export]](label string, exports V, copied func(id string), open *ui.Signal[bool]) ui.Element {
	name := who("ExportMenu", label)
	bad := name + " needs exports, a choice or -1, and open"
	if label == "" || copied == nil || open == nil {
		panic(bad)
	}
	f := some(name, bad, exports, func(e Export) string { return e.ID }, func(all []Export) {
		unique("ExportMenu", label, all, func(e Export) string { return e.Name })
	})
	c := ui.Current()
	root := ui.Box().Style(kept)
	return root.Children(func() {
		b := labeled(label, "download").Style(edge, s.When(open, s.Background(s.Palette.SurfaceHover)))
		menu(root, b, "ExportMenu", label, func() []Action {
			var actions []Action
			for _, e := range f.all() {
				actions = append(actions, Action{e.ID, e.Name, "copy"})
			}
			return actions
		}, open, func(id string) {
			at := f.index(id)
			text := ui.Untrack(f.all)[at].Data
			c.WriteClipboard(text)
			sound.Play(sound.Pop)
			kit.Log("ExportMenu", "copied", "index", at, "bytes", len(text))
			copied(id)
		})
	})
}
