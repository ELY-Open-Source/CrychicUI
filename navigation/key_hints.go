package navigation

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyHint is a shortcut's keys and what it does.
type KeyHint struct {
	Keys  []string
	Label string
}

var (
	hintsBase = s.Of(across, s.Wrap(true), s.Gap(16), s.Padding(8, 12))
	hintBase  = s.Of(across, s.Gap(4))
	hintText  = s.PaddingStart(4)
)

// KeyHints is a footer of shortcut hints.
func KeyHints(label string, hints []KeyHint) ui.Element {
	if label == "" || len(hints) == 0 {
		panic(fmt.Sprintf("navigation: KeyHints %q needs hints", label))
	}
	for _, h := range hints {
		if len(h.Keys) == 0 || h.Label == "" {
			panic(fmt.Sprintf("navigation: KeyHints %q hints need keys and a label", label))
		}
	}
	root := ui.Row().BaseStyle(hintsBase).Style(fill, framed, s.Background(s.Palette.Surface), s.Radius(kit.Radius(1))).Label(label)
	return root.Children(func() {
		for i, h := range hints {
			delay := time.Duration(i) * 50 * time.Millisecond
			kit.Arrive(ui.Row().BaseStyle(hintBase), kit.From{Y: 4, Fade: 1}, delay).Children(func() {
				for _, k := range h.Keys {
					typography.Kbd(k, false)
				}
				kit.Muted(h.Label).BaseStyle(hintText)
			})
		}
	})
}
