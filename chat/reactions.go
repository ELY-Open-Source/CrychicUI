package chat

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Reaction is an emoji count; Mine when I gave it.
type Reaction struct {
	ID, Emoji string
	Count     int
	Mine      bool
}

var (
	reactionsBase = s.Of(across, s.Wrap(true), s.Gap(4))
	reactionBase  = s.Of(across, kept, s.Gap(4), s.Padding(2, 8))
	reactionLook  = s.Of(pill, bordered, surface, hovering,
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.12)), s.BorderColor(s.Palette.Accent)))
	popped = []ui.Keyframe{{Value: 1.4}, {At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}
)

// Reactions shows emoji counts; a tap toggles mine.
func Reactions(label string, items *ui.Signal[[]Reaction]) ui.Element {
	bad := fmt.Sprintf("chat: Reactions %q needs a label and items", label)
	if label == "" || items == nil {
		panic(bad)
	}
	given := listed(items.Get, func(r Reaction) string { return r.ID }, fmt.Sprintf("chat: Reactions %q", label), func(all []Reaction) {
		if len(all) == 0 {
			panic(bad)
		}
		for _, r := range all {
			if r.Emoji == "" || r.Count < 0 || r.Mine && r.Count == 0 {
				panic(fmt.Sprintf("chat: Reactions %q items need an emoji and a count covering Mine", label))
			}
		}
	})
	root := ui.Box().BaseStyle(reactionsBase).Style(hugged).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		given.each(func(id string, item func() Reaction) {
			emoji, scale := func() string { return item().Emoji }, ui.NewAnimated(1, ui.Animation{})
			pressable(reactionBase, emoji, reactionLook).Checked(func() bool { return item().Mine }).OnClick(func() {
				all, i := slices.Clone(items.Peek()), given.index(id)
				r := &all[i]
				r.Mine = !r.Mine
				if r.Mine {
					r.Count++
				} else {
					r.Count--
				}
				items.Set(all)
				scale.Play(popped)
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("Reactions", "toggled", "index", i, "mine", r.Mine)
			}).Children(func() {
				ui.Text(emoji).Style(ui.LivePose(ui.AnimatedPose{Scale: scale}))
				kit.Numeric(func() string { return strconv.Itoa(item().Count) }).Style(rem(0.85))
			})
		})
	})
}
