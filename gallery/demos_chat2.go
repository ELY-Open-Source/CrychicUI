package gallery

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/chat"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chatEntries2 = []Entry{
	{839, "PollMessage", "chat", "Options with vote bars; bars grow.", demoPollMessage},
	{840, "LocationMessage", "chat", "A map tile with a pin and an address.", demoLocationMessage},
	{841, "ContactMessage", "chat", "A contact card in a bubble with add.", demoContactMessage},
	{842, "Sticker", "chat", "A large image without a bubble; pops in.", demoSticker},
	{843, "EmojiBurst", "chat", "A big emoji message that bounces.", demoEmojiBurst},
	{844, "ChannelList", "chat", "Channels with unread dots.", demoChannelList},
	{845, "Members", "chat", "Online and offline groups.", demoMembers},
	{846, "CallBanner", "chat", "A call in progress bar with join.", demoCallBanner},
	{847, "JumpToLatest", "chat", "A pill with a count after scrolling up.", demoJumpToLatest},
	{848, "MessageStatus", "chat", "A sending clock and a failed retry.", demoMessageStatus},
	{849, "Translate", "chat", "Toggle original and translation; cross-fades.", demoTranslate},
	{850, "CodeMessage", "chat", "A code block bubble with copy.", demoCodeMessage},
	{851, "MarkdownMessage", "chat", "A bubble rendered with ui/markdown.", demoMarkdownMessage},
	{852, "Forwarded", "chat", "A forwarded-from header in a bubble.", demoForwarded},
	{853, "ChatEmpty", "chat", "An empty chat with a wave.", demoChatEmpty},
	{854, "OnlineBar", "chat", "Avatars of who is online; new ones pop.", demoOnlineBar},
	{855, "HoldToRecord", "chat", "Hold to record, slide away to cancel.", demoHoldToRecord},
	{856, "MessageTime", "chat", "A time that shows on hover.", demoMessageTime},
	{857, "Handoff", "chat", "An agent-joined event with an avatar.", demoHandoff},
	{858, "ChatHeader", "chat", "Avatar, name, status and call buttons.", demoChatHeader},
	{859, "UnreadDivider", "chat", "A new-messages line that fades.", demoUnreadDivider},
	{860, "ChatWindow", "chat", "A header, list and composer together.", demoChatWindow},
}

func init() { register(chatEntries2...) }

func demoPollMessage(log func(string)) {
	votes, chosen := ui.NewSignalFunc([]int{3, 2, 1}, slices.Equal), ui.NewSignal("")
	options := []chat.PollOption{{ID: "pizza", Text: "Pizza"}, {ID: "sushi", Text: "Sushi"}, {ID: "salad", Text: "Salad"}}
	ui.Column().Children(func() {
		chat.PollMessage("Lunch on Friday?", options, votes, chosen, chat.PollMessageOptions{}).
			OnChange(func() { log(fmt.Sprintf("votes %v", votes.Peek())) })
	})
}

func demoLocationMessage(log func(string)) {
	ui.Column().Children(func() { chat.LocationMessage("471 Harbor Road, Duluth") })
}

func demoContactMessage(log func(string)) {
	added := ui.NewSignal(false)
	ui.Column().Children(func() {
		chat.ContactMessage("Ana Reyes", chatPhoto(0), added, chat.ContactMessageOptions{}).OnChange(func() { log(fmt.Sprintf("added %v", added.Peek())) })
	})
}

func demoSticker(log func(string)) {
	ui.Column().Children(func() { chat.Sticker("Sunset sticker", photos()[0], chat.StickerOptions{}) })
}

func demoEmojiBurst(log func(string)) {
	ui.Column().Children(func() { chat.EmojiBurst("🎉") })
}

func demoChannelList(log func(string)) {
	selected := ui.NewSignal("general")
	channels := []chat.Channel{{ID: "general", Name: "general", Unread: 2}, {ID: "random", Name: "random"}, {ID: "design", Name: "design", Unread: 5}}
	chatColumn(280, 0, func() {
		chat.ChannelList("Channels", channels, selected).OnChange(func() {
			i := slices.IndexFunc(channels, func(ch chat.Channel) bool { return ch.ID == selected.Peek() })
			log("selected " + channels[i].Name)
		})
	})
}

func demoMembers(log func(string)) {
	chosen := ui.NewSignal("")
	people := []chat.Member{{ID: "ana", Name: "Ana Reyes"}, {ID: "kai", Name: "Kai Mori"}, {ID: "bo", Name: "Bo Tan"}}
	chatColumn(280, 0, func() {
		chat.Members("Members", people[:2], people[2:], chosen, chat.MembersOptions{}).OnChange(func() {
			i := slices.IndexFunc(people, func(m chat.Member) bool { return m.ID == chosen.Peek() })
			log("picked " + people[i].Name)
		})
	})
}

func demoCallBanner(log func(string)) {
	joined := ui.NewSignal(false)
	chatColumn(360, 0, func() {
		chat.CallBanner("Call in progress · 12:04", joined, chat.CallBannerOptions{}).OnChange(func() { log(fmt.Sprintf("joined %v", joined.Peek())) })
	})
}

