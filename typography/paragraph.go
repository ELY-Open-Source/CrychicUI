package typography

import "github.com/egoist/mygo/ui"

// Paragraph is wrapping body text with cross-fading changes.
func Paragraph[V ui.StringValue](text V) ui.Element {
	need("Paragraph", "", "text", text)
	return crossFade(ui.Text(text))
}
