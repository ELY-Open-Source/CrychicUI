package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileGridOptions word a folder's tile.
type FileGridOptions struct {
	Folder string
}

var (
	gridBase = s.Of(s.Gap(8))
	gridLook = s.Of(filled, s.Columns(s.Repeat(3, s.Fr(1))))
)

// FileGrid shows files as selectable icon tiles; cue Select.
func FileGrid[V ui.ListValue[FileItem]](label string, list V, selected *ui.Signal[string], o FileGridOptions) ui.Element {
	all := filed("FileGrid", label, list)
	oneOf(all, selected, fmt.Sprintf("files: FileGrid %q needs a selection or -1", label))
	def(&o.Folder, "Folder")
	root, stagger := ui.Box().BaseStyle(gridBase).Style(gridLook).FocusGroup(ui.Horizontal).Role(ui.RoleList).Label(label), kit.Stagger()
	return root.Children(func() {
		rows(all, func(id string, now *ui.Memo[FileItem]) {
			name := func() string { return now.Get().Name }
			tile := ui.ButtonBase().Label(name).Checked(is(selected, id)).
				BaseStyle(middle, whole, s.Gap(8), s.Padding(12, 8)).Style(boxLook, s.MinWidth(0), s.Radius(kit.Radius(1)))
			pick(root, tile, selected, id, sound.Select, func() { kit.Log("FileGrid", "selected", "index", all.Peek().place(id)) })
			stagger(kit.Lift(kit.Press(tile))).Children(func() {
				fileTile(now.Get, kit.Space(12))
				text(name, 0.8, bold, filled, single, s.TextAlign(s.Center))
				ui.Show(func() bool { return now.Get().Dir }, func() { muted(o.Folder, 0.7) }, func() {
					sizeText(func() int64 { return now.Get().Size }, 0.7)
				})
			})
		})
	})
}
