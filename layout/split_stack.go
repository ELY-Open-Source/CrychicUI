package layout

import "github.com/egoist/mygo/ui"

// SplitStack stacks two panes; size is first's height, 0 closed.
func SplitStack(size *ui.Signal[float32], first, second func()) ui.Element {
	return split("SplitStack", true, size, first, second)
}
