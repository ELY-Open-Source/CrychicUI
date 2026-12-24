package code

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// DiffViewOptions tune a DiffView.
type DiffViewOptions struct {
	// Height of the viewer; zero gives the default.
	Height float32
	// Name is the file compared.
	Name           string
	Split, Unified string
}

// DiffView is MyGo's diff viewer under a file bar.
func DiffView(st *editor.DiffState, split *ui.Signal[bool], o DiffViewOptions) ui.Element {
	if st == nil || split == nil {
		panic("code: DiffView needs a state and a layout flag")
	}
	height := size("DiffView", o.Height, 80)
	def(&o.Name, "Changes")
	def(&o.Split, "Split")
	def(&o.Unified, "Unified")
	lay := func(on bool) {
		st.Layout = editor.DiffUnified
		if on {
			st.Layout = editor.DiffSplit
		}
	}
	lay(split.Peek())
	root := ui.Column().Style(editorCard, rounded(), s.Height(height)).Role(ui.RoleGroup).Label(o.Name)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		codeHeader(o.Name, "", func() {
			kit.Numeric(func() string { added, _ := st.Stats(); return "+" + strconv.Itoa(added) }).
				Style(bold, s.TextColor(s.Palette.Success), font(0.75))
			kit.Numeric(func() string { _, deleted := st.Stats(); return "−" + strconv.Itoa(deleted) }).
				Style(bold, s.TextColor(s.Palette.Danger), font(0.75))
			pair(o.Split, o.Unified, "columns-2", "rows-2", split.Get, func(to bool) {
				if split.Peek() == to {
					return
				}
				split.Set(to)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("DiffView", "layout", map[bool]string{true: "split", false: "unified"}[to])
			})
		})
		editor.DiffView(st).Style(fill, s.Grow(1), s.MinHeight(0))
		ui.Watch(split.Get, func(on, _ bool) {
			lay(on)
			st.Refresh()
		})
	})
}
