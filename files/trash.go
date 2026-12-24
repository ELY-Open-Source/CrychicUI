package files

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TrashOptions word the trash; Deleted takes the formatted date.
type TrashOptions struct {
	Restore, Empty, Note, Deleted string
	FormatDate                    func(t time.Time) string
}

// Trash lists deleted items to restore; cue Success.
func Trash[V ui.ListValue[FileItem]](label string, items V, onRestore func(id string), o TrashOptions) ui.Element {
	read := kit.List[FileItem](items)
	if label == "" || read == nil {
		panic(fmt.Sprintf("files: Trash %q needs a label and a restore index or -1", label))
	}
	if onRestore == nil {
		panic(fmt.Sprintf("files: Trash %q requires non-nil onRestore", label))
	}
	all := tabled("Trash", label, read, fileID, func(now []FileItem) {
		for _, f := range now {
			validFile("Trash", f)
		}
		unique("Trash", label, now)
	})
	def(&o.Restore, "Restore")
	def(&o.Empty, "Trash is empty")
	def(&o.Note, "Items are deleted forever after 30 days")
	def(&o.Deleted, "Deleted %s")
	if o.FormatDate == nil {
		o.FormatDate = shortDate
	}
	root, stagger := card().Role(ui.RoleList).Label(label), kit.Stagger()
	return root.Children(func() {
		kit.CardHead("trash-2", label, func() {
			kit.Numeric(func() string { return strconv.Itoa(len(all.Get().ids)) }).Style(s.FontSize(kit.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
		})
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).Children(func() {
			ui.Show(func() bool { return len(all.Get().ids) == 0 }, func() { nothing("trash-2", o.Empty, s.Padding(16)) })
			rows(all, func(id string, now *ui.Memo[FileItem]) {
				row := ui.Box().BaseStyle(across, s.Gap(10), s.Padding(6, 8)).Style(filled, rowExit, s.Radius(kit.Radius(1)))
				stagger(row).Children(func() {
					ui.Box().Style(s.Opacity(0.6)).Children(func() { fileTile(now.Get, kit.Space(8)) })
					ui.Column().Style(grown).Children(func() {
						text(func() string { return now.Get().Name }, 0.85, filled, single)
						muted(func() string {
							meta := fmt.Sprintf(o.Deleted, o.FormatDate(now.Get().Modified))
							if now.Get().Path != "" {
								meta += " · " + now.Get().Path
							}
							return meta
						}, 0.75, filled, single)
					})
					restore(func() string { return o.Restore + " " + now.Get().Name }, o.Restore, "rotate-ccw", func() {
						sound.Play(sound.Success)
						kit.Log("Trash", "restored", "index", all.Peek().place(id))
						onRestore(id)
					})
				})
			})
		})
		ui.Box().BaseStyle(across, s.Gap(6), s.Padding(8, 12)).Style(filled, above, s.Background(s.Palette.Surface)).Children(func() {
			mark("info", 12, s.TextColor(s.Palette.TextMuted))
			muted(o.Note, 0.75)
		})
	})
}

// restore is a bordered button that brings an item back.
func restore(name func() string, words, glyph string, run func()) {
	b := ui.ButtonBase().Label(name).Tooltip(words).BaseStyle(center, s.Gap(6), s.Padding(4, 10)).Style(plainLook, s.Radius(kit.Radius(1)))
	kit.Press(b).OnClick(run).Children(func() {
		mark(glyph, 12)
		text(words, 0.8, whole)
	})
}
