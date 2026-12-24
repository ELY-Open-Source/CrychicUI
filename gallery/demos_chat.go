package gallery

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/chat"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chatEntries = []Entry{
	{816, "Bubble", "chat", "A message bubble; mine sits right in accent.", demoChatBubble},
	{817, "MessageList", "chat", "Bubbles grouped by sender; new ones slide up.", demoMessageList},
	{818, "Composer", "chat", "A text area with attach and send; Enter sends.", demoComposer},
	{819, "Typing", "chat", "Three dots bouncing in a bubble.", demoTyping},
	{820, "Receipt", "chat", "Sent, delivered and read checks cross-fade.", demoReceipt},
	{821, "Reactions", "chat", "Emoji counts; a tap toggles yours.", demoReactions},
	{822, "ReactionPicker", "chat", "A row of emoji that scales in.", demoReactionPicker},
	{823, "ReplyQuote", "chat", "A quoted message; a click jumps to it.", demoReplyQuote},
	{824, "Thread", "chat", "A reply count opening a side thread.", demoThread},
	{825, "Attachment", "chat", "A file chip with its size.", demoAttachment},
	{826, "ImageMessage", "chat", "An image bubble that opens large.", demoImageMessage},
	{827, "VoiceMessage", "chat", "Play, a waveform and the time left.", demoVoiceMessage},
	{828, "LinkPreview", "chat", "A title, host and image card.", demoLinkPreview},
	{829, "SystemMessage", "chat", "A centered muted event line.", demoSystemMessage},
	{830, "DayDivider", "chat", "A day label between two lines.", demoDayDivider},
	{831, "ConversationList", "chat", "Avatar, name, last line, time and unread.", demoConversationList},
	{832, "ChatSearch", "chat", "Search over messages; a hit jumps.", demoChatSearch},
	{833, "Pinned", "chat", "A pinned message bar with jump.", demoPinned},
	{834, "MessageMenu", "chat", "Reply, copy, edit, delete on hover.", demoMessageMenu},
	{835, "EditedMessage", "chat", "An edited mark whose tip shows the time.", demoEditedMessage},
	{836, "DeletedMessage", "chat", "A deleted placeholder that fades in.", demoDeletedMessage},
	{837, "Mention", "chat", "A highlighted @name in text.", demoMention},
	{838, "QuickReplies", "chat", "Reply chips; the tapped one sends.", demoQuickReplies},
}

func init() { register(chatEntries...) }

// chatSample is a short talk ending at base.
func chatSample(base time.Time) []chat.Message {
	return []chat.Message{
		{ID: "build", Sender: "Ana", Text: "Morning! Did the build go through?", At: base.Add(-12 * time.Minute)},
		{ID: "lunch", Sender: "Ana", Text: "Lunch at noon?", At: base.Add(-11 * time.Minute)},
		{ID: "green", Sender: "me", Text: "Green on every runner. Noon works.", Mine: true, At: base.Add(-9 * time.Minute)},
		{ID: "deck", Sender: "Kai", Text: "Can you review the deck before then?", At: base.Add(-3 * time.Minute)},
	}
}

// chatMessage is a message that stays as it is.
func chatMessage(m chat.Message) func() chat.Message { return func() chat.Message { return m } }

// chatPhoto is one of the photos as an avatar.
func chatPhoto(i int) func() *ui.Bitmap { return func() *ui.Bitmap { return photos()[i] } }

// chatColumn is a demo's column, width wide with gap between.
func chatColumn(width, gap float32, content func()) {
	ui.Column().Style(s.Width(width), s.Gap(gap)).Children(content)
}

func demoChatBubble(log func(string)) {
	mine, base := ui.NewSignal(false), ui.Current().Now()
	chatColumn(360, 12, func() {
		chat.Bubble(func() chat.Message {
			return chat.Message{ID: "harbor", Sender: "Ana", Text: "The harbor shots came out well.", Mine: mine.Get(), At: base}
		}, chat.BubbleOptions{ShowTime: true})
		button.Outline("Flip side", func() {
			mine.Set(!mine.Peek())
			log(fmt.Sprintf("mine %v", mine.Peek()))
		})
	})
}

