package form

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DynamicField is one added field: its kind and value.
type DynamicField struct{ Kind, Value string }

// DynamicFieldsOptions tune a DynamicFields.
type DynamicFieldsOptions struct {
	// Kind labels the type select; Add and Remove label buttons.
	Kind, Add, Remove string
}

// DynamicFields adds and removes fields of chosen kinds.
func DynamicFields(fields *ui.Signal[[]DynamicField], kinds []string, o DynamicFieldsOptions) ui.Element {
	if fields == nil || len(kinds) == 0 {
		panic("form: DynamicFields needs fields and kinds")
	}
	ui.Effect(func() {
		for _, f := range fields.Get() {
			if !slices.Contains(kinds, f.Kind) {
				panic(fmt.Sprintf("form: DynamicFields kind %q is not offered", f.Kind))
			}
		}
	})
	def(&o.Kind, "Field type")
	def(&o.Add, "Add field")
	def(&o.Remove, "Remove field")
	root, list, kind := stack(s.Gap(12)), rowsOf(whole(fields)), ui.NewSignal(kinds[0])
	return root.Children(func() {
		list.each(func(key int, _ func() int, field cell[DynamicField]) {
			named := func() string { return field.get().Kind }
			line().Style(sliding).Children(func() {
				kit.Muted(named).Style(s.Width(kit.Rem(6)), s.NoShrink(true))
				piece(root, field, func(f *DynamicField) *string { return &f.Value }, func(v *ui.Signal[string]) ui.Element {
					return ui.TextInput(v).Label(named).Style(share)
				})
				cross(o.Remove, func() {
					list.drop(key)
					root.SetChanged()
					kit.Log("DynamicFields", "remove", "count", list.count())
				})
			})
		})
		ui.Box().BaseStyle(rowBase).Children(func() {
			choice.Dropdown(o.Kind, kinds, kind)
			plain(o.Add, sound.Pop, func() {
				list.add(DynamicField{Kind: kind.Peek()})
				root.SetChanged()
				kit.Log("DynamicFields", "add", "count", list.count())
			})
		})
	})
}
