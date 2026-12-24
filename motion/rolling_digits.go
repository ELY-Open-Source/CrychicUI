package motion

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RollingDigits shows value in large digits that roll on change.
func RollingDigits(value func() int64) ui.Element {
	need(value, "RollingDigits", "value")
	return ui.Box().Style(bold, s.FontSize(kit.Rem(2))).Children(func() {
		kit.Numeric(func() string { return strconv.FormatInt(value(), 10) }).Style(s.FontFeatures("tnum"))
	})
}
