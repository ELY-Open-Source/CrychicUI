package fx

import "github.com/egoist/mygo/ui"

// Spotlight casts a soft light following the pointer.
func Spotlight(content func()) ui.Element { return follow(scene(content), 30, 0.4).Children(content) }
