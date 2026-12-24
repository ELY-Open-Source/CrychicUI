package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeroOptions word the hero.
type HeroOptions struct {
	// Eyebrow follows; it shows above the title.
	Eyebrow func() string
}

// Hero is a headline with two actions; cue Tap.
func Hero[V ui.StringValue](title string, text V, primary, secondary string, onPrimary, onSecondary func(), o HeroOptions) ui.Element {
	if blank(title) || blank(primary) || blank(secondary) || primary == secondary || onPrimary == nil || onSecondary == nil {
		panic(fmt.Sprintf("marketing: Hero %q needs a title and two different actions", title))
	}
	eyebrow, more := orZero(o.Eyebrow), str(text)
	rise := func(e ui.Element, i int) ui.Element {
		return kit.Arrive(e, kit.From{Y: 16, Fade: 1}, time.Duration(i)*90*time.Millisecond)
	}
	press := func(b ui.Element, first bool, act func()) {
		kit.OnClick(b, sound.Tap, func() {
			kit.Log("Hero", "action", "primary", first)
			act()
		})
	}
	root := card(s.Gap(16), s.Padding(40, 24), s.Align(s.Center)).
		Style(s.Background(mixed(s.Palette.Background, s.Palette.Accent, 0.05)))
	return root.Children(func() {
		ui.Show(func() bool { return eyebrow() != "" }, func() {
			tag := ui.Box().BaseStyle(across, s.Gap(6), s.Padding(4, 12)).
				Style(kept, pill, accented, s.Background(s.Palette.Accent.Alpha(0.12)))
			rise(tag, 0).Children(func() {
				glyph("sparkles", 14)
				say(eyebrow, 0.74, bold, kept, line).BaseStyle(s.MaxWidth(280))
			})
		})
		rise(say(title, 1.9, bold, midText), 1)
		ui.Show(func() bool { return more() != "" }, func() { rise(mute(more, 0.95, midText).BaseStyle(s.MaxWidth(480)), 2) })
		rise(ui.Box().BaseStyle(wrapping, s.Gap(8), s.Justify(s.Center), s.Padding(8, 0, 0, 0)), 3).Children(func() {
			press(action(primary, "arrow-right", true, 60), true, onPrimary)
			press(action(secondary, "", false, 60), false, onSecondary)
		})
	})
}
