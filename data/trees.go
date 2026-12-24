package data

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// treeArrow leads a tree row: its indent and arrow.
func treeArrow(root ui.Element, component, expand string, r ui.TreeRow) {
	if !r.HasChildren() {
		ui.Box().BaseStyle(s.Size(24, 24)).Style(kept)
		return
	}
	depth := r.Depth()
	arrow(expand, r.Expanded, func() {
		on := !ui.Untrack(r.Expanded)
		r.Toggle()
		root.SetChanged()
		kit.Log(component, "toggled", "depth", depth, "open", on)
	})
}

// treeRow is a tree's row, indented by its depth.
func treeRow(depth int, content func()) ui.Element {
	left := 4 + 16*float32(depth)
	return ui.Box().BaseStyle(across, s.Gap(4), s.Padding(0, 4, 0, left)).Style(filled, fading).Children(content)
}

// allIDs lists a forest's IDs, checked, parents first.
func allIDs[T any](name string, roots []T, id func(T) string, kids func(T) []T) []string {
	var all []T
	var walk func([]T)
	walk = func(ts []T) {
		for _, t := range ts {
			all = append(all, t)
			walk(kids(t))
		}
	}
	walk(roots)
	withIDs(name, all, id)
	kit.Unique(all, id, name)
	ids := make([]string, len(all))
	for i, t := range all {
		ids[i] = id(t)
	}
	return ids
}

// orNil is ts, or nil for none, as leaves have.
func orNil[T any](ts []T) []T {
	if len(ts) == 0 {
		return nil
	}
	return ts
}

// scalar is a JSON scalar's text and color.
func scalar(v any) (string, s.Color) {
	switch v := v.(type) {
	case string:
		return strconv.Quote(v), s.Palette.Success
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64), s.Palette.Accent
	case bool:
		return strconv.FormatBool(v), s.Palette.Warning
	case nil:
		return "null", s.Palette.TextMuted
	case map[string]any, []any:
		return "", s.Palette.TextMuted
	}
	panic(fmt.Sprintf("data: JSONTree cannot show %T", v))
}
