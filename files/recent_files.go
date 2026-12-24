package files

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecentFilesOptions word when a file was opened.
type RecentFilesOptions struct {
	FormatDate func(t time.Time) string
	// OnOpen runs on each click, also on the open file.
	OnOpen func(id string)
}

// RecentFiles lists files by when they were opened; cue Tap.
func RecentFiles[V ui.ListValue[FileItem]](label string, list V, opened *ui.Signal[string], o RecentFilesOptions) ui.Element {
	all := follow("RecentFiles", label, "files: RecentFiles needs a label and files", list, fileID, func(now []FileItem) {
		for _, f := range now {
			validFile("RecentFiles", f)
		}
	})
	oneOf(all, opened, fmt.Sprintf("files: RecentFiles %q needs an open index or -1", label))
	if o.FormatDate == nil {
		o.FormatDate = func(t time.Time) string { return t.Format("Jan 2, 15:04") }
	}
	root, stagger := ui.Column().BaseStyle(s.Gap(2)).Style(filled).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label), kit.Stagger()
	return root.Children(func() {
		rows(all, func(id string, now *ui.Memo[FileItem]) {
			name := func() string { return now.Get().Name }
			row := ui.ButtonBase().Label(name).Checked(is(opened, id)).Group().BaseStyle(line, s.Gap(10), s.Padding(6, 8)).Style(rowLook, s.Radius(kit.Radius(1)))
			row.OnClick(func() {
				if opened.Peek() != id {
					opened.Set(id)
					root.SetChanged()
				}
				sound.Play(sound.Tap)
				kit.Log("RecentFiles", "opened", "index", all.Peek().place(id))
				if o.OnOpen != nil {
					o.OnOpen(id)
				}
			})
			stagger(kit.Press(row)).Children(func() {
				fileTile(now.Get, kit.Space(8))
				ui.Column().Style(grown).Children(func() {
					text(name, 0.85, filled, single)
					folderLine(now.Get, 0.75)
				})
				muted(func() string { return o.FormatDate(now.Get().Modified) }, 0.75, whole)
				mark("arrow-up-right", 14, snappy, s.TextColor(s.Palette.TextMuted), s.Opacity(0), s.X(4), s.GroupHover(s.Opacity(1), s.X(0)))
			})
		})
	})
}
