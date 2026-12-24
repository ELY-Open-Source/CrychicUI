package files

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileSort selects the file list ordering.
type FileSort uint8

// File list orders.
const (
	SortName FileSort = iota
	SortSize
	SortDate
)

// FileListOptions name the columns and word dates.
type FileListOptions struct {
	Name, Size, Date string
	FormatDate       func(t time.Time) string
}

var (
	// rowSlide is kit.Press for rows that also change places.
	rowSlide = s.Of(s.Pressed(s.Scale(0.97)), ui.Animate(&ui.Transition{Animation: ui.Snappy,
		Colors: true, Opacity: true, Pose: true, Position: true}))
	headLook = s.Of(s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Text)), s.Checked(s.TextColor(s.Palette.Text)))
	sizeCol  = s.Width(72)
	dateCol  = s.Width(104)
)

// FileList shows file rows that sort by column; cue Select.
func FileList[V ui.ListValue[FileItem]](label string, list V, selected *ui.Signal[string], sort *ui.Signal[FileSort], o FileListOptions) ui.Element {
	all := filed("FileList", label, list)
	bad := fmt.Sprintf("files: FileList %q needs a selection or -1 and a known sort", label)
	oneOf(all, selected, bad)
	known(sort, SortDate, bad)
	def(&o.Name, "Name")
	def(&o.Size, "Size")
	def(&o.Date, "Modified")
	if o.FormatDate == nil {
		o.FormatDate = shortDate
	}
	root, stagger := card().Role(ui.RoleList).Label(label), kit.Stagger()
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(8), s.Padding(6, 12)).Style(filled, under, s.Background(s.Palette.Surface)).Children(func() {
			sortHead(root, sort, SortName, o.Name, s.Padding(2, 4, 2, 40), grown)
			sortHead(root, sort, SortSize, o.Size, s.Of(s.Padding(2, 4), sizeCol), whole)
			sortHead(root, sort, SortDate, o.Date, s.Of(s.Padding(2, 4), dateCol), whole)
		})
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).FocusGroup(ui.Vertical).Children(func() {
			ui.For(func() []string { return sorted(all.Get(), sort.Get()) }, same, func(id string) {
				now, on := find(all, id), is(selected, id)
				name := func() string { return now.Get().Name }
				row := ui.ButtonBase().Label(name).Checked(on).BaseStyle(line, s.Gap(8), s.Padding(5, 8)).
					Style(rowLook, rowSlide, s.Radius(kit.Radius(1)))
				pick(root, row, selected, id, sound.Select, func() { kit.Log("FileList", "selected", "index", all.Peek().place(id)) })
				stagger(row).Children(func() {
					fileTile(now.Get, kit.Space(7))
					text(name, 0.85, grown, single, s.When(on, bold))
					ui.Box().BaseStyle(sizeCol).Style(whole).Children(func() {
						ui.Show(func() bool { return now.Get().Dir }, func() { muted("—", 0.8) }, func() {
							sizeText(func() int64 { return now.Get().Size }, 0.8)
						})
					})
					muted(func() string { return o.FormatDate(now.Get().Modified) }, 0.8, whole, single).BaseStyle(dateCol)
				})
			})
		})
	})
}

// sortHead is a column title that sorts by its column.
func sortHead(root ui.Element, sort *ui.Signal[FileSort], by FileSort, name string, base, look s.Attr) {
	on := is(sort, by)
	b := kit.Press(ui.ButtonBase().Label(name).Checked(on).BaseStyle(across, s.Gap(4), base).Style(headLook, look, s.Radius(kit.Radius(1))))
	pick(root, b, sort, by, sound.Select, func() { kit.Log("FileList", "sorted", "sort", int(by)) }).Children(func() {
		text(name, 0.75, bold, whole)
		ui.Icon(icon.Must("arrow-down")).Style(s.Size(12), snappy, s.Opacity(func() float32 { return unit(on()) }))
	})
}

// sorted is the IDs in order, folders first.
func sorted(t table[FileItem], by FileSort) []string {
	ids := slices.Clone(t.ids)
	slices.SortStableFunc(ids, func(a, b string) int {
		fa, fb := t.at[a], t.at[b]
		if fa.Dir != fb.Dir {
			return cmp.Compare(unit(fb.Dir), unit(fa.Dir))
		}
		switch by {
		case SortSize:
			return cmp.Compare(fa.Size, fb.Size)
		case SortDate:
			return fa.Modified.Compare(fb.Modified)
		}
		return cmp.Compare(fa.Name, fb.Name)
	})
	return ids
}
