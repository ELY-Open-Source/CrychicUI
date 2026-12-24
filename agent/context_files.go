package agent

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextFile is one file attached to a prompt.
type ContextFile struct {
	ID, Name string
	Size     int64
}

// ContextFilesOptions tune the file chips.
type ContextFilesOptions struct {
	Remove, Empty string
}

var (
	fileBase = s.Of(across, s.Gap(8), s.Padding(4, 4, 4, 6))
	fileLook = s.Of(bordered, s.MaxWidth(s.Percent(100)), s.Background(s.Palette.Background),
		ui.Animate(&ui.Transition{Animation: ui.Bouncy, Colors: true, Opacity: true, Pose: true, Position: true, Size: true}),
		s.Exit(s.Scale(0.9), s.Opacity(0)))
	dropBase = s.Of(across, s.Justify(s.Center), s.Size(24))
	dropLook = s.Of(kept, pill, muted, s.Hover(s.Background(s.Palette.Danger.Alpha(0.15)), s.TextColor(s.Palette.Danger)))
)

// fileGlyph picks a Lucide icon by extension.
func fileGlyph(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".go", ".js", ".ts", ".py", ".rs", ".json", ".html", ".css":
		return "file-code"
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		return "file-image"
	case ".csv", ".xlsx", ".tsv":
		return "file-spreadsheet"
	}
	return "file-text"
}

// ContextFiles shows attached files as chips with remove.
func ContextFiles(label string, files *ui.Signal[[]ContextFile], o ContextFilesOptions) ui.Element {
	if label == "" || files == nil {
		panic(fmt.Sprintf("agent: ContextFiles %q needs a label and files", label))
	}
	attached := listed(files.Get, func(f ContextFile) string { return f.ID }, fmt.Sprintf("agent: ContextFiles %q", label), func(all []ContextFile) {
		seen := map[string]bool{}
		for _, f := range all {
			if f.Name == "" || f.Size < 0 || seen[f.Name] {
				panic(fmt.Sprintf("agent: ContextFiles %q files need unique names and sizes", label))
			}
			seen[f.Name] = true
		}
	})
	def(&o.Remove, "Remove")
	def(&o.Empty, "No files attached")
	root := ui.Row().BaseStyle(across, s.Wrap(true), s.Gap(6)).Style(filled).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	remove := func(id string) {
		files.Set(slices.DeleteFunc(slices.Clone(files.Peek()), func(f ContextFile) bool { return f.ID == id }))
		root.SetChanged()
		sound.Play(sound.Delete)
		kit.Log("ContextFiles", "removed", "left", len(files.Peek()))
	}
	return root.Children(func() {
		ui.Show(attached.empty, func() {
			empty := ui.Row().BaseStyle(across, s.Gap(8), s.Padding(8, 12)).Style(bordered, rounded())
			kit.Arrive(empty, kit.From{Fade: 1}, 0).Children(func() {
				glyph("paperclip").Style(muted)
				note(o.Empty, 0.85)
			})
		})
		arrive := staggered(kit.From{Scale: 0.8, Fade: 1}, 0, 40*time.Millisecond)
		attached.each(func(id string, file func() ContextFile) {
			arrive(fileChip(file, o.Remove, func() { remove(id) }))
		})
	})
}

// fileChip is a file's icon, name, size and remove button.
func fileChip(file func() ContextFile, word string, remove func()) ui.Element {
	name := func() string { return file().Name }
	return ui.Row().BaseStyle(fileBase).Style(fileLook, rounded()).Children(func() {
		tile(func() string { return fileGlyph(name()) }, always(s.Palette.Accent), 7)
		ui.Column().Style(kept).Children(func() {
			ui.Text(name).BaseStyle(s.MaxWidth(192)).Style(rem(0.85), kept, oneLine)
			typography.Bytes(func() int64 { return file().Size }).Style(rem(0.7), muted)
		})
		b := kit.Press(ui.ButtonBase().BaseStyle(dropBase).Style(dropLook).Tooltip(word).
			Label(func() string { return word + " " + name() }))
		b.OnClick(remove).Children(func() { glyph("x") })
	})
}
