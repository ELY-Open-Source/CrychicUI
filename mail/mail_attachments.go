package mail

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attachment is one attached file.
type Attachment struct {
	ID, Name string
	Size     int64
}

// MailAttachmentsOptions word the summary line.
type MailAttachmentsOptions struct{ One, Many string }

var (
	fileBase = s.Of(across, s.Width(216), s.Gap(10), s.Padding(8))
	fileFace = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background))
)

// MailAttachments shows attachment cards with sizes.
func MailAttachments[V ui.ListValue[Attachment]](attachments V, o MailAttachmentsOptions) ui.Element {
	const want = "mail: MailAttachments needs attachments"
	read, id := kit.List[Attachment](attachments), func(a Attachment) string { return a.ID }
	if read == nil {
		panic(want)
	}
	def(&o.One, "1 attachment · %s")
	def(&o.Many, "%d attachments · %s")
	list := listed(read, id, func(all []Attachment) {
		if len(all) == 0 {
			panic(want)
		}
		total := int64(0)
		for _, a := range all {
			if a.Name == "" || a.Size < 0 || total > math.MaxInt64-a.Size {
				panic(fmt.Sprintf("mail: MailAttachments has an invalid file %q", a.Name))
			}
			total += a.Size
		}
		unique("MailAttachments", column(all, func(a Attachment) string { return a.Name }))
		kit.Unique(all, id, "mail: MailAttachments")
	})
	return ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup).Children(func() {
		bar(s.Gap(6)).Style(muted).Children(func() {
			glyph("paperclip", 14)
			text(func() string {
				all, total := list.all.Get(), int64(0)
				for _, a := range all {
					total += a.Size
				}
				if len(all) > 1 {
					return fmt.Sprintf(o.Many, len(all), bytes(total))
				}
				return fmt.Sprintf(o.One, bytes(total))
			}, 0.78, kept)
		})
		bar(s.Gap(8), s.Wrap(true)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(_ string, file func() Attachment) {
				box := ui.Box().BaseStyle(fileBase).Style(fileFace, s.Radius(kit.Radius(1)))
				stagger(box).Children(func() {
					ui.DynamicOn(func() fileMark { return fileLook(file().Name) }, func(m fileMark) { tile(m.icon, always(m.ink)) })
					ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
						text(func() string { return file().Name }, 0.8, bold, line)
						quiet(func() string { return bytes(file().Size) }, 0.7)
					})
				})
			})
		})
	})
}

type fileMark struct {
	icon string
	ink  s.Color
}

// fileLook picks an icon and ink from a file's extension.
func fileLook(name string) fileMark {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf", ".doc", ".docx", ".txt", ".md":
		return fileMark{"file-text", s.Palette.Danger}
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		return fileMark{"file-image", s.Palette.Accent}
	case ".zip", ".tar", ".gz", ".7z":
		return fileMark{"file-archive", s.Palette.Warning}
	case ".csv", ".xlsx", ".xls", ".numbers":
		return fileMark{"file-spreadsheet", s.Palette.Success}
	}
	return fileMark{"file", s.Palette.TextMuted}
}