func demoMessageList(log func(string)) {
	c := ui.Current()
	list := ui.NewSignalFunc(chatSample(c.Now()), slices.Equal)
	add := func(m chat.Message) {
		n := len(list.Peek())
		m.ID, m.Text, m.At = fmt.Sprintf("new-%d", n), fmt.Sprintf(m.Text, n), c.Now()
		list.Set(append(slices.Clone(list.Peek()), m))
	}
	count := func() { log(fmt.Sprintf("%d messages", len(list.Peek()))) }
	chatColumn(420, 12, func() {
		chat.MessageList("Chat", list, chat.MessageListOptions{Height: 320})
		ui.Row().Style(s.Gap(8)).Children(func() {
			button.Outline("Receive", func() {
				add(chat.Message{Sender: "Ana", Text: "Reply %d"})
				sound.Play(sound.Notify)
				count()
			})
			button.Outline("Send", func() {
				add(chat.Message{Sender: "me", Text: "Note %d", Mine: true})
				count()
			})
		})
	})
}

func demoComposer(log func(string)) {
	draft := ui.NewSignal("")
	chatColumn(420, 0, func() {
		chat.Composer(draft, func(text string) { log(fmt.Sprintf("sent %d runes", utf8.RuneCountInString(text))) },
			chat.ComposerOptions{OnAttach: func() { log("attach") }}).
			OnChange(func() { log(fmt.Sprintf("draft %d chars", len(draft.Peek()))) })
	})
}

func demoTyping(log func(string)) {
	ui.Column().Children(func() { chat.Typing("Ana is typing") })
}

func demoReceipt(log func(string)) {
	state := ui.NewSignal(chat.Sent)
	ui.Column().Style(s.Gap(12)).Children(func() {
		chat.Receipt(state.Get, chat.ReceiptOptions{})
		button.Outline("Advance", func() {
			state.Set((state.Peek() + 1) % 3)
			log(fmt.Sprintf("state %d", state.Peek()))
		})
	})
}

func demoReactions(log func(string)) {
	items := ui.NewSignalFunc([]chat.Reaction{{ID: "up", Emoji: "👍", Count: 3}, {ID: "party", Emoji: "🎉", Count: 1, Mine: true}, {ID: "eyes", Emoji: "👀", Count: 0}}, slices.Equal)
	ui.Column().Children(func() {
		chat.Reactions("Reactions", items).OnChange(func() {
			now := items.Peek()
			log(fmt.Sprintf("counts %d %d %d", now[0].Count, now[1].Count, now[2].Count))
		})
	})
}

func demoReactionPicker(log func(string)) {
	chosen := ui.NewSignal("")
	ui.Column().Children(func() {
		chat.ReactionPicker("React", []string{"👍", "❤️", "😂", "😮", "😢"}, chosen).OnChange(func() { log("picked " + chosen.Peek()) })
	})
}

func demoReplyQuote(log func(string)) {
	chatColumn(320, 0, func() {
		chat.ReplyQuote("Ana", "Lunch at noon?", func() { log("jumped to the quote") }, chat.ReplyQuoteOptions{})
	})
}

func demoThread(log func(string)) {
	open := ui.NewSignal(false)
	ui.Column().Children(func() {
		chat.Thread(func() int { return 3 }, open, chat.ThreadOptions{}).OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
	})
}

func demoAttachment(log func(string)) {
	ui.Column().Children(func() {
		chat.Attachment("report.pdf", func() int64 { return 1234567 }, func() { log("opened report.pdf") })
	})
}

func demoImageMessage(log func(string)) {
	open := ui.NewSignal(false)
	ui.Column().Children(func() {
		chat.ImageMessage("Harbor photo", photos()[1], open, chat.ImageMessageOptions{}).OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
	})
}

func demoVoiceMessage(log func(string)) {
	playing := ui.NewSignal(false)
	levels := []float64{0.2, 0.5, 0.9, 0.6, 0.3, 0.8, 1, 0.4, 0.7, 0.2, 0.5, 0.3}
	ui.Column().Children(func() {
		chat.VoiceMessage("Voice note", levels, 12*time.Second, playing, chat.VoiceMessageOptions{}).
			OnChange(func() { log(fmt.Sprintf("playing %v", playing.Peek())) })
	})
}

