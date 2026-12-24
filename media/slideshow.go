package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlideshowOptions tune a Slideshow.
type SlideshowOptions struct {
	// Every is a slide's time; zero gives 4 s.
	Every time.Duration
	// Height of a slide; zero gives the default.
	Height float32
}

// Slideshow advances slides on a timer under a progress bar.
func Slideshow[T any, K comparable](label string, items []T, key func(T) K, at *ui.Signal[K], slide func(item T), o SlideshowOptions) ui.Element {
	if label == "" || len(items) == 0 || slide == nil || o.Every < 0 {
		panic(fmt.Sprintf("media: Slideshow %q needs a label, slides, a builder and a time not negative", label))
	}
	shown := slides("Slideshow", label, items, key, at)
	if o.Every == 0 {
		o.Every = 4 * time.Second
	}
	height := size("Slideshow", label, o.Height, 48)
	root := group(ui.Column(), label).BaseStyle(s.Gap(8)).Style(wide)
	run := paced(root, "Slideshow", items, key, at, shown, o.Every, true)
	return root.Children(func() {
		ui.Box().Style(wide, s.Height(height), s.Radius(kit.Radius(1)), clip, sunk).Children(func() {
			sliding(shown, height, func(i int) { slide(items[i]) })
		})
		ui.Box().BaseStyle(s.Height(4)).Style(wide, pill, clip, s.Background(s.Palette.Border)).Children(func() {
			ui.Box().Style(s.Height(s.Fill), pill, s.Background(s.Palette.Accent), s.Width(percent(run.Get)))
		})
	})
}

// sliding slides between items in a set height.
func sliding(shown func() int, height func() float32, slide func(i int)) {
	kit.Slide(shown, func(i int) {
		ui.Box().Style(wide, s.Height(height)).Children(func() { slide(i) })
	}).Style(wide)
}
