package motion

import (
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WordFade fades the words of text in one after another.
func WordFade[V ui.StringValue](text V) ui.Element {
	const want = "motion: WordFade needs words"
	read := words(text, want)
	if len(strings.Fields(ui.Untrack(read))) == 0 {
		panic(want)
	}
	rise := kit.Space(1.5)
	return ui.Box().Children(func() {
		ui.DynamicOn(read, func(text string) {
			ui.Row().Style(s.Wrap(true), s.Gap(kit.Rem(0.3))).Children(func() {
				for i, w := range strings.Fields(text) {
					k := ui.Keyframes(arrive, ui.KeyframeOptions{Delay: time.Duration(i) * 90 * time.Millisecond})
					ui.Text(w).Style(rising(k.Get, rise))
				}
			})
		})
	})
}
