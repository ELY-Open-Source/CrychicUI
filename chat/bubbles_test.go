package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestBubble(t *testing.T) {
	m := ui.NewSignal(Message{Sender: "me", Text: "Hi there", Mine: true, At: now})
	tt := open(t, func() { Bubble(m.Get, BubbleOptions{ShowTime: true}) }, 400, 200)
	uitest.Settles(t, tt, "bubble")
	r, acc := uitest.Find(t, tt, "Hi there"), rgba(ui.LightTheme().Accent)
	if !at(tt, r.X-4, r.Y+r.H/2, acc) {
		t.Error("my bubble is not accent")
	}
	if r.X < 200 {
		t.Errorf("my bubble at x %v, want the right side", r.X)
	}
	if !tt.HasText("9:30") {
		t.Errorf("no time in %q", tt.Texts())
	}
	m.Set(Message{Sender: "Ana", Text: "Hello", At: now.Add(time.Hour)})
	tt.Frame()
	uitest.Rests(t, tt, "their bubble")
	r = uitest.Find(t, tt, "Hello")
	if r.X > 200 || at(tt, r.X-4, r.Y+r.H/2, acc) || !tt.HasText("10:30") {
		t.Errorf("their bubble at %v, texts %q", r, tt.Texts())
	}
	const bad = "chat: Bubble messages need a sender, text and a time"
	rejects(t, bad, func() { Bubble(fixed(Message{Sender: "a", At: now}), BubbleOptions{}) })
	rejects(t, bad, func() { Bubble(fixed(Message{Sender: "a", Text: "x"}), BubbleOptions{}) })
	rejects(t, "chat: Bubble requires non-nil message", func() { Bubble(nil, BubbleOptions{}) })
	uitest.Panics(t, bad, func() { m.Set(Message{}) })
}

func TestTyping(t *testing.T) {
	tt := open(t, func() { Typing("Ana is typing") }, 300, 200)
	if !moves(tt, 150*time.Millisecond) {
		t.Error("dots do not bounce")
	}
	tt.Advance(2 * time.Second)
	if !tt.Animating() {
		t.Error("dots stopped")
	}
	rejects(t, "chat: Typing needs a label", func() { Typing("") })
}

func TestReceipt(t *testing.T) {
	state := ui.NewSignal(Sent)
	tt := open(t, func() { Receipt(state.Get, ReceiptOptions{}) }, 300, 200)
	uitest.Rests(t, tt, "receipt")
	named := func(name string) bool {
		_, ok := tt.AccessByRole(ui.RoleStatus, name)
		return ok
	}
	if !named("Sent") {
		t.Errorf("no Sent in %q", tt.Texts())
	}
	r := uitest.Find(t, tt, "Sent")
	state.Set(Read)
	tt.Frame()
	uitest.Settles(t, tt, "cross-fade")
	if !named("Read") || named("Sent") {
		t.Errorf("not Read: %q", tt.Texts())
	}
	if !hasInk(tt, r, rgba(ui.LightTheme().Accent)) {
		t.Error("read checks are not accent")
	}
	rejects(t, "chat: Receipt state 9 unknown", func() { Receipt(fixed(Delivery(9)), ReceiptOptions{}) })
	rejects(t, "chat: Receipt requires non-nil state", func() { Receipt(nil, ReceiptOptions{}) })
	uitest.Panics(t, "chat: Receipt state 9 unknown", func() { state.Set(9) })
}

