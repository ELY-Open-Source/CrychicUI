package data

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rule is a field, operator and value.
type Rule struct{ ID, Field, Op, Value string }

// FilterBuilderOptions tune a FilterBuilder.
type FilterBuilderOptions struct {
	Add string
	// Rule part names; each takes the rule number.
	Field, Op, Value, Remove string
}

var ruleMoves = s.Of(snappy, s.Overflow(s.Clip), s.Enter(s.Y(-8), s.Opacity(0)), s.Exit(s.Collapse(true)))

// FilterBuilder edits rules; rows enter and leave.
func FilterBuilder(label string, fields, ops []string, rs *ui.Signal[[]Rule], o FilterBuilderOptions) ui.Element {
	bad := who("FilterBuilder", label) + " needs rules"
	if label == "" || rs == nil {
		panic(bad)
	}
	f := owned(who("FilterBuilder", label), bad, rs, ruleID, func(all []Rule) { rules("FilterBuilder", label, fields, ops, all) })
	def(&o.Add, "Add filter")
	def(&o.Field, "Field %d")
	def(&o.Op, "Operator %d")
	def(&o.Value, "Value %d")
	def(&o.Remove, "Remove filter %d")
	say, next := ruleCopy{o.Field, o.Op, o.Value, o.Remove}, fresh()
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		f.each(func(id string, now func() Rule) {
			ui.Column().Style(filled, ruleMoves).Children(func() {
				ruleRow(fields, ops, now, f.place(id), say, func(edit func(*Rule)) {
					rs.Set(changed(rs.Peek(), id, edit))
					root.SetChanged()
					kit.Log("FilterBuilder", "edited", "index", f.index(id))
				}, func() {
					at := f.index(id)
					rs.Set(without(rs.Peek(), ruleID, id))
					root.SetChanged()
					kit.Log("FilterBuilder", "removed", "index", at)
				})
			})
		})
		kit.OnClick(labeled(o.Add, "plus").Style(s.AlignSelf(s.Start), s.TextColor(s.Palette.Accent)), sound.Pop, func() {
			id := next(func(id string) bool { return f.index(id) >= 0 })
			rs.Set(append(slices.Clone(rs.Peek()), Rule{ID: id, Field: fields[0], Op: ops[0]}))
			root.SetChanged()
			kit.Log("FilterBuilder", "added", "count", len(rs.Peek()))
		})
	})
}
