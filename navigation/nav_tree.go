package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// NavTree is nested links that expand; open holds folder paths.
func NavTree[V ui.ListValue[Node]](label string, list V, chosen *ui.Signal[string], open *ui.Set[string]) ui.Element {
	return tree("NavTree", label, list, chosen, open, nil, sound.Tap)
}
