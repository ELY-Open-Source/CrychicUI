package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Truncate is one ellipsized line with a tooltip.
func Truncate[V ui.StringValue](text V) ui.Element {
	need("Truncate", "", "text", text)
	return crossFade(ui.Text(text)).Style(s.SingleLine(true)).Tooltip(text)
}
