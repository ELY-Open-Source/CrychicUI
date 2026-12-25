package data

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JSONTreeOptions tune a JSONTree.
type JSONTreeOptions struct {
	// Expand names an arrow; it takes the key.
	Expand string
}

// pointer escapes a key as a JSON Pointer token.
var pointer = strings.NewReplacer("~", "~0", "/", "~1")

// jsonNode is a value at its JSON Pointer.
type jsonNode struct {
	key, path string
	value     any
}

// kids are a container's nodes, nil for a scalar.
func (n jsonNode) kids() []jsonNode {
	at := func(key string, v any) jsonNode { return jsonNode{key, n.path + "/" + pointer.Replace(key), v} }
	switch v := n.value.(type) {
	case map[string]any:
		out := []jsonNode{}
		for _, k := range slices.Sorted(maps.Keys(v)) {
			out = append(out, at(k, v[k]))
		}
		return out
	case []any:
		out := []jsonNode{}
		for i, it := range v {
			out = append(out, at(strconv.Itoa(i), it))
		}
		return out
	}
	return nil
}

// JSONTree shows decoded JSON colored by type; open holds pointers.
func JSONTree(label string, value func() any, open *ui.Set[string], o JSONTreeOptions) ui.Element {
	if label == "" || value == nil || open == nil {
		panic(who("JSONTree", label) + " needs open paths")
	}
	def(&o.Expand, "Expand %s")
	root := ui.Column().Style(filled)
	return root.Children(func() {
		t := ui.TreeBase(func() []jsonNode { return []jsonNode{{"$", "$", value()}} }, func(n jsonNode) string { return n.path }, jsonNode.kids,
			func(n jsonNode, r ui.TreeRow) {
				treeRow(r.Depth(), func() {
					treeArrow(fmt.Sprintf(o.Expand, n.key), r)
					ui.Text(n.key).Style(bold, single)
					shown, ink := scalar(n.value)
					switch v := n.value.(type) {
					case map[string]any:
						shown = fmt.Sprintf("{%d}", len(v))
					case []any:
						shown = fmt.Sprintf("[%d]", len(v))
					}
					ui.Text(shown).Style(s.TextColor(ink), single)
				})
			})
		own := folds(root, "JSONTree", open)
		t.Expanded(own).Select(ui.NewSignal("")).RowLabel(func(n jsonNode) string { return n.key }).
			OnActivate(func(n jsonNode) {
				if n.kids() != nil {
					own.Toggle(n.path)
				}
			}).
			MoveAnimation(ui.Snappy).Label(label).Style(filled)
		t.SelectionColor(s.Palette.Accent.Alpha(0.14))
	})
}