func demoJumpToLatest(log func(string)) {
	ui.Column().Children(func() {
		chat.JumpToLatest(func() int { return 5 }, func() { log("jumped to latest") }, chat.JumpToLatestOptions{})
	})
}

func demoMessageStatus(log func(string)) {
	state := ui.NewSignal(chat.Failed)
	ui.Column().Style(s.Gap(12)).Children(func() {
		chat.MessageStatus(state.Get, func() {
			state.Set(chat.Sending)
			log("retried")
		}, chat.MessageStatusOptions{}).OnChange(func() { log(fmt.Sprintf("state %d", state.Peek())) })
		button.Outline("Fail", func() {
			state.Set(chat.Failed)
			sound.Play(sound.Error)
			log("failed")
		})
	})
}

func demoTranslate(log func(string)) {
	shown := ui.NewSignal(false)
	ui.Column().Children(func() {
		chat.Translate("The harbor shots came out well.", "Les photos du port sont réussies.", shown, chat.TranslateOptions{}).
			OnChange(func() { log(fmt.Sprintf("translated %v", shown.Peek())) })
	})
}

func demoCodeMessage(log func(string)) {
	code := "fmt.Println(\"harbor\")"
	ui.Column().Children(func() {
		chat.CodeMessage("go", code, chat.CodeMessageOptions{OnCopy: func() { log(fmt.Sprintf("copied %d runes", utf8.RuneCountInString(code))) }})
	})
}

func demoMarkdownMessage(log func(string)) {
	m := chat.Message{ID: "ship", Sender: "Ana", Text: "Ship it **today**:\n\n- run the tests\n- tag `v0.6`", At: ui.Current().Now()}
	chatColumn(320, 0, func() { chat.MarkdownMessage(chatMessage(m), chat.MarkdownMessageOptions{}) })
}

func demoForwarded(log func(string)) {
	m := chat.Message{ID: "standup", Sender: "Kai", Text: "Standup moved to 10 on Fridays", At: ui.Current().Now()}
	chatColumn(320, 0, func() { chat.Forwarded("Kai Mori", chatMessage(m), chat.ForwardedOptions{}) })
}

func demoChatEmpty(log func(string)) {
	chatColumn(360, 0, func() {
		chat.ChatEmpty("No messages yet", "Say something nice to Ana.", "Say hi", func() { log("waved hello") })
	})
}

func demoOnlineBar(log func(string)) {
	people := ui.NewSignalFunc([]chat.Member{{ID: "ana", Name: "Ana Reyes"}}, slices.Equal)
	ui.Column().Style(s.Gap(12)).Children(func() {
		chat.OnlineBar("Online now", people)
		// Kai joins once: names in the bar are unique.
		button.Outline("Kai joins", func() {
			people.Set(append(slices.Clone(people.Peek()), chat.Member{ID: "kai", Name: "Kai Mori"}))
			log(fmt.Sprintf("%d online", len(people.Peek())))
		}).Disabled(func() bool { return len(people.Get()) > 1 })
	})
}

func demoHoldToRecord(log func(string)) {
	recording := ui.NewSignal(false)
	ui.Column().Children(func() {
		chat.HoldToRecord("Voice note", recording, func() { log("cancelled") }, chat.HoldToRecordOptions{}).
			OnChange(func() { log(fmt.Sprintf("recording %v", recording.Peek())) })
	})
}

func demoMessageTime(log func(string)) {
	base := ui.Current().Now()
	chatColumn(320, 0, func() {
		chat.MessageTime(base, func() {
			chat.Bubble(chatMessage(chat.Message{ID: "lunch", Sender: "Ana", Text: "Lunch at noon?", At: base}), chat.BubbleOptions{})
		})
	})
}

func demoHandoff(log func(string)) {
	base := ui.Current().Now()
	chatColumn(360, 0, func() { chat.Handoff("Ana Reyes", chatPhoto(0), base, chat.HandoffOptions{}) })
}

func demoChatHeader(log func(string)) {
	chatColumn(360, 0, func() {
		chat.ChatHeader("Ana Reyes", "Online", chatPhoto(0), chat.ChatHeaderOptions{
			OnVoice: func() { log("voice call") }, OnVideo: func() { log("video call") }})
	})
}

func demoUnreadDivider(log func(string)) {
	chatColumn(360, 0, func() { chat.UnreadDivider("New messages") })
}

func demoChatWindow(log func(string)) {
	list := chatSample(ui.Current().Now())
	chatColumn(420, 0, func() {
		chat.ChatWindow("Ana Reyes", "Online", list, func(text string) {
			log(fmt.Sprintf("sent %d runes", utf8.RuneCountInString(text)))
		}, chat.ChatWindowOptions{Height: 300, Avatar: chatPhoto(0),
			Header:   chat.ChatHeaderOptions{OnVoice: func() { log("voice call") }, OnVideo: func() { log("video call") }},
			Composer: chat.ComposerOptions{OnAttach: func() { log("attach") }}})
	})
}