func demoLinkPreview(log func(string)) {
	withImage := ui.NewSignal(true)
	ui.Column().Style(s.Gap(12)).Children(func() {
		chat.LinkPreview("MyGo: native UI for Go", "mygo.egoist.dev", func() *ui.Bitmap {
			if withImage.Get() {
				return photos()[0]
			}
			return nil
		})
		button.Outline("Toggle image", func() {
			withImage.Set(!withImage.Peek())
			log(fmt.Sprintf("image %v", withImage.Peek()))
		})
	})
}

func demoSystemMessage(log func(string)) {
	chatColumn(360, 0, func() { chat.SystemMessage("Ana added Kai to the chat") })
}

func demoDayDivider(log func(string)) {
	chatColumn(360, 0, func() { chat.DayDivider("Today") })
}

func demoConversationList(log func(string)) {
	selected, base, p := ui.NewSignal("ana"), ui.Current().Now(), photos()
	items := []chat.Conversation{
		{ID: "ana", Name: "Ana Reyes", Last: "Lunch at noon?", At: base.Add(-11 * time.Minute), Unread: 2, Avatar: p[0]},
		{ID: "kai", Name: "Kai Mori", Last: "Can you review the deck?", At: base.Add(-3 * time.Minute), Unread: 1},
		{ID: "design", Name: "Design team", Last: "Standup moved to 10", At: base.Add(-2 * time.Hour), Avatar: p[2]},
	}
	chatColumn(360, 0, func() {
		chat.ConversationList("Chats", items, selected).OnChange(func() {
			i := slices.IndexFunc(items, func(it chat.Conversation) bool { return it.ID == selected.Peek() })
			log("selected " + items[i].Name)
		})
	})
}

func demoChatSearch(log func(string)) {
	query, jump, list := ui.NewSignal(""), ui.NewSignal(""), chatSample(ui.Current().Now())
	chatColumn(380, 0, func() {
		box, field := chat.ChatSearch("Search", list, query, jump, chat.ChatSearchOptions{})
		field.OnChange(func() { log(fmt.Sprintf("query %d chars", len(query.Peek()))) })
		box.OnChange(func() {
			log(fmt.Sprintf("jump %d", slices.IndexFunc(list, func(m chat.Message) bool { return m.ID == jump.Peek() })))
		})
	})
}

func demoPinned(log func(string)) {
	chatColumn(360, 0, func() {
		chat.Pinned("Ana", "Standup moved to 10 on Fridays", func() { log("jumped to the pin") }, chat.PinnedOptions{})
	})
}

func demoMessageMenu(log func(string)) {
	chosen, base := ui.NewSignal(chat.MessageNone), ui.Current().Now()
	names := map[chat.MessageAction]string{chat.MessageReply: "reply", chat.MessageCopy: "copy", chat.MessageEdit: "edit", chat.MessageDelete: "delete"}
	ui.Column().Children(func() {
		chat.MessageMenu("Message", chosen, chat.MessageMenuOptions{}, func() {
			chat.Bubble(chatMessage(chat.Message{ID: "deck", Sender: "Kai", Text: "Can you review the deck before then?", At: base}), chat.BubbleOptions{})
		}).OnChange(func() { log("action " + names[chosen.Peek()]) })
	})
}

func demoEditedMessage(log func(string)) {
	base := ui.Current().Now()
	ui.Column().Style(s.Gap(4)).Children(func() {
		chat.Bubble(chatMessage(chat.Message{ID: "noon", Sender: "me", Text: "Noon works, see you there.", Mine: true, At: base}), chat.BubbleOptions{})
		chat.EditedMessage(base, chat.EditedMessageOptions{}).Style(s.AlignSelf(s.End))
	})
}

func demoDeletedMessage(log func(string)) {
	ui.Column().Children(func() { chat.DeletedMessage(chat.DeletedMessageOptions{}) })
}

func demoMention(log func(string)) {
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		ui.Text("Ping")
		chat.Mention("ana", func() { log("opened @ana") })
		ui.Text("when the deck is ready.")
	})
}

func demoQuickReplies(log func(string)) {
	chosen := ui.NewSignal("")
	replies := []chat.QuickReply{{ID: "good", Text: "Sounds good"}, {ID: "late", Text: "Running late"}, {ID: "call", Text: "Call me"}}
	chatColumn(380, 0, func() {
		chat.QuickReplies("Quick replies", replies, chosen).OnChange(func() {
			i := slices.IndexFunc(replies, func(r chat.QuickReply) bool { return r.ID == chosen.Peek() })
			log("reply: " + replies[i].Text)
		})
	})
}
