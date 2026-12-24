package chat

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChatSearchOptions tune a ChatSearch.
type ChatSearchOptions struct {
	Placeholder, Empty string
}

var (
	hitsBase = s.Of(s.Overflow(s.Scroll), s.MaxHeight(240), s.Gap(2))
	hitBase  = s.Of(kept, s.Align(s.Stretch), s.Gap(2), s.Padding(6, 8))
)

// ChatSearch finds messages; a click on one jumps to it.
func ChatSearch[V ui.ListValue[Message]](label string, list V, query, jump *ui.Signal[string], o ChatSearchOptions) (root, field ui.Element) {
	read := kit.List[Message](list)
	if label == "" || query == nil || jump == nil {
		panic(fmt.Sprintf("chat: ChatSearch %q needs a label, a query and a jump", label))
	}
	need(fmt.Sprintf("ChatSearch %q", label), "list", list)
	said := listed(read, messageID, fmt.Sprintf("chat: ChatSearch %q", label), func(all []Message) { messages("ChatSearch", all) })
	def(&o.Placeholder, "Search messages")
	def(&o.Empty, "No messages match")
	q := ui.NewMemo(func() string { return strings.ToLower(strings.TrimSpace(query.Get())) })
	hits := said.where(func(m Message) bool { return q.Get() != "" && strings.Contains(strings.ToLower(m.Text), q.Get()) })
	write := hours()
	root = ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		field = input.SearchInput(query, input.SearchInputOptions{Placeholder: o.Placeholder})
		ui.Show(func() bool { return q.Get() != "" && hits.empty() }, func() {
			kit.Arrive(kit.Muted(o.Empty).BaseStyle(s.Padding(8)), fadingIn, 0)
		})
		ui.Show(func() bool { return !hits.empty() }, func() {
			ui.ScrollView().BaseStyle(hitsBase).Style(filled).FocusGroup(ui.Vertical).Children(func() {
				arrive := staggered(kit.From{Y: 4, Fade: 1}, 20*time.Millisecond)
				hits.each(func(id string, m func() Message) {
					text := func() string { return m().Text }
					arrive(pressable(hitBase, text, filled, hovering, rounded())).OnClick(func() {
						// Every click is a jump, also to the same message.
						jump.Set(id)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("ChatSearch", "jumped", "index", said.index(id), "hits", len(hits.all.Peek()))
					}).Children(func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8)).Style(filled).Children(func() {
							ui.Text(func() string { return m().Sender }).Style(bold, restLine, rem(0.8))
							note(func() string { return write(m().At) }, 0.75).Style(kept)
						})
						ui.Text(text).Style(oneLine, rem(0.9))
					})
				})
			})
		})
	})
	return root, field
}
