package code

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Branch is a branch and its distance from its base.
type Branch struct {
	ID            string
	Name          string
	Ahead, Behind int
}

func branchID(b Branch) string { return b.ID }

// BranchPickerOptions are the copy knobs of BranchPicker.
type BranchPickerOptions struct {
	Placeholder, Empty, Current string
}

// BranchPicker lists branches to search and pick; cue Select.
func BranchPicker[V ui.ListValue[Branch]](label string, branches V, current, query *ui.Signal[string], o BranchPickerOptions) (root, field ui.Element) {
	bad := fmt.Sprintf("code: BranchPicker %q needs branches and bound values", label)
	read := kit.List[Branch](branches)
	if label == "" || read == nil || current == nil || query == nil {
		panic(bad)
	}
	items := func() []Branch {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		seen := map[string]bool{}
		for _, b := range now {
			if b.Name == "" || seen[b.Name] || b.Ahead < 0 || b.Behind < 0 {
				panic(fmt.Sprintf("code: BranchPicker %q needs unique names and counts not below zero", label))
			}
			seen[b.Name] = true
		}
		kit.Unique(now, branchID, fmt.Sprintf("code: BranchPicker %q", label))
		return now
	}
	oneOf(bad, items, branchID, current, false)
	def(&o.Placeholder, "Search branches")
	def(&o.Empty, "No branches match")
	def(&o.Current, "current")
	hits := matching(items, query, func(b Branch) string { return b.Name })
	root = kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		field = searchField(root, query, o.Placeholder)
		ui.Column().BaseStyle(listBase).Style(fill).FocusGroup(ui.Vertical).Role(ui.RoleList).Children(func() {
			arrive := kit.Stagger()
			ui.For(hits, branchID, func(b Branch) {
				row, on := option(b.Name, current, b.ID, rowPad, s.Palette.Accent.Alpha(0.12), func() {
					choose(root, "BranchPicker", "selected", current, b.ID, sound.Select, items, branchID)
				})
				arrive(row).Children(func() {
					ui.Row().BaseStyle(rowFace).Style(fill).Children(func() {
						ui.Icon(svg("git-branch")).Style(square(14), muted, s.When(on, s.TextColor(s.Palette.Accent)))
						markedText(b.Name, query)
						if b.Ahead > 0 {
							kit.Numeric("↑"+strconv.Itoa(b.Ahead)).Style(fixed, s.TextColor(s.Palette.Success), font(0.7))
						}
						if b.Behind > 0 {
							kit.Numeric("↓"+strconv.Itoa(b.Behind)).Style(fixed, s.TextColor(s.Palette.Warning), font(0.7))
						}
						ui.Show(on, func() { kit.Chip(o.Current, s.Palette.Accent) })
					})
				})
			})
			ui.Show(func() bool { return len(hits()) == 0 }, func() { nothing("search-x", o.Empty) })
		})
	})
	return root, field
}

// matching filters items by the query, ignoring case.
func matching[T any](items func() []T, query *ui.Signal[string], name func(T) string) func() []T {
	return func() []T {
		q := strings.TrimSpace(query.Get())
		var out []T
		for _, it := range items() {
			if lo, _ := kit.IndexFold(name(it), q); q == "" || lo >= 0 {
				out = append(out, it)
			}
		}
		return out
	}
}

// searchField is a search input that reports to root.
func searchField(root ui.Element, query *ui.Signal[string], placeholder string) (field ui.Element) {
	ui.Row().BaseStyle(fieldBase).Style(fill, under).Children(func() {
		field = input.SearchInput(query, input.SearchInputOptions{Placeholder: placeholder}).Style(s.Grow(1))
		field.OnChange(func() { root.SetChanged() })
	})
	return field
}

// markedText shows a name with the query's match marked.
func markedText(name string, query *ui.Signal[string]) {
	ui.Spans(func() []ui.Span {
		lo, hi := kit.IndexFold(name, strings.TrimSpace(query.Get()))
		return kit.Marked(name, lo, hi)
	}).Style(mono, grows, single, font(0.85))
}
