package form

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rule is one AdvancedSearch condition.
type Rule struct{ Field, Op, Value string }

// AdvancedSearchOptions tune an AdvancedSearch.
type AdvancedSearchOptions struct {
	// Operators default to contains, is, is not and starts with.
	Operators []string
	// The rest are labels and button copy.
	FieldLabel, OpLabel, ValueLabel, Remove, Add, Search string
}

// AdvancedSearch edits field, operator and value rules.
func AdvancedSearch(fields []string, rules *ui.Signal[[]Rule], onSearch func(), o AdvancedSearchOptions) ui.Element {
	if len(fields) == 0 || rules == nil {
		panic("form: AdvancedSearch needs fields and rules")
	}
	needs("AdvancedSearch", "onSearch", onSearch)
	if len(o.Operators) == 0 {
		o.Operators = []string{"contains", "is", "is not", "starts with"}
	}
	def(&o.FieldLabel, "Field")
	def(&o.OpLabel, "Operator")
	def(&o.ValueLabel, "Value")
	def(&o.Remove, "Remove rule")
	def(&o.Add, "Add rule")
	def(&o.Search, "Search")
	root, list := stack(s.Gap(12)), rowsOf(whole(rules))
	return root.Children(func() {
		list.each(func(key int, _ func() int, rule cell[Rule]) {
			line().Style(sliding).Children(func() {
				piece(root, rule, func(r *Rule) *string { return &r.Field }, func(v *ui.Signal[string]) ui.Element {
					return choice.Dropdown(o.FieldLabel, fields, v)
				})
				piece(root, rule, func(r *Rule) *string { return &r.Op }, func(v *ui.Signal[string]) ui.Element {
					return choice.Dropdown(o.OpLabel, o.Operators, v)
				})
				piece(root, rule, func(r *Rule) *string { return &r.Value }, func(v *ui.Signal[string]) ui.Element {
					return ui.TextInput(v).Label(o.ValueLabel).Style(share)
				})
				button.IconButton(o.Remove, "x", func() {
					list.drop(key)
					root.SetChanged()
					kit.Log("AdvancedSearch", "remove", "rules", list.count())
				})
			})
		})
		ui.Row().Style(filled, s.Gap(kit.Space(2))).Children(func() {
			add := button.Ghost(o.Add, func() {
				list.add(Rule{Field: fields[0], Op: o.Operators[0]})
				root.SetChanged()
				kit.Log("AdvancedSearch", "add", "rules", list.count())
			})
			ui.Box().Style(s.Grow(1))
			some := func() bool { return len(rules.Get()) > 0 }
			var search ui.Element
			search = button.Solid(o.Search, func() {
				onSearch()
				handOn(search, add, some)
			}).Disabled(func() bool { return !some() })
		})
	})
}
