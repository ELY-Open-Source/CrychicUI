package choice

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	filterBase = s.Of(pill, s.Gap(4))
	filterLook = s.Of(round, s.Background(s.Palette.Background), s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent), s.BorderColor(s.Palette.Accent.Alpha(0.4))))
)

// FilterChips is chips choosing several, with a rolling count.
func FilterChips[V ui.ListValue[string]](label string, list V, selected *ui.Signal[[]string]) ui.Element {
	name := who("FilterChips", label)
	items := options(name, list)
	subset(name, items, selected)
	if label == "" {
		panic("choice: " + name + " needs a label")
	}
	root := ui.Column().BaseStyle(s.Gap(8))
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Children(func() {
			ui.Text(label).Style(bold)
			kit.Numeric(func() string { return strconv.Itoa(len(selected.Get())) }).Style(s.TextColor(s.Palette.TextMuted))
		})
		ui.Row().Label(label).FocusGroup(ui.Horizontal).BaseStyle(across, s.Wrap(true), s.Gap(8)).Children(func() {
			ui.For(items, same, func(option string) {
				on := holds(selected, option)
				chip := toggled(ui.RoleToggleButton, on, func() {
					selected.Set(flip(selected.Peek(), option))
					root.SetChanged()
					kit.Log("FilterChips", "toggled", "count", len(selected.Peek()))
				}).Label(option).BaseStyle(filterBase).Style(filterLook)
				kit.Press(chip).Children(func() {
					w := follow(on, ui.Snappy)
					ui.Icon(icon.Must("check")).Style(small, s.Width(func() float32 { return max(16*w.Get(), 0) }),
						s.Opacity(func() float32 { return min(max(w.Get(), 0), 1) }))
					ui.Text(option).Style(single)
				})
			})
		})
	})
}
