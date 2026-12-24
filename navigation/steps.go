package navigation

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stepBase = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.NoShrink(true), s.Gap(6))
	stepDot  = s.Of(center, s.Size(32, 32))
	stepLine = s.Margin(15, 4, 0, 4)
	dotLook  = s.Of(snappy, round, muted, s.BorderWidth(2), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background))
	dotOn    = s.Of(accent, s.BorderColor(s.Palette.Accent))
	dotDone  = s.Of(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	named    = s.Of(snappy, muted)
	namedOn  = s.TextColor(s.Palette.Text)
	lineLook = s.Of(round, s.Overflow(s.Clip), s.Background(s.Palette.Border))
)

// stepped is a step's dot: its number, or a check.
func stepped(dot s.Attr, number string, size float32, done, on func() bool) {
	ui.Box().BaseStyle(dot).Style(dotLook, s.When(on, dotOn), s.When(done, dotDone)).Children(func() {
		ui.Show(done, func() { glyph("check") }, func() { ui.Text(number).Style(bold, s.FontSize(kit.Rem(size))) })
	})
}

// filling grows a line's accent part while on.
func filling(on func() bool) {
	k := follow(on, ui.Smooth)
	ui.Box().Style(s.Grow(func() float32 { return share(k) }), s.AlignSelf(s.Stretch), s.Background(s.Palette.Accent))
	ui.Box().Style(s.Grow(func() float32 { return 1 - share(k) }))
}

// place follows the index of the ID at holds.
func place(ids []string, at *ui.Signal[string]) func() int {
	return func() int { return slices.Index(ids, at.Get()) }
}

// Steps are numbered steps joined by filling lines.
func Steps(label string, steps []string, current *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("navigation: Steps %q needs two steps and a current one", label)
	if label == "" || len(steps) < 2 || current == nil {
		panic(bad)
	}
	kit.Unique(steps, same, who("Steps", label))
	oneOf(bad, steps, current)
	at := place(steps, current)
	root := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start)).Style(fill).FocusGroup(ui.Horizontal).Label(label)
	return root.Children(func() {
		for i, name := range steps {
			if i > 0 {
				ui.Row().BaseStyle(across, stepLine).Style(lineLook, s.Grow(1), s.Height(2)).
					Children(func() { filling(func() bool { return i <= at() }) })
			}
			on := func() bool { return i == at() }
			b := kit.Press(ui.ButtonBase().Label(name).Checked(on).BaseStyle(stepBase))
			kit.OnClick(b, sound.Select, choose(root, "Steps", current, name, i)).Children(func() {
				stepped(stepDot, strconv.Itoa(i+1), 1, func() bool { return i < at() }, on)
				ui.Text(name).Style(named, single, s.FontSize(kit.Rem(0.85)), s.When(on, namedOn))
			})
		}
	})
}
