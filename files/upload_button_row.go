package files

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UploadAction is an upload or creation action.
type UploadAction uint8

// Upload row actions.
const (
	UploadNone UploadAction = iota
	UploadFiles
	UploadNewFolder
	UploadNewFile
)

// UploadButtonRowOptions word the buttons and menu.
type UploadButtonRowOptions struct {
	Upload, New, Folder, File string
}

// UploadButtonRow is Upload and a New menu; cue Open.
func UploadButtonRow(onAction func(UploadAction), o UploadButtonRowOptions) ui.Element {
	if onAction == nil {
		panic("files: UploadButtonRow requires non-nil onAction")
	}
	def(&o.Upload, "Upload")
	def(&o.New, "New")
	def(&o.Folder, "New folder")
	def(&o.File, "New file")
	root := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(8)).
		FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(o.Upload + " · " + o.New)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		press(o.Upload, s.Of(s.Gap(6), s.Padding(6, 12)), solidLook, func() {
			sound.Play(sound.Open)
			kit.Log("UploadButtonRow", "upload")
			onAction(UploadFiles)
		}).Group().Children(func() {
			mark("upload", 16, snappy, s.GroupHover(s.Y(-2)))
			ui.Text(o.Upload).Style(bold, whole)
		})
		menu := ui.ButtonBase().Label(o.New).BaseStyle(center, s.Gap(6), s.Padding(6, 10, 6, 12)).Style(plainLook, s.Radius(kit.Radius(1)))
		kit.Press(menu).Children(func() {
			mark("plus", 16)
			ui.Text(o.New).Style(bold, whole)
			mark("chevron-down", 14, s.TextColor(s.Palette.TextMuted))
		}).Menu(func(m *ui.Menu) {
			for _, it := range []struct {
				name   string
				action UploadAction
			}{{o.Folder, UploadNewFolder}, {o.File, UploadNewFile}} {
				m.Item(it.name).OnClick(func() {
					sound.Play(sound.Open)
					kit.Log("UploadButtonRow", "new", "action", int(it.action))
					onAction(it.action)
				})
			}
		})
	})
}
