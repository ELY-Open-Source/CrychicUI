package files

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileAction identifies a chosen file menu action.
type FileAction uint8

// File menu actions.
const (
	FileActionNone FileAction = iota
	FileActionOpen
	FileActionRename
	FileActionDelete
)

// FileCardOptions word the menu and dates.
type FileCardOptions struct {
	Menu, Open, Rename, Delete string
	FormatDate                 func(t time.Time) string
}

var quietLook = s.Of(round, s.Hover(s.Background(s.Palette.SurfaceHover)))

// FileCard shows a preview band, details and menu; it lifts.
func FileCard(item FileItem, onAction func(FileAction), o FileCardOptions) ui.Element {
	validFile("FileCard", item)
	if onAction == nil {
		panic(fmt.Sprintf("files: FileCard %q requires non-nil onAction", item.Name))
	}
	def(&o.Menu, "File actions")
	def(&o.Open, "Open")
	def(&o.Rename, "Rename")
	def(&o.Delete, "Delete")
	if o.FormatDate == nil {
		o.FormatDate = shortDate
	}
	root := kit.Lift(card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(item.Name))
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		ui.Column().BaseStyle(middle, s.Height(96)).Style(filled, s.Background(kindInk(item).Alpha(0.08))).Children(func() {
			fileTile(fixed(item), kit.Space(14))
		})
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(10, 8, 10, 12)).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Gap(2)).Style(grown).Children(func() {
				text(item.Name, 0.85, bold, filled, single)
				ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
					sizeText(fixed(item.Size), 0.75)
					between(0.75)
					muted(o.FormatDate(item.Modified), 0.75, whole)
				})
			})
			menu := kit.Press(ui.ButtonBase().Label(o.Menu).Tooltip(o.Menu).BaseStyle(center, s.Size(28, 28)).Style(quietLook))
			menu.Children(func() { mark("ellipsis", 16) }).Menu(func(m *ui.Menu) {
				for _, it := range []struct {
					name   string
					action FileAction
				}{{o.Open, FileActionOpen}, {o.Rename, FileActionRename}, {o.Delete, FileActionDelete}} {
					m.Item(it.name).OnClick(func() {
						sound.Play(sound.Tap)
						kit.Log("FileCard", "menu", "action", int(it.action))
						onAction(it.action)
					})
				}
			})
		})
	})
}