func TestReactions(t *testing.T) {
	items := ui.NewSignalFunc([]Reaction{{ID: "up", Emoji: "👍", Count: 2}, {ID: "party", Emoji: "🎉", Count: 1, Mine: true}}, nil)
	changed := 0
	tt := open(t, func() { counts(Reactions("Reactions", items), &changed) }, 400, 200)
	uitest.Rests(t, tt, "reactions")
	before, made := uitest.Baseline(), tt.Stats().Made
	uitest.Click(t, tt, "👍")
	if r := items.Peek()[0]; r.Count != 3 || !r.Mine || changed != 1 {
		t.Fatalf("after a tap: %+v changed %d", r, changed)
	}
	uitest.Settles(t, tt, "pop")
	if n := tt.Stats().Made - made; n != 0 || !tt.HasExactText("3") || !tt.Checked("👍") {
		t.Errorf("a tap made %d nodes, texts %q", n, tt.Texts())
	}
	uitest.Click(t, tt, "👍")
	if r := items.Peek()[0]; r.Count != 2 || r.Mine {
		t.Errorf("after a second tap: %+v", r)
	}
	uitest.Cues(t, before, sound.Pop, sound.Pop)
	items.Set([]Reaction{{ID: "up", Emoji: "👍", Count: 7, Mine: true}})
	tt.Frame()
	if !tt.HasExactText("7") || tt.HasText("🎉") || !tt.Checked("👍") || changed != 2 {
		t.Errorf("set from outside: texts %q, changed %d", tt.Texts(), changed)
	}
	const bad = `chat: Reactions "x" items need an emoji and a count covering Mine`
	with := func(r ...Reaction) func() { return func() { Reactions("x", ui.NewSignalFunc(r, nil)) } }
	rejects(t, `chat: Reactions "x" needs a label and items`, func() { Reactions("x", nil) })
	rejects(t, `chat: Reactions "x" needs a label and items`, with())
	rejects(t, bad, with(Reaction{Emoji: "a", Count: -1}))
	rejects(t, bad, with(Reaction{Emoji: "a", Mine: true}))
	rejects(t, `chat: Reactions "x" duplicate key a (keys must be unique)`, with(Reaction{ID: "a", Emoji: "a"}, Reaction{ID: "a", Emoji: "b"}))
}

