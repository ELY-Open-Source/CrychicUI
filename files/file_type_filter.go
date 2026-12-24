package files

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypeCount is one file type, a sample name and count.
type TypeCount struct {
	// ID stays the same for the life of a type.
	ID, Kind string
	// Sample names a file of the kind, choosing the icon.
	Sample string
	Count  int
}

// FileTypeFilter toggles one type chip with its count; cue Toggle.
func FileTypeFilter[V ui.ListValue[TypeCount]](label string, types V, selected *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("files: FileTypeFilter %q needs types and a selection or -1", label)
	all := follow("FileTypeFilter", label, bad, types, func(it TypeCount) string { return it.ID }, func(now []TypeCount) {
		seen := map[string]bool{}
		for _, it := range now {
			if it.Kind == "" || seen[it.Kind] || it.Count < 0 {
				panic(fmt.Sprintf("files: FileTypeFilter %q needs unique kinds and counts not below zero", label))
			}
			seen[it.Kind] = true
		}
	})
	oneOf(all, selected, bad)
	root, stagger := ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(6)).Style(filled).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label), kit.Stagger()
	return root.Children(func() {
		rows(all, func(id string, now *ui.Memo[TypeCount]) {
			on := is(selected, id)
			sample := func() FileItem { return FileItem{Name: now.Get().Sample} }
			ink := func() s.Color { return kindInk(sample()) }
			kind := func() string { return now.Get().Kind }
			count := func() string { return strconv.Itoa(now.Get().Count) }
			b := ui.ButtonBase().Label(func() string { return kind() + " " + count() }).Tooltip(kind).Checked(on).
				BaseStyle(line, s.Gap(6), s.Padding(4, 6, 4, 8)).Style(tagLook, chosenInk(on, ink, 0.16))
			b.OnClick(func() {
				next := id
				if selected.Peek() == id {
					next = ""
				}
				selected.Set(next)
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("FileTypeFilter", "selected", "index", all.Peek().place(next))
			})
			stagger(kit.Press(b)).Children(func() {
				swap(func() string { return itemGlyph(sample()) }, 14, s.TextColor(ink))
				text(kind, 0.8, bold, whole, single).BaseStyle(s.MaxWidth(160))
				kit.Numeric(count).BaseStyle(s.Padding(0, 6)).
					Style(s.FontSize(kit.Rem(0.7)), bold, whole, round, s.TextColor(s.Palette.TextMuted), s.Background(s.Palette.Surface))
			})
		})
	})
}
