package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Role is one assignable role; Icon is optional.
type Role struct {
	ID, Name, Description, Icon string
}

var ringLook = s.Of(kept, pill, eased, s.BorderColor(s.Palette.Border))

// RoleSelect picks a role with its description; cue Select.
func RoleSelect[V ui.ListValue[Role]](label string, roles V, chosen *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("account: RoleSelect %q needs a label, roles and a choice", label)
	read := kit.List[Role](roles)
	if label == "" || read == nil || chosen == nil {
		panic(bad)
	}
	all := listed("RoleSelect", read, func(r Role) string { return r.ID }, func(list []Role) {
		if len(list) == 0 {
			panic(bad)
		}
		for _, r := range list {
			if r.Description == "" {
				panic(fmt.Sprintf("account: RoleSelect %q role %q needs a description", label, r.Name))
			}
		}
		unique("RoleSelect", column(list, func(r Role) string { return r.Name }))
	})
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleRadioGroup).Label(label)
	return root.Children(func() {
		kit.Muted(label).Style(size(0.78), bold)
		stagger := kit.Stagger()
		all.each(func(id string, item func() Role) {
			on := func() bool { return chosen.Get() == id }
			b := kit.Press(ui.ButtonBase().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12), s.Padding(12)).
				Role(ui.RoleRadio).Label(func() string { return item().Name }).Checked(on).
				Style(filled, rounded(1), plain, edged, chosenTint))
			choose(root, b, chosen, id, sound.Select, func() { kit.Log("RoleSelect", "selected", "index", all.index(id)) })
			stagger(b).Children(func() {
				tile(func() string {
					mark := item().Icon
					def(&mark, "user")
					return mark
				}, pick(on, s.Palette.Accent, s.Palette.TextMuted), 9)
				lines(func() {
					headline(func() string { return item().Name }).Style(size(0.88))
					kit.Muted(func() string { return item().Description }).Style(size(0.78), filled)
				})
				ui.Box().BaseStyle(middle, s.Size(20, 20)).Style(ringLook, s.BorderWidth(kit.Space(0.5)),
					s.When(on, s.BorderColor(s.Palette.Accent))).Children(func() {
					k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
					ui.Box().BaseStyle(s.Size(10, 10)).Style(pill, s.Background(s.Palette.Accent),
						s.Opacity(func() float32 { return unit(k.Get() > 0) }),
						ui.LivePose(ui.AnimatedPose{Scale: k}))
				})
			})
		})
	})
}
