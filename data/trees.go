package data

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// folds mirrors open for a tree; user folds go back.
func folds(root ui.Element, component string, open *ui.Set[string]) *ui.Set[string] {
	own := ui.NewSet(ui.Untrack(open.Keys)...)
	ui.WatchFunc(open.Keys, func(ids, _ []string) { own.Replace(ids...) }, nil)
	ui.WatchFunc(own.Keys, func(ids, _ []string) {
		if len(ids) == open.PeekLen() && !slices.ContainsFunc(ids, func(id string) bool { return !open.PeekHas(id) }) {
			return
		}
		open.Replace(ids...)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log(component, "toggled", "open", len(ids))
	}, nil)
	return own
}

// treeArrow leads a tree row: its indent and arrow.
func treeArrow(expand string, r ui.TreeRow) {
	if !r.HasChildren() {
		ui.Box().BaseStyle(s.Size(24, 24)).Style(kept)
		return
	}
	// Unfocusable, so a click leaves the focus on the tree.
	box := ui.Box().BaseStyle(centered, s.Size(24, 24)).Label(expand).Expanded(r.Expanded).OnClick(r.Toggle)
	kit.Press(box).Style(rounded(1)).Children(func() { chevron(r.Expanded) })
}

// picks holds the rows told selected, whatever the list chooses.
func picks(want func() []string) *ui.Set[string] {
	set := ui.NewSet[string]()
	ui.WatchFunc(func() []string {
		set.Keys()
		return want()
	}, func(ids, _ []string) { set.Replace(ids...) }, nil)
	return set
}

// onCursor tints the row the keys are on.
func onCursor(r ui.TreeRow) {
	r.Element().Style(s.When(r.Focused, s.Background(s.Palette.Accent.Alpha(0.14))))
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
