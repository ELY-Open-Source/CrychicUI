package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pill is a fully rounded solid button.
func Pill[L ui.StringValue](label L, onClick func()) ui.Element {
	return solid("Pill", label, onClick).Style(s.Radius(999))
}
