package choice

import (
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	shake = []ui.Keyframe{
		{Value: 0}, {At: 60 * time.Millisecond, Value: -6}, {At: 120 * time.Millisecond, Value: 6},
		{At: 180 * time.Millisecond, Value: -4}, {At: 240 * time.Millisecond, Value: 4}, {At: 300 * time.Millisecond, Value: 0},
	}
	pickLook = s.Of(round, s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

// PickNOptions tune a PickN.
type PickNOptions struct {
	// Refused runs when a choice past n is refused.
	Refused func()
}

// PickN is chips limited to n; extra choices shake.
func PickN[V ui.ListValue[string]](label string, list V, n int, selected *ui.Signal[[]string], o PickNOptions) ui.Element {
	const bad = "PickN needs a label and 1 <= n <= options, selection within n"
	items := options("PickN", list)
	subset("PickN", items, selected)
	if label == "" || n < 1 {
		panic("choice: " + bad)
	}
	needs(func() bool { return n <= len(items()) && len(selected.Get()) <= n }, bad)
	root := ui.Row().Label(label).FocusGroup(ui.Horizontal).BaseStyle(across, s.Wrap(true), s.Gap(8))
	return root.Children(func() {
		ui.For(items, same, func(option string) {
			x := ui.NewAnimated(0, ui.Animation{})
			chip := ui.ButtonBase().Role(ui.RoleToggleButton).Checked(holds(selected, option)).Label(option).OnClick(func() {
				now := selected.Peek()
				if len(now) >= n && !slices.Contains(now, option) {
					x.Play(shake)
					sound.Play(sound.Error)
					kit.Log("PickN", "refused", "limit", n)
					if o.Refused != nil {
						o.Refused()
					}
					return
				}
				selected.Set(flip(now, option))
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("PickN", "toggled", "count", len(selected.Peek()))
			}).BaseStyle(pill).Style(pickLook, ui.LivePose(ui.AnimatedPose{X: x}))
			kit.Press(chip).Children(func() { ui.Text(option).Style(single) })
		})
	})
}
