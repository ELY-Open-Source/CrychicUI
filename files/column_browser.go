package files

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColumnBrowser shows Finder-style folder columns that slide in; cue Select.
func ColumnBrowser[V ui.ListValue[[]string]](label string, columns V, selected *ui.Signal[[]string]) ui.Element {
	bad := fmt.Sprintf("files: ColumnBrowser %q needs columns and one selection each", label)
	read := kit.List[[]string](columns)
	if label == "" || read == nil || selected == nil {
		panic(bad)
	}
	levels := ui.NewMemoFunc(func() []level { return opened(label, bad, read(), selected.Get()) }, nil)
	levels.Peek()
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		ui.ScrollView().BaseStyle(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(224)).Style(filled).Children(func() {
			ui.For(levels, func(l level) string { return l.key }, func(l level) {
				col := ui.ScrollView().BaseStyle(s.Overflow(s.Scroll), s.Width(168), s.Padding(4)).
					Style(s.Height(s.Fill), whole, s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border)).
					FocusGroup(ui.Vertical).Role(ui.RoleList).Label(l.name)
				kit.Arrive(col, kit.From{X: 16, Fade: 1}, 0).Children(func() {
					for _, name := range l.names {
						columnRow(root, l, name, selected)
					}
				})
			})
		})
	})
}

var pathLook = s.Of(filled, s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))

// columnRow is one folder or file of a column.
func columnRow(root ui.Element, l level, name string, selected *ui.Signal[[]string]) {
	on := func() bool {
		now := selected.Get()
		return l.depth < len(now) && now[l.depth] == name
	}
	row := ui.ButtonBase().Label(name).Checked(on).BaseStyle(line, s.Gap(6), s.Padding(4, 6)).Style(pathLook, s.Radius(kit.Radius(1)))
	kit.Press(row).OnClick(func() {
		if ui.Untrack(on) {
			return
		}
		next := slices.Clone(selected.Peek())
		next[l.depth] = name
		clear(next[l.depth+1:])
		selected.Set(next)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ColumnBrowser", "selected", "column", l.depth, "index", slices.Index(l.names, name))
	}).Children(func() {
		glyph := "folder"
		if l.last {
			glyph = glyphFor(name)
		}
		mark(glyph, 14)
		text(name, 0.8, grown, single)
		if !l.last {
			mark("chevron-right", 12, s.Opacity(0.6))
		}
	})
}

// level is an open column, keyed by its folder path.
type level struct {
	key, name string
	depth     int
	last      bool
	names     []string
}

// opened checks columns and lists those chosen folders open.
func opened(label, bad string, columns [][]string, selected []string) []level {
	if len(columns) == 0 || len(selected) != len(columns) {
		panic(bad)
	}
	for i, column := range columns {
		seen := map[string]bool{}
		for _, name := range column {
			if name == "" || seen[name] {
				panic(fmt.Sprintf("files: ColumnBrowser %q column %d needs unique names", label, i))
			}
			seen[name] = true
		}
		if len(column) == 0 || selected[i] != "" && !seen[selected[i]] {
			panic(fmt.Sprintf("files: ColumnBrowser %q column %d needs items and a selection or -1", label, i))
		}
	}
	var out []level
	name := label
	for i, column := range columns {
		if i > 0 {
			if selected[i-1] == "" {
				break
			}
			name = selected[i-1]
		}
		out = append(out, level{fmt.Sprintf("%q", selected[:i]), name, i, i == len(columns)-1, column})
	}
	return out
}

// glyphFor picks a file icon, or a folder without extension.
func glyphFor(name string) string {
	if g := glyph(name); g != "file" {
		return g
	}
	return "folder"
}
