package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// TriState is off, on or mixed.
type TriState uint8

// The three states of a TriCheck.
const (
	TriOff TriState = iota
	TriOn
	TriMixed
)

// TriCheck is a check whose mark morphs to a dash.
func TriCheck(label string, state *ui.Signal[TriState]) ui.Element {
	const bad = "TriCheck needs a label and a valid state"
	if label == "" || state == nil {
		panic("choice: " + bad)
	}
	needs(func() bool { return state.Get() <= TriMixed }, bad)
	on := func() bool { return state.Get() == TriOn }
	mixed := func() bool { return state.Get() == TriMixed }
	var root ui.Element
	root = toggled(ui.RoleCheckBox, on, func() {
		next := TriOn
		if state.Peek() == TriOn {
			next = TriOff
		}
		state.Set(next)
		root.SetChanged()
		kit.Log("TriCheck", "toggled", "state", next)
	})
	return checkRow(root.AccessMixed(mixed), label, on, mixed)
}
