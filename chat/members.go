package chat

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Member is one person of a chat.
type Member struct{ ID, Name string }

func memberID(m Member) string { return m.ID }

// MembersOptions name the two groups.
type MembersOptions struct {
	Online, Offline string
}

var (
	groupBase  = s.Padding(4, 8)
	memberBase = s.Of(across, kept, s.Gap(8), s.Padding(6, 8))
)

// Members lists online and offline groups; a tap picks one.
func Members[A, B ui.ListValue[Member]](label string, online A, offline B, chosenID *ui.Signal[string], o MembersOptions) ui.Element {
	bad := fmt.Sprintf("chat: Members %q needs a label, members and a choice or -1", label)
	here, away := kit.List[Member](online), kit.List[Member](offline)
	if label == "" || here == nil || away == nil || chosenID == nil {
		panic(bad)
	}
	all := listed(func() []Member { return slices.Concat(here(), away()) }, memberID, fmt.Sprintf("chat: Members %q", label), func(all []Member) {
		if len(all) == 0 || !offers(all, memberID, chosenID.Get()) {
			panic(bad)
		}
		for _, m := range all {
			if m.Name == "" {
				panic(fmt.Sprintf("chat: Members %q names must not be empty", label))
			}
		}
	})
	def(&o.Online, "Online")
	def(&o.Offline, "Offline")
	root := ui.Column().BaseStyle(rowsBase).Style(filled).FocusGroup(ui.Vertical).Role(ui.RoleGroup).Label(label)
	group := func(title string, read func() []Member, dot s.Color, look ...s.Attr) {
		part := list[Member]{ui.NewMemoFunc(read, nil), memberID}
		ui.Show(func() bool { return !part.empty() }, func() {
			kit.Muted(func() string { return title + " · " + strconv.Itoa(len(part.all.Get())) }).BaseStyle(groupBase).Style(bold, rem(0.75))
		})
		part.each(func(id string, member func() Member) {
			name := func() string { return member().Name }
			pressable(memberBase, name, filled, chosen, rounded()).Style(look...).Checked(func() bool { return chosenID.Get() == id }).OnClick(func() {
				if chosenID.Peek() == id {
					return
				}
				chosenID.Set(id)
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Members", "picked", "index", all.index(id))
			}).Children(func() {
				ui.Box().BaseStyle(dotBase).Style(kept, pill, s.Background(dot))
				ui.Text(name).Style(restLine)
			})
		})
	}
	return root.Children(func() {
		group(o.Online, here, s.Palette.Success)
		group(o.Offline, away, s.Palette.TextMuted, s.Opacity(0.55))
	})
}
