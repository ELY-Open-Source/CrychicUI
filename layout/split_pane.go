package layout

import "github.com/egoist/mygo/ui"

// SplitPane shows two panes; size is first's width, 0 closed.
func SplitPane(size *ui.Signal[float32], first, second func()) ui.Element {
	return split("SplitPane", false, size, first, second)
}
