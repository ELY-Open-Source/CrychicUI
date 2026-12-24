package typography

import (
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var comboBase = s.Of(row, s.Gap(4))

// KeyCombo presses its caps in sequence on a match.
func KeyCombo[M ui.BoolValue](labels []string, matched M) ui.Element {
	if len(labels) == 0 {
		panic("typography: KeyCombo needs labels")
	}
	need("KeyCombo", strings.Join(labels, "+"), "matched", matched)
	return ui.Row().BaseStyle(comboBase).Children(func() {
		var presses []func()
		for i, label := range labels {
			if i > 0 {
				kit.Muted("+")
			}
			presses = append(presses, keyCap(label, time.Duration(i)*60*time.Millisecond))
		}
		onRise(matched, func() {
			for _, press := range presses {
				press()
			}
		})
	})
}
