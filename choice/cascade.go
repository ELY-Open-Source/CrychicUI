package choice

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	cascadeLook = s.Of(s.AlignSelf(s.Start), s.Align(s.Stretch), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background), s.Overflow(s.Clip))
	columnBase = s.Of(s.Width(160), s.Padding(4), s.Gap(2), s.NoShrink(true))
	columnLook = s.Of(snappy, s.BorderColor(s.Palette.Border),
		s.Enter(s.X(-16), s.Opacity(0)), s.Exit(s.X(-16), s.Opacity(0)))
	columnRule = s.BorderWidth(s.Pad(0, 0, 0, 1).Logical())
	stepLook   = s.Of(quickly, s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)))
	stepOn     = s.Of(s.TextColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.14)), s.Hover(s.Background(s.Palette.Accent.Alpha(0.14))))
)

// cascadeColumn is a level, keyed by its ancestor path.
type cascadeColumn struct {
	key   string
	depth int
	items []TreeItem
}

// Cascade is sliding columns that drill down a tree.
func Cascade[V ui.ListValue[TreeItem]](label string, items V, path *ui.Signal[[]string]) ui.Element {
	name, read := who("Cascade", label), kit.List[TreeItem](items)
	if label == "" || read == nil || path == nil {
		panic("choice: " + name + " needs a label, items and a path")
	}
	columns := listed(name, func() []cascadeColumn { return cascadeColumns(name, read(), path.Get()) }, func([]cascadeColumn) {})
	root := ui.Row().Label(label).Style(cascadeLook, s.Radius(kit.Radius(1)))
	return root.Children(func() {
		ui.For(columns, func(c cascadeColumn) string { return c.key }, func(col cascadeColumn) {
			ui.Column().BaseStyle(columnBase).Style(columnLook, s.When(col.depth > 0, columnRule)).Children(func() {
				for _, it := range col.items {
					on := func() bool {
						now := path.Get()
						return col.depth < len(now) && now[col.depth] == it.ID
					}
					row := ui.ButtonBase().Label(it.Label).BaseStyle(entryBase).Style(stepLook, s.Radius(kit.Radius(1)), s.When(on, stepOn))
					kit.OnClick(row, sound.Select, func() {
						if ui.Untrack(on) {
							return
						}
						path.Set(append(slices.Clone(path.Peek()[:col.depth]), it.ID))
						root.SetChanged()
						kit.Log("Cascade", "chose", "depth", col.depth)
					}).Children(func() {
						ui.Text(it.Label).Style(single, s.Grow(1))
						if len(it.Children) > 0 {
							ui.Icon(icon.Must("chevron-right")).Style(small)
						}
					})
				}
			})
		})
	})
}

// cascadeColumns are the levels that path opens.
func cascadeColumns(name string, level []TreeItem, path []string) []cascadeColumn {
	if len(level) == 0 {
		panic("choice: " + name + " needs a label, items and a path")
	}
	var out []cascadeColumn
	for depth := 0; ; depth++ {
		if len(level) > 0 {
			labels := make([]string, len(level))
			for i, it := range level {
				labels[i] = it.Label
			}
			distinct(name, labels)
			kit.Unique(level, treeID, "choice: "+name)
			out = append(out, cascadeColumn{fmt.Sprintf("%q", path[:depth]), depth, level})
		}
		if depth == len(path) {
			return out
		}
		i := place(level, treeID, path[depth])
		if i < 0 {
			panic("choice: " + name + " path leaves the tree")
		}
		level = level[i].Children
	}
}
