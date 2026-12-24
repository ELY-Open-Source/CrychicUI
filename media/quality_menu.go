package media

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// QualityMenuOptions tune a QualityMenu.
type QualityMenuOptions struct{}

// QualityMenu picks a quality; the chosen one is checked.
func QualityMenu[V ui.ListValue[string]](label string, names V, at *ui.Signal[string], open *ui.Signal[bool], o QualityMenuOptions) ui.Element {
	read, same := kit.List[string](names), func(name string) string { return name }
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 || open == nil {
		panic(fmt.Sprintf("media: QualityMenu %q needs a label, names and state", label))
	}
	all := ui.NewMemoFunc(func() []string {
		now := read()
		for i, n := range now {
			if n == "" || slices.Index(now, n) != i {
				panic(fmt.Sprintf("media: QualityMenu %q names must be distinct and not empty", label))
			}
		}
		return now
	}, nil)
	ui.Untrack(all.Get)
	chosen("QualityMenu", label, all.Get, same, at, false)
	return menu("QualityMenu", label, all.Get, same, same, at, open)
}
