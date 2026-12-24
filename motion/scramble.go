package motion

import (
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
)

// ScrambleOptions tune a Scramble.
type ScrambleOptions struct {
	// Glyphs are drawn while letters scramble; A–Z and 0–9.
	Glyphs string
}

var settle = []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.Linear}}

// Scramble settles random letters on text, left to right.
func Scramble[V ui.StringValue](text V, o ScrambleOptions) ui.Element {
	read := words(text, "motion: Scramble needs text")
	if o.Glyphs == "" {
		o.Glyphs = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	}
	pool := []rune(o.Glyphs)
	return ui.Box().Children(func() {
		ui.DynamicOn(read, func(text string) {
			runes, at := []rune(text), ui.Keyframes(settle)
			ui.Text(func() string {
				k, out := at.Get(), make([]rune, len(runes))
				for i, r := range runes {
					out[i] = r
					if !unicode.IsSpace(r) && k < float32(i+1)/float32(len(runes)) {
						out[i] = pool[(i*7+int(k*30)*13)%len(pool)]
					}
				}
				return string(out)
			}).Label(text)
		})
	})
}
