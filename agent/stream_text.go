package agent

import (
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StreamText shows text token by token with a caret.
func StreamText[T ui.StringValue, D ui.BoolValue](text T, done D) ui.Element {
	need("StreamText", "text", text)
	need("StreamText", "done", done)
	now := reveal(str(text), flag(done), 80*time.Millisecond, prefixTokens)
	root := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(4)).Style(hugged)
	return root.Children(func() {
		ui.Text(now.shown)
		ui.Show(now.streaming, func() { caret(1, s.Palette.Text) })
	})
}

// stream is a text as far as it shows.
type stream struct {
	shown             *ui.Memo[string]
	streaming, behind *ui.Memo[bool]
}

// reveal shows one more part of text every step.
func reveal(text func() string, done *ui.Memo[bool], step time.Duration, prefix func(string, int) string) stream {
	c, parts, stop := ui.Current(), ui.NewSignal(0), func() {}
	since := c.Now()
	streaming := ui.NewMemo(func() bool { return !done.Get() && !c.Preferences().ReduceMotion })
	shown := ui.NewMemo(func() string {
		if !streaming.Get() {
			return text()
		}
		return prefix(text(), parts.Get())
	})
	behind := ui.NewMemo(func() bool { return streaming.Get() && len(shown.Get()) < len(text()) })
	ui.OnCleanup(func() { stop() })
	var tick func()
	tick = func() {
		parts.Set(int(c.Now().Sub(since) / step))
		if behind.Peek() {
			stop = c.After(step, tick)
		}
	}
	ui.Watch(behind.Get, func(on, _ bool) {
		stop()
		if on {
			tick()
		}
	})
	return stream{shown, streaming, behind}
}

// caret blinks at the end, height root sizes high.
func caret(height float32, ink s.Color) {
	blink := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: 600 * time.Millisecond, Value: 1}, {At: 601 * time.Millisecond}, {At: time.Second}},
		ui.KeyframeOptions{Repeat: ui.RepeatForever})
	ui.Box().BaseStyle(s.Width(2)).Style(kept, s.Height(kit.Rem(height)), s.Background(ink), ui.LiveOpacity(blink))
}

// prefixTokens returns s through the end of its nth token.
func prefixTokens(s string, n int) string {
	if n <= 0 {
		return ""
	}
	tokens, inWord := 0, false
	for i, r := range s {
		switch {
		case unicode.IsSpace(r):
			if inWord {
				tokens++
				inWord = false
				if tokens == n {
					return s[:i]
				}
			}
		case unspaced(r):
			if inWord {
				tokens++
				inWord = false
				if tokens == n {
					return s[:i]
				}
			}
			tokens++
			if tokens == n {
				return s[:i+utf8.RuneLen(r)]
			}
		default:
			inWord = true
		}
	}
	return s
}

// unspaced reports scripts written without spaces, one token per rune.
func unspaced(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
		(r >= 0x3000 && r <= 0x303f) || (r >= 0xff00 && r <= 0xffef)
}
