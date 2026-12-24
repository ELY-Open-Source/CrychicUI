package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StoriesOptions tune a Stories.
type StoriesOptions struct {
	// Every is a slide's time; zero gives 5 s.
	Every time.Duration
	// Height of a slide; zero gives the default.
	Height float32
}

// Stories advances slides under segment bars; a tap skips.
func Stories[T any, K comparable](label string, items []T, key func(T) K, at *ui.Signal[K], slide func(item T), o StoriesOptions) ui.Element {
	if label == "" || len(items) == 0 || slide == nil || o.Every < 0 {
		panic(fmt.Sprintf("media: Stories %q needs a label, slides, a builder and a time not negative", label))
	}
	shown := slides("Stories", label, items, key, at)
	if o.Every == 0 {
		o.Every = 5 * time.Second
	}
	height, rtl, c := size("Stories", label, o.Height, 80), mirrored(), ui.Current()
	root := ui.ButtonBase().BaseStyle(s.Direction(s.Vertical)).Label(label).Style(wide, s.Height(height), s.Radius(kit.Radius(1)), clip, sunk)
	step := func(by int, event string) {
		now := place(items, key, at.Peek())
		to := max(0, min(len(items)-1, now+by))
		if to == now {
			return
		}
		at.Set(key(items[to]))
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Stories", event, "index", to)
	}
	back, skip := func() { step(-1, "back") }, func() { step(1, "skipped") }
	sideways(root, rtl, back, skip)
	root.OnShortcut(0, ui.KeyEnter, skip).OnShortcut(0, ui.KeySpace, skip)
	x := float32(-1)
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 {
			x = ev.X
		}
	})
	root.OnClick(func() {
		w, hit := root.LayoutBounds().W, x
		x = -1
		if hit >= 0 && (!rtl() && hit < w/3 || rtl() && hit > w*2/3) {
			back()
		} else {
			skip()
		}
	})
	run := paced(root, "Stories", items, key, at, shown, o.Every, false)
	return root.Children(func() {
		sliding(shown, height, func(i int) { slide(items[i]) })
		ui.Box().BaseStyle(line, s.Gap(4), s.Padding(8)).Style(absolute, s.Left(0), s.Right(0), s.Top(0)).Children(func() {
			for i := range items {
				ui.Box().BaseStyle(s.Height(3)).Style(share, pill, clip, s.Background(func() s.Color { return bright(c.Theme()).Alpha(0.35) })).Children(func() {
					ui.Box().Style(s.Height(s.Fill), pill, s.Background(ink()), s.Width(percent(func() float32 {
						if i == shown() {
							return run.Get()
						}
						return unit(i < shown())
					})))
				})
			}
		})
	})
}
