package chat

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestConversationList(t *testing.T) {
	items := ui.NewSignalFunc([]Conversation{
		{ID: "ana", Name: "Ana Reyes", Last: "See you", At: now, Unread: 2},
		{ID: "kai", Name: "Kai Mori", Last: "ok", At: now.Add(-time.Hour)},
		{ID: "team", Name: "Team", Last: "Standup moved", At: now.Add(-2 * time.Hour), Avatar: red},
	}, nil)
	selected, changed := ui.NewSignal(""), 0
	tt := open(t, func() { counts(ConversationList("Chats", items, selected), &changed) }, 500, 400)
	uitest.Settles(t, tt, "rows")
	if !tt.HasExactText("2") {
		t.Errorf("no unread count in %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Kai Mori")
	if selected.Peek() != "kai" || changed != 1 {
		t.Fatalf("selected %q changed %d", selected.Peek(), changed)
	}
	uitest.Click(t, tt, "Kai Mori")
	if changed != 1 {
		t.Error("reselecting reported a change")
	}
	uitest.Cues(t, before, sound.Select)
	selected.Set("team")
	items.Set([]Conversation{{ID: "team", Name: "Team", At: now, Unread: 7}, items.Peek()[0]})
	tt.Frame()
	if !tt.Checked("Team") || !tt.HasExactText("7") || tt.HasText("Kai Mori") || changed != 1 {
		t.Errorf("set from outside: texts %q changed %d", tt.Texts(), changed)
	}
	const bad = `chat: ConversationList "x" needs a label, items and a choice or -1`
	rejects(t, bad, func() { ConversationList("x", []Conversation(nil), selected) })
	rejects(t, bad, func() { ConversationList("x", items, ui.NewSignal("z")) })
	rejects(t, `chat: ConversationList "x" items need a name, a time and a count`, func() {
		ConversationList("x", []Conversation{{Name: "a"}}, ui.NewSignal(""))
	})
}

func TestChatSearch(t *testing.T) {
	list := sample()
	query, jump, changed, edits := ui.NewSignal(""), ui.NewSignal(""), 0, 0
	tt := open(t, func() {
		root, field := ChatSearch("Search", list, query, jump, ChatSearchOptions{})
		counts(root, &changed)
		counts(field, &edits)
	}, 500, 400)
	uitest.Rests(t, tt, "search")
	tt.Key(0, ui.KeyTab)
	tt.Type("lunch")
	if query.Peek() != "lunch" || edits == 0 {
		t.Fatalf("query %q edits %d", query.Peek(), edits)
	}
	uitest.Settles(t, tt, "hits")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Lunch at noon?")
	if jump.Peek() != "b" || changed != 1 {
		t.Errorf("jump %q changed %d", jump.Peek(), changed)
	}
	uitest.Click(t, tt, "Lunch at noon?")
	if changed != 2 {
		t.Errorf("changed %d after a second jump to the message", changed)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	query.Set("zzz")
	tt.Frame()
	uitest.Settles(t, tt, "empty")
	if !tt.HasText("No messages match") || tt.HasText("Lunch at noon?") {
		t.Errorf("texts %q", tt.Texts())
	}
	rejects(t, `chat: ChatSearch "x" needs a label, a query and a jump`, func() { ChatSearch("x", list, query, nil, ChatSearchOptions{}) })
	rejects(t, `chat: ChatSearch "x" requires non-nil list`, func() {
		ChatSearch("x", (*ui.Signal[[]Message])(nil), query, jump, ChatSearchOptions{})
	})
}

func TestPinned(t *testing.T) {
	clicked := 0
	jump := func() { clicked++ }
	tt := open(t, func() { Pinned("Ana", "Standup at 10", jump, PinnedOptions{}) }, 500, 200)
	uitest.Settles(t, tt, "bar")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Pinned message")
	if clicked != 1 {
		t.Errorf("clicked %d", clicked)
	}
	uitest.Cues(t, before, sound.Tap)
	rejects(t, `chat: Pinned "a" needs a sender and text`, func() { Pinned("a", "", jump, PinnedOptions{}) })
	rejects(t, `chat: Pinned "a" requires non-nil onJump`, func() { Pinned("a", "b", nil, PinnedOptions{}) })
}

func TestMessageMenu(t *testing.T) {
	action, changed := ui.NewSignal(MessageNone), 0
	tt := open(t, func() {
		counts(MessageMenu("Message", action, MessageMenuOptions{}, func() {
			shell(false).Children(func() { ui.Text("Can you review the deck?") })
		}), &changed)
	}, 500, 300)
	uitest.Rests(t, tt, "message")
	if _, ok := tt.Find("Reply"); ok {
		t.Error("menu shown before hover")
	}
	tt.MoveTo(uitest.Find(t, tt, "Can you review the deck?").Center())
	uitest.Settles(t, tt, "menu")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Reply")
	if action.Peek() != MessageReply || changed != 1 {
		t.Fatalf("action %d changed %d", action.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tap)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	uitest.Settles(t, tt, "menu")
	if _, ok := tt.Find("Reply"); ok {
		t.Error("menu stays after the pointer leaves")
	}
	rejects(t, `chat: MessageMenu "x" needs a label, a choice and content`, func() { MessageMenu("x", action, MessageMenuOptions{}, nil) })
	action.Set(MessageNone)
	short := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(150)).Children(func() {
			MessageMenu("Short", action, MessageMenuOptions{}, func() { ui.Text("Hi") })
		})
	}, 500, 400)
	uitest.Rests(t, short, "short message")
	short.MoveTo(uitest.Find(t, short, "Hi").Center())
	uitest.Settles(t, short, "menu")
	uitest.Click(t, short, "Reply")
	if action.Peek() != MessageReply {
		t.Errorf("short message: action %d, want %d", action.Peek(), MessageReply)
	}
}
