package choice

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckGroupOptions tune a CheckGroup.
type CheckGroupOptions struct {
	// AllLabel names the parent check; "Select all" when empty.
	AllLabel string
}

// CheckGroup is checks under a parent that goes mixed.
func CheckGroup[V ui.ListValue[string]](labels V, selected *ui.Signal[[]string], o CheckGroupOptions) ui.Element {
	items := options("CheckGroup", labels)
	subset("CheckGroup", items, selected)
	if o.AllLabel == "" {
		o.AllLabel = "Select all"
	}
	all := func() bool { return len(selected.Get()) == len(items()) }
	some := func() bool { return len(selected.Get()) > 0 && !all() }
	root := ui.Column()
	set := func(event string, next []string) {
		selected.Set(next)
		root.SetChanged()
		kit.Log("CheckGroup", event, "count", len(next))
	}
	return root.BaseStyle(s.Gap(8)).Style(s.Width(s.Fill)).Children(func() {
		parent := toggled(ui.RoleCheckBox, all, func() {
			if ui.Untrack(all) {
				set("all", nil)
			} else {
				set("all", slices.Clone(ui.Untrack(items)))
			}
		})
		checkRow(parent.AccessMixed(some), o.AllLabel, all, some, bold)
		ui.Column().BaseStyle(s.Gap(8), s.PaddingStart(24)).Children(func() {
			ui.For(items, same, func(label string) {
				on := holds(selected, label)
				checkRow(toggled(ui.RoleCheckBox, on, func() { set("toggled", flip(selected.Peek(), label)) }), label, on, nil)
			})
		})
	})
}
