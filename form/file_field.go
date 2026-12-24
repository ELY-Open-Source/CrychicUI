package form

import (
	"path/filepath"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileFieldOptions tune a FileField.
type FileFieldOptions struct {
	// Empty, Browse and Remove are caller copy.
	Empty, Browse, Remove string
}

// FileField takes a dropped file; onBrowse opens the caller's picker.
func FileField(label string, path *ui.Signal[string], onBrowse func(), o FileFieldOptions) ui.Element {
	if label == "" || path == nil {
		panic("form: FileField needs a label and a path")
	}
	needs("FileField", "onBrowse", onBrowse)
	def(&o.Empty, "Drop a file here")
	def(&o.Browse, "Browse")
	def(&o.Remove, "Remove file")
	over, none := ui.NewSignal(false), func() bool { return path.Get() == "" }
	root := ui.Box().BaseStyle(rowBase, s.Padding(12)).Role(ui.RoleGroup).Label(label).OnFileDragOver(over.Set).
		Style(filled, eased, s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.When(over, s.BorderColor(s.Palette.Accent)))
	takes(root, path, "FileField")
	return root.Children(func() {
		ui.Icon(icon.Must("paperclip")).Style(small, s.TextColor(s.Palette.TextMuted))
		ui.Text(func() string {
			if none() {
				return o.Empty
			}
			return filepath.Base(path.Get())
		}).ContentTransition(ui.ContentTransition{}).Style(share, single, s.When(none, s.TextColor(s.Palette.TextMuted)))
		ui.Show(none, func() {}, func() {
			cross(o.Remove, func() {
				path.Set("")
				root.SetChanged()
				kit.Log("FileField", "removed")
			})
		})
		plain(o.Browse, sound.Open, onBrowse)
	})
}
