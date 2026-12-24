package input

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	chipBase = s.Of(across, s.Gap(4), s.Padding(4, 8))
	chipLook = s.Of(s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
	// gliding moves and resizes a row as its neighbors change.
	gliding = ui.Animate(&ui.Transition{Animation: ui.Smooth, Position: true, Size: true})
)

// each keeps one row an index; texts may repeat.
func each[T any](list *ui.Signal[[]T], row func(i int)) {
	ui.For(func() []int {
		at := make([]int, len(list.Get()))
		for i := range at {
			at[i] = i
		}
		return at
	}, func(i int) int { return i }, row)
}

// item reads row i, zero as the row goes.
func item[T any](list *ui.Signal[[]T], i int) (v T) {
	if all := list.Get(); i < len(all) {
		return all[i]
	}
	return v
}

// put sets row i in a copy of the list.
func put[T any](list *ui.Signal[[]T], i int, v T) {
	all := slices.Clone(list.Peek())
	all[i] = v
	list.Set(all)
}

// push appends to a copy of the list.
func push[T any](list *ui.Signal[[]T], v T) { list.Set(append(slices.Clip(list.Peek()), v)) }

// drop removes row i from a copy of the list.
func drop[T any](list *ui.Signal[[]T], i int) {
	list.Set(slices.Delete(slices.Clone(list.Peek()), i, i+1))
}

// has reports whether the list holds anything.
func has[T any](list *ui.Signal[[]T]) func() bool {
	return func() bool { return len(list.Get()) > 0 }
}

// wrapped is a row of chips that wraps.
func wrapped() ui.Element {
	return ui.Box().BaseStyle(across, s.Gap(8)).Style(filled, s.Wrap(true))
}

// cardButton is a bordered button with an icon and text.
func cardButton(mark, label string, pad s.Attr, cue sound.Cue, fn func()) ui.Element {
	b := ui.ButtonBase().Label(label).BaseStyle(buttonBase, s.Gap(4), pad).
		Style(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(kit.Radius(1)))
	return kit.OnClick(kit.Press(b), cue, fn).Children(func() {
		glyph(icon.Must(mark))
		ui.Text(label)
	})
}
