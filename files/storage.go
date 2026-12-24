package files

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StoragePart is one type's storage use.
type StoragePart struct {
	// ID stays the same for the life of a part.
	ID, Name string
	Bytes    int64
}

// StorageOptions word the totals and the free part.
type StorageOptions struct {
	Of, Free string
}

var growing = []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

// Storage shows usage by type as a growing stacked bar.
func Storage[V ui.ListValue[StoragePart]](label string, parts V, total func() int64, o StorageOptions) ui.Element {
	bad := fmt.Sprintf("files: Storage %q needs parts and a positive total", label)
	if total == nil {
		panic(bad)
	}
	room := checked(total, func(n int64) bool { return n > 0 }, bad)
	all := follow("Storage", label, bad, parts, func(p StoragePart) string { return p.ID }, func(now []StoragePart) {
		used, seen := int64(0), map[string]bool{}
		for _, part := range now {
			if part.Name == "" || seen[part.Name] || part.Bytes < 0 || part.Bytes > room.Get()-used {
				panic(fmt.Sprintf("files: Storage %q needs unique named parts within the total", label))
			}
			seen[part.Name] = true
			used += part.Bytes
		}
	})
	def(&o.Of, "of")
	def(&o.Free, "Free")
	used := func() int64 {
		t, n := all.Get(), int64(0)
		for _, part := range t.at {
			n += part.Bytes
		}
		return n
	}
	share := func(bytes int64) float64 { return float64(bytes) / float64(room.Get()) }
	percent := func(bytes func() int64) func() string {
		return func() string { return strconv.Itoa(int(100*share(bytes())+0.5)) + "%" }
	}
	root, stagger := card().Role(ui.RoleGroup).Label(label), kit.Stagger()
	return root.Children(func() {
		kit.CardHead("hard-drive", label, func() {
			kit.Numeric(percent(used)).Style(s.FontSize(kit.Rem(0.75)), bold, s.TextColor(s.Palette.Accent))
		})
		ui.Column().BaseStyle(s.Gap(12), s.Padding(12)).Style(filled).Children(func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(6)).Children(func() {
				sizeText(used, 1.4, bold, s.TextColor(s.Palette.Text))
				muted(o.Of, 0.85)
				sizeText(room.Get, 0.85)
			})
			grow := ui.Keyframes(growing)
			bar := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Height(12)).Style(filled, round, s.Overflow(s.Clip), s.Background(s.Palette.Surface))
			bar.Role(ui.RoleMeter).Label(label).Range(0, 1, func() float64 { return share(used()) }).Children(func() {
				rows(all, func(id string, now *ui.Memo[StoragePart]) {
					size := ui.AnimateTo(func() float32 { return float32(share(now.Get().Bytes)) }, ui.Smooth)
					width := func() s.Length { return s.Percent(100 * size.Get() * grow.Get()) }
					ui.Box().Style(s.Height(s.Fill), whole, s.Width(width)).Children(func() {
						ui.Box().Style(s.Height(s.Fill), s.MarginRight(2), s.Background(partInk(all, id)))
					})
				})
			})
			ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
				row := func(name func() string, bytes func() int64, ink func() s.Color) {
					stagger(ui.Box().BaseStyle(across, s.Gap(8)).Style(filled)).Children(func() {
						ui.Box().BaseStyle(s.Size(10, 10)).Style(whole, round, s.Background(ink))
						text(name, 0.85, grown, single)
						sizeText(bytes, 0.8)
						kit.Numeric(percent(bytes)).BaseStyle(s.Width(40)).
							Style(s.FontSize(kit.Rem(0.75)), s.TextColor(s.Palette.TextMuted), whole, s.TextAlign(s.End))
					})
				}
				rows(all, func(id string, now *ui.Memo[StoragePart]) {
					row(func() string { return now.Get().Name }, func() int64 { return now.Get().Bytes }, partInk(all, id))
				})
				row(fixed(o.Free), func() int64 { return room.Get() - used() }, fixed(s.Palette.Border))
			})
		})
	})
}

// partInk is the color of an item by place.
func partInk[T any](all *ui.Memo[table[T]], id string) func() s.Color {
	last := 0
	return func() s.Color {
		if i := all.Get().place(id); i >= 0 {
			last = i
		}
		return inks[last%len(inks)]
	}
}
