package code

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Variable is a name, type, value and children.
type Variable struct {
	Name, Type, Value string
	Children          []Variable
}

// varNode is a variable and its path of names.
type varNode struct {
	path string
	Variable
}

var (
	varRow   = s.Of(across, s.Gap(6), s.Padding(3, 8))
	varGuide = s.Of(fixed, s.Width(1), s.Margin(0, 4, 0, 14))
)

// Variables is a titled tree of names, values and types.
func Variables[V ui.ListValue[Variable]](label string, vars V) ui.Element {
	bad := fmt.Sprintf("code: Variables %q needs a label and variables", label)
	read := kit.List[Variable](vars)
	if label == "" || read == nil {
		panic(bad)
	}
	items := func() []Variable {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		checkVariables(label, now)
		return now
	}
	ui.Untrack(items)
	roots := func() []varNode { return varNodes("", items()) }
	// Parents at the top start open, later ones too.
	known := map[string]bool{}
	// told is the open set as last reported or filled.
	told := map[string]bool{}
	fresh := func() []string {
		var out []string
		for _, n := range ui.Untrack(roots) {
			if len(n.Children) > 0 && !known[n.path] {
				known[n.path], told[n.path] = true, true
				out = append(out, n.path)
			}
		}
		return out
	}
	open := ui.NewSet(fresh()...)
	if follows[Variable](vars) {
		ui.Watch(func() string { return strings.Join(paths(roots()), "\x00") }, func(_, _ string) {
			for _, path := range fresh() {
				open.Add(path)
			}
		})
	}
	root := kit.Card().Style(fill, s.PaddingTop(kit.Space(1)), s.PaddingX(kit.Space(1)), s.PaddingBottom(kit.Space(2)))
	// Clicks, arrows and assistive technology all fold here.
	ui.WatchFunc(open.Keys, func(now, _ []string) {
		if len(now) == len(told) && !slices.ContainsFunc(now, func(path string) bool { return !told[path] }) {
			return
		}
		clear(told)
		for _, path := range now {
			told[path] = true
		}
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Variables", "toggled", "open", len(now))
	}, nil)
	return root.Children(func() {
		titleRow("braces", label, func() string { return fmt.Sprint(len(items())) }, stackHead)
		arrive := kit.Stagger()
		t := ui.TreeBase(roots, func(n varNode) string { return n.path }, func(n varNode) []varNode {
			return varNodes(n.path, n.Children)
		}, func(n varNode, r ui.TreeRow) {
			row := ui.Row().BaseStyle(flush).Style(fill)
			if r.HasChildren() {
				row.Style(rounded(), snappy, s.Hover(hot)).OnClick(r.Toggle)
			}
			arrive(row).Children(func() {
				for range r.Depth() {
					ui.Box().BaseStyle(varGuide).Style(s.Background(s.Palette.Border))
				}
				ui.Row().BaseStyle(varRow).Style(grows).Children(func() {
					if r.HasChildren() {
						ui.Icon(iconChevron).Style(square(14), muted, snappy, s.When(r.Expanded, s.Rotate(90)))
					} else {
						ui.Box().Style(square(14))
					}
					variableText(n.Variable)
				})
			})
		})
		t.Expanded(open).Select(ui.NewSignal("")).RowLabel(func(n varNode) string { return n.Name }).
			OnActivate(func(n varNode) {
				if len(n.Children) > 0 {
					open.Toggle(n.path)
				}
			}).Label(label)
		t.SelectionColor(s.Palette.Accent.Alpha(0.14))
	})
}

// varNodes puts quoted paths on vars; leaves have nil.
func varNodes(parent string, vars []Variable) []varNode {
	var out []varNode
	for _, v := range vars {
		out = append(out, varNode{parent + fmt.Sprintf("/%q", v.Name), v})
	}
	return out
}

func paths(nodes []varNode) []string {
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.path
	}
	return out
}

// checkVariables panics on a variable without a name.
func checkVariables(label string, vars []Variable) {
	seen := map[string]bool{}
	for _, v := range vars {
		if v.Name == "" || seen[v.Name] {
			panic(fmt.Sprintf("code: Variables %q variables need unique names", label))
		}
		seen[v.Name] = true
		checkVariables(label, v.Children)
	}
}

// variableText builds a variable's name, value and type.
func variableText(v Variable) {
	c := ui.Current()
	ui.Text(v.Name).Style(mono, fixed, font(0.8), s.TextColor(func() s.Color { t := c.Theme(); return t.Accent.Mix(t.Text, 0.35) }))
	kit.Muted("=").Style(hintMono, font(0.8))
	ui.Text(v.Value).Style(mono, grows, single, s.TextColor(valueInk(v.Value)), font(0.8))
	if v.Type != "" {
		kit.Muted(v.Type).Style(hintMono, font(0.7))
	}
}
