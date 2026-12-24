package files

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PropertiesOptions name the fields; Bytes words the exact size.
type PropertiesOptions struct {
	Size, Type, Modified, Created, Path, Bytes string
	FormatDate                                 func(t time.Time) string
}

// Properties shows a file's size, type, dates and path.
func Properties(item FileItem, path, kind string, created time.Time, o PropertiesOptions) ui.Element {
	validFile("Properties", item)
	if path == "" || kind == "" || created.IsZero() {
		panic(fmt.Sprintf("files: Properties %q needs a path, a type and a creation time", item.Name))
	}
	def(&o.Size, "Size")
	def(&o.Type, "Type")
	def(&o.Modified, "Modified")
	def(&o.Created, "Created")
	def(&o.Path, "Path")
	def(&o.Bytes, "%d bytes")
	if o.FormatDate == nil {
		o.FormatDate = func(t time.Time) string { return t.Format("Jan 2, 2006 at 15:04") }
	}
	root := kit.Arrive(card(), kit.From{Y: 8, Fade: 1}, 0).Role(ui.RoleGroup).Label(item.Name)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12), s.Padding(12)).Style(filled, under).Children(func() {
			fileTile(fixed(item), kit.Space(11))
			ui.Column().BaseStyle(s.Gap(2)).Style(grown).Children(func() {
				ui.Text(item.Name).Style(bold, filled, single)
				muted(kind, 0.8)
			})
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			field := func(name string, value func()) {
				ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(12)).Style(filled).Children(func() {
					muted(name, 0.8, whole).BaseStyle(s.Width(80))
					ui.Column().Style(grown).Children(value)
				})
			}
			field(o.Size, func() {
				ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
					sizeText(fixed(item.Size), 0.85, s.TextColor(s.Palette.Text))
					muted(fmt.Sprintf(o.Bytes, item.Size), 0.75)
				})
			})
			field(o.Type, func() { text(kind, 0.85) })
			field(o.Modified, func() { text(o.FormatDate(item.Modified), 0.85) })
			field(o.Created, func() { text(o.FormatDate(created), 0.85) })
			field(o.Path, func() { text(path, 0.8, mono) })
		})
	})
}
