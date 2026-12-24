package chat

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	pickerBase = s.Of(across, s.Gap(2), s.Padding(4))
	pickerLook = s.Of(hugged, pill, bordered, floating, s.Background(s.Palette.Background))
	faceLook   = s.Of(pill, hovering, s.Checked(s.Background(s.Palette.Accent.Alpha(0.15))))
	growing    = s.Of(ui.Animate(&ui.Transition{Animation: ui.Bouncy}), s.GroupHover(s.Scale(1.25)))
)

// ReactionPicker is a row of emoji; it scales in.
func ReactionPicker(label string, emoji []string, picked *ui.Signal[string]) ui.Element {
	if label == "" || len(emoji) == 0 || picked == nil {
		panic(fmt.Sprintf("chat: ReactionPicker %q needs a label, emoji and a choice", label))
	}
	if slices.Contains(emoji, "") {
		panic(fmt.Sprintf("chat: ReactionPicker %q emoji must not be empty", label))
	}
	root := ui.Box().BaseStyle(pickerBase).Style(pickerLook).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	return kit.Arrive(root, kit.From{Scale: 0.8, Fade: 1}, 0).Children(func() {
		for i, e := range emoji {
			pressable(roundBase, e, faceLook).Group().Checked(func() bool { return picked.Get() == e }).OnClick(func() {
				// Every click is a pick, also the same one again.
				picked.Set(e)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("ReactionPicker", "picked", "index", i)
			}).Children(func() { ui.Text(e).Style(growing, rem(1.2)) })
		}
	})
}
