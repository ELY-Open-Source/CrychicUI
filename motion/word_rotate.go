package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WordRotateOptions tune a WordRotate.
type WordRotateOptions struct {
	// Every is how long each word shows; 2 s.
	Every time.Duration
}

// turning slides a word in from below and out above.
var turning = s.Of(moving(ui.Snappy, nil), s.Enter(s.Y(17.5), s.Opacity(0)), s.Exit(s.Y(-17.5), s.Opacity(0)))

// WordRotate cycles words, each sliding up; OnChange hears rotations.
func WordRotate(words []string, o WordRotateOptions) ui.Element {
	if len(words) == 0 || o.Every < 0 {
		panic("motion: WordRotate needs words and a positive Every")
	}
	for _, w := range words {
		if w == "" {
			panic("motion: WordRotate words need text")
		}
	}
	if o.Every == 0 {
		o.Every = 2 * time.Second
	}
	c, turn := ui.Current(), ui.NewSignal(0)
	start, root := c.Now(), ui.Box().Style(s.Overflow(s.ClipY))
	if len(words) > 1 {
		stop := func() {}
		var rotate func()
		wait := func() { stop = c.After(start.Add(time.Duration(turn.Peek()+1)*o.Every).Sub(c.Now()), rotate) }
		rotate = func() {
			if n := int(c.Now().Sub(start) / o.Every); n != turn.Peek() {
				turn.Set(n)
				kit.Log("WordRotate", "rotated", "index", n%len(words))
				root.SetChanged()
			}
			wait()
		}
		wait()
		ui.OnCleanup(func() { stop() })
	}
	return root.Children(func() {
		ui.DynamicOn(turn.Get, func(n int) { ui.Text(words[n%len(words)]).Style(turning) })
	})
}
