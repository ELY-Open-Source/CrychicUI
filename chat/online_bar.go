package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OnlineBar shows avatars of who is online; new ones pop.
func OnlineBar[V ui.ListValue[Member]](label string, people V) ui.Element {
	bad := fmt.Sprintf("chat: OnlineBar %q needs a label and names", label)
	read := kit.List[Member](people)
	if label == "" || read == nil {
		panic(bad)
	}
	online := listed(read, memberID, fmt.Sprintf("chat: OnlineBar %q", label), func(all []Member) {
		if len(all) == 0 {
			panic(bad)
		}
		seen := map[string]bool{}
		for _, m := range all {
			if m.Name == "" || seen[m.Name] {
				panic(fmt.Sprintf("chat: OnlineBar %q names must be unique and not empty", label))
			}
			seen[m.Name] = true
		}
	})
	root := ui.Box().BaseStyle(across, s.Gap(4)).Style(hugged).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		online.each(func(_ string, member func() Member) {
			kit.Arrive(ui.Box(), kit.From{Scale: 0.5, Fade: 1}, 0).Children(func() {
				display.AvatarStatus(func() string { return member().Name }, nil, func() display.PresenceStatus { return display.PresenceOnline })
			})
		})
	})
}
