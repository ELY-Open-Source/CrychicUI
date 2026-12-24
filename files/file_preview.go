package files

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilePreviewOptions size the preview and word its parts.
type FilePreviewOptions struct {
	Height float32
	// FileType words a type, "%s" taking the extension.
	Empty, FileType, Folder, Modified string
	FormatDate                        func(t time.Time) string
}

// FilePreview shows text, an image or details by file type.
func FilePreview(label string, item FileItem, content string, img *ui.Bitmap, o FilePreviewOptions) ui.Element {
	validFile("FilePreview", item)
	if label == "" {
		panic("files: FilePreview needs a label")
	}
	kind := itemGlyph(item)
	if kind == "image" && img == nil {
		panic(fmt.Sprintf("files: FilePreview %q needs image data for %q", label, item.Name))
	}
	def(&o.Empty, "Empty file")
	def(&o.FileType, "%s file")
	def(&o.Folder, "Folder")
	def(&o.Modified, "Modified")
	if o.FormatDate == nil {
		o.FormatDate = shortDate
	}
	height := tileSide("FilePreview", o.Height, kit.Space(56))
	typeName := o.Folder
	if !item.Dir {
		typeName = fmt.Sprintf(o.FileType, strings.ToUpper(strings.TrimPrefix(filepath.Ext(item.Name), ".")))
	}
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	return kit.Arrive(root, kit.From{Fade: 1, Scale: 0.98}, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10), s.Padding(10, 12)).Style(filled, under).Children(func() {
			fileTile(fixed(item), kit.Space(8))
			ui.Column().Style(grown).Children(func() {
				text(item.Name, 0.9, bold, filled, single)
				ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
					muted(typeName, 0.75, whole)
					if !item.Dir {
						between(0.75)
						sizeText(fixed(item.Size), 0.75)
					}
				})
			})
		})
		ui.Column().Style(filled, s.Height(height), s.Background(s.Palette.Surface), s.Overflow(s.Clip)).Children(func() {
			switch {
			case kind == "image":
				ui.Image(img).Fit(ui.Contain).Label(item.Name).Style(s.Size(s.Fill))
			case (kind == "file-text" || kind == "file-code") && content == "":
				kit.Muted(o.Empty).BaseStyle(s.Padding(12))
			case kind == "file-text" || kind == "file-code":
				ui.ScrollView().BaseStyle(s.Overflow(s.Scroll), s.Padding(8, 0)).Style(s.Size(s.Fill), s.Radius(kit.Radius(1))).
					Focusable().FocusRingOffset(-2).Label(item.Name).Children(func() { previewLines(content) })
			default:
				ui.Column().BaseStyle(middle, s.Gap(8)).Style(s.Size(s.Fill)).Children(func() {
					fileTile(fixed(item), kit.Space(16))
					ui.Text(item.Name).Style(bold)
					muted(typeName, 0.8)
					muted(o.Modified+" "+o.FormatDate(item.Modified), 0.8)
				})
			}
		})
	})
}

// previewLines shows text lines numbered in a quiet gutter.
func previewLines(content string) {
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	digits := float32(len(strconv.Itoa(len(lines))))
	for i, words := range lines {
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.NoShrink(true), s.Gap(12), s.Padding(0, 12)).Style(filled).Children(func() {
			text(strconv.Itoa(i+1), 0.75, mono, whole, s.TextColor(s.Palette.TextMuted.Alpha(0.7)), s.TextAlign(s.End)).
				BaseStyle(s.Width(8 * digits))
			text(strings.ReplaceAll(words, "\t", "    "), 0.8, mono, s.LineHeight(1.6), grown)
		})
	}
}
