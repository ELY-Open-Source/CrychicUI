package display

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AvatarGroupItem is one person of an AvatarGroup.
type AvatarGroupItem struct{ ID, Name string }

// AvatarGroupOptions tune an AvatarGroup.
type AvatarGroupOptions struct {
	// Max is how many avatars show before "+N".
	Max int
}

var (
	groupBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start))
	groupFace = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Background))
	groupMore = s.Of(s.Padding(2, 4), s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border))
)

// AvatarGroup overlaps avatars and spreads them on hover.
func AvatarGroup[V ui.ListValue[AvatarGroupItem]](names V, o AvatarGroupOptions) ui.Element {
	if empty[AvatarGroupItem](names) {
		panic("display: AvatarGroup needs names")
	}
	if o.Max == 0 {
		o.Max = 3
	}
	if o.Max < 1 {
		panic("display: AvatarGroup Max must be positive")
	}
	all := follow("AvatarGroup", names, func(it AvatarGroupItem) string { return it.ID })
	hovered, apart, over := ui.NewSignal(false), kit.Space(1), kit.Space(2)
	overlap := ui.AnimateTo(func() float32 {
		if hovered.Get() {
			return apart()
		}
		return -over()
	}, ui.Snappy)
	return ui.Box().BaseStyle(groupBase).OnHover(hovered.Set).Children(func() {
		ui.For(func() []string {
			ids := all.Get().ids
			return ids[:min(o.Max, len(ids))]
		}, same, func(id string) {
			at := find(all, id)
			avatarCircle(func() string { return at().item.Name }, nil, 32).Style(groupFace, s.MarginLeft(func() float32 {
				if at().index == 0 {
					return 0
				}
				return overlap.Get()
			}))
		})
		more := func() int { return len(all.Get().ids) - o.Max }
		ui.Show(func() bool { return more() > 0 }, func() {
			kit.Muted(func() string { return "+" + strconv.Itoa(more()) }).BaseStyle(groupMore).Style(s.MarginLeft(overlap.Get))
		})
	})
}
