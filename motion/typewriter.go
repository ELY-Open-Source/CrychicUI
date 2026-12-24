package motion

import (
	"strings"
	"time"
	"unicode"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypewriterOptions tune a Typewriter.
type TypewriterOptions struct {
	// Every is the time per letter; 50 ms.
	Every time.Duration
}

var blink = []ui.Keyframe{{Value: 1}, {At: 500 * time.Millisecond, Value: 1}, {At: 520 * time.Millisecond, Value: 0},
	{At: 1000 * time.Millisecond, Value: 0}, {At: 1020 * time.Millisecond, Value: 1}}

// Typewriter types text letter by letter, ticking per word.
func Typewriter[V ui.StringValue](text V, o TypewriterOptions) ui.Element {
	const want = "motion: Typewriter needs text and a positive Every"
	read := words(text, want)
	if o.Every < 0 {
		panic(want)
	}
	if o.Every == 0 {
		o.Every = 50 * time.Millisecond
	}
	return ui.Box().Children(func() {
		ui.DynamicOn(read, func(text string) { typed(text, o.Every) })
	})
}

// typed is one text typing itself before a caret.
func typed(text string, every time.Duration) {
	runes := []rune(text)
	at := ui.Keyframes([]ui.Keyframe{{Value: 0},
		{At: time.Duration(max(len(runes), 1)) * every, Value: float32(len(runes)), Ease: ui.Linear}})
	count := func() int { return int(at.Get()) }
	ticked := 0
	ui.Watch(count, func(n, _ int) {
		done := len(strings.Fields(string(runes[:n])))
		if n < len(runes) && n > 0 && !unicode.IsSpace(runes[n-1]) && !unicode.IsSpace(runes[n]) {
			done--
		}
		for ; ticked < done; ticked++ {
			sound.Play(sound.Tick)
		}
	})
	ui.Row().Children(func() {
		ui.Text(func() string { return string(runes[:count()]) }).Label(text)
		ui.Box().BaseStyle(s.Width(2)).Style(s.Height(kit.Rem(1.2)), s.Radius(kit.Space(0.25)), s.Background(s.Palette.Accent),
			ui.LiveOpacity(ui.Keyframes(blink, forever)))
	})
}
