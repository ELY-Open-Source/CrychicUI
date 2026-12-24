package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Skeleton is a placeholder block with a moving sheen.
func Skeleton() ui.Element { return sheen(ui.Box().BaseStyle(s.Height(16)).Style(filled), false) }
