package code

import (
	"path"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	fileBase = s.Of(across, s.Gap(10), s.Padding(8, 8, 8, 12))
	fileTile = s.Of(middle, square(32))
	fileText = s.Of(down, s.Gap(2))
	tinted   = s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
)

// FileHeaderOptions add a meta line and name the copy action.
type FileHeaderOptions struct {
	// Meta follows the language, as "128 lines · 4.2 KB".
	Meta string
	Copy string
	// OnCopy runs once the path is on the clipboard.
	OnCopy func()
}

// FileHeader is a path, language and actions bar.
func FileHeader(filePath, lang string, o FileHeaderOptions) ui.Element {
	if filePath == "" || strings.HasSuffix(filePath, "/") {
		panic("code: FileHeader needs a file path")
	}
	def(&o.Copy, "Copy path")
	dir, base := path.Split(filePath)
	root := ui.Row().BaseStyle(fileBase).Style(fill, s.Background(s.Palette.Surface), framed, rounded()).Role(ui.RoleGroup).Label(filePath)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(fileTile).Style(rounded(), tinted).Children(func() { ui.Icon(icon.Must(glyphFor(base))).Style(square(16)) })
		ui.Column().BaseStyle(fileText).Style(grows).Children(func() {
			ui.Row().BaseStyle(flush).Style(fill).Children(func() {
				if dir != "" {
					kit.Muted(dir).Style(mono, single, s.Shrink(1), s.MinWidth(0), font(0.85))
				}
				ui.Text(base).Style(mono, bold, fixed, font(0.85))
			})
			ui.Row().BaseStyle(snippetHead).Children(func() {
				if lang != "" {
					langChip(always(lang))
				}
				if o.Meta != "" {
					kit.Muted(o.Meta).Style(fixed, font(0.75))
				}
			})
		})
		button.CopyButton(o.Copy, filePath, copied(o.OnCopy, func() {
			root.SetChanged()
			kit.Log("FileHeader", "copied", "depth", strings.Count(filePath, "/"))
		}))
	})
}
