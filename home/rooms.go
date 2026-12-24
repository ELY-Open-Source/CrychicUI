package home

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Room is one tab; On counts devices switched on.
type Room struct {
	ID, Name, Icon string
	On             int
}

// RoomsOptions word the tabs; On takes the count.
type RoomsOptions struct{ Label, On string }

var (
	roomBase = s.Of(row, s.Justify(s.Center), s.Padding(8, 14))
	roomLook = s.Of(kept, pill, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text),
		s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

// Rooms picks a room from a tab strip; cue Select.
func Rooms[V ui.ListValue[Room]](rooms V, picked *ui.Signal[string], o RoomsOptions) ui.Element {
	def(&o.Label, "Rooms")
	def(&o.On, "%d on")
	text := fmt.Sprintf("home: Rooms %q needs rooms and a picked name among them", o.Label)
	read := kit.List[Room](rooms)
	if read == nil || picked == nil {
		panic(text)
	}
	id := func(r Room) string { return r.ID }
	list := listed(read, id, fmt.Sprintf("home: Rooms %q", o.Label), func(all []Room) {
		for _, r := range all {
			if r.Icon == "" || r.On < 0 {
				panic(fmt.Sprintf("home: Rooms room %q needs an icon and an on count of 0 or more", r.Name))
			}
		}
		if !slices.Contains(column(all, id), picked.Get()) {
			panic(text)
		}
		unique("Rooms", column(all, func(r Room) string { return r.Name }))
	})
	root := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled).Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8), s.Padding(4, 0)).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, room func() Room) {
				on := func() bool { return picked.Get() == id }
				b := kit.Press(ui.ButtonBase().BaseStyle(roomBase).Style(roomLook).Label(func() string { return room().Name }).Checked(on))
				b.OnClick(func() {
					if picked.Peek() == id {
						return
					}
					picked.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Rooms", "picked", "index", slices.IndexFunc(list.all.Peek(), func(r Room) bool { return r.ID == id }))
				})
				stagger(b).Children(func() { roomTab(room, on, o.On) })
			})
		})
	})
}

// roomTab is a tab's icon, name and count.
func roomTab(room func() Room, on func() bool, count string) {
	ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(room().Icon) }).Style(s.Size(16, 16), kept)
		word(func() string { return room().Name }, 0.8).Style(bold)
		ui.Show(func() bool { return room().On > 0 }, func() {
			kit.Numeric(func() string { return fmt.Sprintf(count, room().On) }).BaseStyle(s.Padding(0, 6)).
				Style(s.FontSize(kit.Rem(0.66)), kept, pill, s.Background(pick(on, s.Palette.Background.Alpha(0.2), s.Palette.SurfaceHover)))
		})
	})
}