func TestReactionPicker(t *testing.T) {
	chosen, changed := ui.NewSignal(""), 0
	tt := open(t, func() { counts(ReactionPicker("React", []string{"👍", "❤️", "😂"}, chosen), &changed) }, 400, 200)
	uitest.Settles(t, tt, "picker")
	before := uitest.Baseline()
	uitest.Click(t, tt, "❤️")
	if chosen.Peek() != "❤️" || changed != 1 {
		t.Errorf("chosen %q changed %d", chosen.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
	chosen.Set("😂")
	tt.Frame()
	if !tt.Checked("😂") || tt.Checked("❤️") || changed != 1 {
		t.Error("the picker does not follow its signal")
	}
	rejects(t, `chat: ReactionPicker "x" needs a label, emoji and a choice`, func() { ReactionPicker("x", nil, chosen) })
	rejects(t, `chat: ReactionPicker "x" emoji must not be empty`, func() { ReactionPicker("x", []string{""}, chosen) })
}

func TestReplyQuote(t *testing.T) {
	clicked := 0
	jump := func() { clicked++ }
	tt := open(t, func() { ReplyQuote("Ana", "See you at noon", jump, ReplyQuoteOptions{}) }, 400, 200)
	uitest.Rests(t, tt, "quote")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Quoted message")
	if clicked != 1 {
		t.Errorf("clicked %d", clicked)
	}
	uitest.Cues(t, before, sound.Tap)
	rejects(t, `chat: ReplyQuote "" needs a sender and text`, func() { ReplyQuote("", "x", jump, ReplyQuoteOptions{}) })
	rejects(t, `chat: ReplyQuote "a" requires non-nil onJump`, func() { ReplyQuote("a", "x", nil, ReplyQuoteOptions{}) })
}

func TestThread(t *testing.T) {
	on, replies, changed := ui.NewSignal(false), ui.NewSignal(3), 0
	tt := open(t, func() { counts(Thread(replies.Get, on, ThreadOptions{}), &changed) }, 400, 200)
	uitest.Rests(t, tt, "thread")
	before := uitest.Baseline()
	uitest.Click(t, tt, "3 replies")
	if !on.Peek() || changed != 1 {
		t.Fatalf("open %v changed %d", on.Peek(), changed)
	}
	uitest.Settles(t, tt, "chevron")
	uitest.Click(t, tt, "3 replies")
	if on.Peek() {
		t.Error("thread not closed")
	}
	uitest.Cues(t, before, sound.Open, sound.Close)
	uitest.Rests(t, tt, "thread")
	replies.Set(1)
	on.Set(true)
	tt.Frame()
	uitest.Settles(t, tt, "outside change")
	if !tt.HasText("1 reply") || !tt.Checked("1 reply") || changed != 2 {
		t.Errorf("texts %q changed %d", tt.Texts(), changed)
	}
	own := open(t, func() { Thread(fixed(1), on, ThreadOptions{One: "%d answer", Many: "%d answers"}) }, 400, 200)
	if !own.HasText("1 answer") {
		t.Errorf("texts %q", own.Texts())
	}
	const bad = "chat: Thread needs a reply count and open"
	rejects(t, bad, func() { Thread(fixed(-1), on, ThreadOptions{}) })
	rejects(t, bad, func() { Thread(nil, on, ThreadOptions{}) })
	uitest.Panics(t, bad, func() { replies.Set(-1) })
}

func TestEditedMessage(t *testing.T) {
	tt := open(t, func() { EditedMessage(now, EditedMessageOptions{}) }, 400, 200)
	uitest.Settles(t, tt, "mark")
	r := uitest.Find(t, tt, "(edited)")
	shown := func() bool {
		for _, s := range tt.Texts() {
			if strings.Contains(s, "2026") {
				return true
			}
		}
		return false
	}
	if shown() {
		t.Error("time shown before hover")
	}
	tt.MoveTo(r.Center())
	tt.Advance(800 * time.Millisecond)
	if !shown() {
		t.Errorf("no time in tip: %q", tt.Texts())
	}
	rejects(t, "chat: EditedMessage needs a time", func() { EditedMessage(time.Time{}, EditedMessageOptions{}) })
}

func TestDeletedMessage(t *testing.T) {
	tt := open(t, func() { DeletedMessage(DeletedMessageOptions{}) }, 400, 200)
	uitest.Settles(t, tt, "placeholder")
	uitest.Find(t, tt, "Message deleted")
	own := open(t, func() { DeletedMessage(DeletedMessageOptions{Text: "Gone"}) }, 400, 200)
	if !own.HasText("Gone") {
		t.Errorf("texts %q", own.Texts())
	}
}

func TestMention(t *testing.T) {
	clicked := 0
	tt := open(t, func() { Mention("ana", func() { clicked++ }) }, 400, 200)
	uitest.Rests(t, tt, "mention")
	before := uitest.Baseline()
	uitest.Click(t, tt, "@ana")
	if clicked != 1 {
		t.Errorf("clicked %d", clicked)
	}
	uitest.Cues(t, before, sound.Tap)
	rejects(t, "chat: Mention needs a name", func() { Mention("", func() {}) })
	rejects(t, "chat: Mention requires non-nil onOpen", func() { Mention("ana", nil) })
}

func TestSystemMessage(t *testing.T) {
	tt := open(t, func() { SystemMessage("Ana joined") }, 400, 200)
	uitest.Settles(t, tt, "system line")
	r := uitest.Find(t, tt, "Ana joined")
	if mid := r.X + r.W/2; mid < 150 || mid > 250 {
		t.Errorf("line centered at %v", mid)
	}
	rejects(t, "chat: SystemMessage needs text", func() { SystemMessage("") })
}

func TestDayDivider(t *testing.T) {
	tt := open(t, func() { DayDivider("Today") }, 400, 200)
	uitest.Settles(t, tt, "divider")
	r := uitest.Find(t, tt, "Today")
	if mid := r.X + r.W/2; mid < 150 || mid > 250 {
		t.Errorf("label centered at %v", mid)
	}
	rejects(t, "chat: DayDivider needs a label", func() { DayDivider("") })
}

func TestLinkPreview(t *testing.T) {
	img := ui.NewSignal[*ui.Bitmap](nil)
	tt := open(t, func() { LinkPreview("MyGo docs", "mygo.egoist.dev", img.Get) }, 400, 300)
	uitest.Settles(t, tt, "preview")
	uitest.Find(t, tt, "MyGo docs")
	host := uitest.Find(t, tt, "mygo.egoist.dev")
	img.Set(red)
	tt.Frame()
	uitest.Rests(t, tt, "preview")
	if r := uitest.Find(t, tt, "mygo.egoist.dev"); r.Y < host.Y+140 {
		t.Error("image did not push the text down")
	}
	rejects(t, `chat: LinkPreview "x" needs a title and a host`, func() { LinkPreview("x", "", nil) })
}
