package kit

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IndexFold finds q in text ignoring case, as byte bounds.
func IndexFold(text, q string) (int, int) {
	n := utf8.RuneCountInString(q)
	for i := range text {
		end := i
		for k := 0; k < n && end < len(text); k++ {
			_, w := utf8.DecodeRuneInString(text[end:])
			end += w
		}
		if strings.EqualFold(text[i:end], q) {
			return i, end
		}
	}
	return -1, -1
}

var marked = s.Of(s.TextColor(s.Palette.Accent), s.FontWeight(s.Bold))

// Marked spans text with lo..hi bold in the accent.
func Marked(text string, lo, hi int) []ui.Span {
	if lo < 0 || lo == hi {
		return []ui.Span{{Text: text}}
	}
	return []ui.Span{{Text: text[:lo]}, {Text: text[lo:hi], Style: marked}, {Text: text[hi:]}}
}
