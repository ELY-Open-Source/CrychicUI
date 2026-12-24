package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChatWindowOptions tune a ChatWindow and its parts.
type ChatWindowOptions struct {
	// Height of the list, read once; zero gives the default.
	Height   float32
	Avatar   func() *ui.Bitmap
	Header   ChatHeaderOptions
	Composer ComposerOptions
}

// ChatWindow joins a header, a message list and a composer.
func ChatWindow[S ui.StringValue, V ui.ListValue[Message]](name string, status S, list V, onSend func(text string), o ChatWindowOptions) ui.Element {
	const bad = "chat: ChatWindow needs a name, a status and a send func"
	state := filledText(status, bad, name)
	if onSend == nil {
		panic(bad)
	}
	need("ChatWindow", "list", list)
	read := kit.List[Message](list)
	said := ui.NewMemoFunc(func() []Message {
		all := read()
		messages("ChatWindow", all)
		return all
	}, nil)
	said.Peek()
	size("ChatWindow", o.Height)
	tell := func(fn func(), event string) func() {
		return func() {
			kit.Log("ChatWindow", event)
			if fn != nil {
				fn()
			}
		}
	}
	o.Header.OnVoice, o.Header.OnVideo = tell(o.Header.OnVoice, "voice"), tell(o.Header.OnVideo, "video")
	o.Composer.OnAttach = tell(o.Composer.OnAttach, "attach")
	root := ui.Column().Style(filled, bordered, rounded(), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(name)
	return root.Children(func() {
		ChatHeader(name, state, o.Avatar, o.Header)
		MessageList(name, said, MessageListOptions{Height: o.Height}).Style(s.Grow(1))
		Composer(ui.NewSignal(""), onSend, o.Composer).OnChange(func() { root.SetChanged() })
	})
}
