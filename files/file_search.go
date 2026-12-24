package files

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileSearchOptions word the search.
type FileSearchOptions struct {
	Placeholder, Empty, All string
}

var kindLook = s.Of(round, s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))

// FileSearch filters files by name and type; cue Select.
func FileSearch[V ui.ListValue[FileItem]](label string, list V, query, kind, selected *ui.Signal[string], o FileSearchOptions) ui.Element {
	all := filed("FileSearch", label, list)
	bad := fmt.Sprintf("files: FileSearch %q needs bound search values", label)
	if query == nil || kind == nil {
		panic(bad)
	}
	oneOf(all, selected, bad)
	def(&o.Placeholder, "Search files")
	def(&o.Empty, "No files match")
	def(&o.All, "All")
	kinds := ui.NewMemoFunc(func() tally { return tallied(all.Get()) }, nil)
	wanted := func() string { return strings.TrimSpace(query.Get()) }
	hits := ui.NewMemoFunc(func() []string { return matching(all.Get(), wanted(), kind.Get()) }, nil)
	root, stagger := card().Role(ui.RoleGroup).Label(label), kit.Stagger()
	return root.Children(func() {
		ui.Column().BaseStyle(s.Gap(8), s.Padding(8)).Style(filled, under).Children(func() {
			input.SearchInput(query, input.SearchInputOptions{Placeholder: o.Placeholder}).Style(filled).OnChange(func() { root.SetChanged() })
			ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(6)).Style(filled).Children(func() {
				ui.For(func() []string { return kinds.Get().names }, same, func(k string) {
					name := k
					if k == "" {
						name = o.All
					}
					chip := kit.Press(ui.ButtonBase().Label(name).Checked(is(kind, k)).BaseStyle(line, s.Gap(6), s.Padding(3, 10)).Style(kindLook))
					pick(root, chip, kind, k, sound.Select, func() { kit.Log("FileSearch", "filter", "kind", k) }).Children(func() {
						text(name, 0.75, bold, whole, single).BaseStyle(s.MaxWidth(144))
						kit.Numeric(func() string { return strconv.Itoa(kinds.Get().count[k]) }).Style(s.FontSize(kit.Rem(0.7)), whole, s.Opacity(0.7))
					})
				})
			})
		})
		ui.Column().BaseStyle(s.Padding(4)).Style(filled).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label).Children(func() {
			ui.For(hits, same, func(id string) {
				now := find(all, id)
				name := func() string { return now.Get().Name }
				row := ui.ButtonBase().Label(name).Checked(is(selected, id)).BaseStyle(line, s.Gap(10), s.Padding(5, 8)).Style(rowLook, s.Radius(kit.Radius(1)))
				pick(root, row, selected, id, sound.Select, func() { kit.Log("FileSearch", "selected", "index", all.Peek().place(id)) })
				stagger(kit.Press(row)).Children(func() {
					fileTile(now.Get, kit.Space(7))
					ui.Column().Style(grown).Children(func() {
						ui.Spans(func() []ui.Span {
							lo, hi := kit.IndexFold(name(), wanted())
							return kit.Marked(name(), lo, hi)
						}).Style(s.FontSize(kit.Rem(0.85)), filled, single)
						folderLine(now.Get, 0.7)
					})
					sizeText(func() int64 { return now.Get().Size }, 0.75)
				})
			})
			ui.Show(func() bool { return len(hits.Get()) == 0 }, func() { nothing("search-x", o.Empty, s.Padding(16)) })
		})
	})
}

// folderLine shows the folder a file is in, if any.
func folderLine(now func() FileItem, rem float32) {
	ui.Show(func() bool { return now().Path != "" }, func() {
		muted(func() string { return now().Path }, rem, filled, single)
	})
}

// tally counts files by extension, all of them under "".
type tally struct {
	names []string
	count map[string]int
}

func tallied(t table[FileItem]) tally {
	out := tally{[]string{""}, map[string]int{"": len(t.ids)}}
	for _, id := range t.ids {
		ext := strings.ToLower(filepath.Ext(t.at[id].Name))
		if ext == "" {
			continue
		}
		if out.count[ext] == 0 {
			out.names = append(out.names, ext)
		}
		out.count[ext]++
	}
	return out
}

// matching lists files of kind whose name holds q.
func matching(t table[FileItem], q, kind string) []string {
	var ids []string
	for _, id := range t.ids {
		name := t.at[id].Name
		if kind != "" && !strings.EqualFold(filepath.Ext(name), kind) {
			continue
		}
		if lo, _ := kit.IndexFold(name, q); q == "" || lo >= 0 {
			ids = append(ids, id)
		}
	}
	return ids
}
