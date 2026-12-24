package chat

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestLocationMessage(t *testing.T) {
	tt := open(t, func() { LocationMessage("471 Harbor Road, Duluth") }, 500, 400)
	uitest.Settles(t, tt, "pin")
	r := uitest.Find(t, tt, "471 Harbor Road, Duluth")
	if !hasInk(tt, r, rgba(ui.LightTheme().Danger)) {
		t.Error("no pin drawn in the tile")
	}
	rejects(t, "chat: LocationMessage needs an address", func() { LocationMessage("") })
}

func TestContactMessage(t *testing.T) {
	added, changed := ui.NewSignal(false), 0
	tt := open(t, func() { counts(ContactMessage("Ana Reyes", nil, added, ContactMessageOptions{}), &changed) }, 500, 200)
	uitest.Settles(t, tt, "contact")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Add")
	if !added.Peek() || changed != 1 || !tt.HasText("Added") {
		t.Fatalf("added %v changed %d texts %q", added.Peek(), changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Pop)
	uitest.Click(t, tt, "Added")
	if added.Peek() || changed != 2 {
		t.Errorf("added %v changed %d", added.Peek(), changed)
	}
	added.Set(true)
	tt.Frame()
	if !tt.HasExactText("Added") || !tt.Checked("Added") || changed != 2 {
		t.Errorf("set from outside: texts %q changed %d", tt.Texts(), changed)
	}
	rejects(t, `chat: ContactMessage "" needs a name and added`, func() { ContactMessage("", nil, added, ContactMessageOptions{}) })
}

func TestSticker(t *testing.T) {
	tt := open(t, func() { Sticker("Red square", red, StickerOptions{}) }, 400, 300)
	uitest.Settles(t, tt, "sticker")
	r := uitest.Find(t, tt, "Red square")
	if !at(tt, r.X+r.W/2, r.Y+r.H/2, redInk) || r.W != 128 || r.H != 128 {
		t.Errorf("sticker not drawn at %v", r)
	}
	rejects(t, `chat: Sticker "x" needs a label and an image`, func() { Sticker("x", nil, StickerOptions{}) })
	rejects(t, "chat: Sticker sizes must be finite and not negative", func() { Sticker("x", red, StickerOptions{Size: -1}) })
}

func TestEmojiBurst(t *testing.T) {
	tt := open(t, func() { EmojiBurst("🎉") }, 400, 200)
	uitest.Settles(t, tt, "emoji")
	uitest.Find(t, tt, "🎉")
	rejects(t, "chat: EmojiBurst needs an emoji", func() { EmojiBurst("") })
}

func TestForwarded(t *testing.T) {
	m := fixed(Message{Sender: "Ana", Text: "Standup moved", At: now})
	tt := open(t, func() { Forwarded("Kai", m, ForwardedOptions{}) }, 400, 200)
	uitest.Settles(t, tt, "forwarded")
	if !tt.HasText("Forwarded from Kai") || !tt.HasText("Standup moved") {
		t.Errorf("texts %q", tt.Texts())
	}
	rejects(t, "chat: Forwarded needs a source", func() { Forwarded("", m, ForwardedOptions{}) })
}

func TestHandoff(t *testing.T) {
	tt := open(t, func() { Handoff("Ana Reyes", nil, now, HandoffOptions{}) }, 500, 200)
	uitest.Settles(t, tt, "handoff")
	if !tt.HasText("Ana Reyes joined the chat") || !tt.HasText("AR") {
		t.Errorf("texts %q", tt.Texts())
	}
	rejects(t, `chat: Handoff "Ana" needs a name and a time`, func() { Handoff("Ana", nil, time.Time{}, HandoffOptions{}) })
}

func TestChatEmpty(t *testing.T) {
	clicked := 0
	act := func() { clicked++ }
	tt := open(t, func() { ChatEmpty("No messages yet", "Say something nice.", "Say hi", act) }, 400, 300)
	if !moves(tt, 200*time.Millisecond) {
		t.Error("hand does not wave")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Say hi")
	if clicked != 1 {
		t.Errorf("clicked %d", clicked)
	}
	uitest.Cues(t, before, sound.Tap)
	rejects(t, `chat: ChatEmpty "t" needs a title and an action`, func() { ChatEmpty("t", "", "", act) })
	rejects(t, `chat: ChatEmpty "t" requires non-nil onAction`, func() { ChatEmpty("t", "", "a", nil) })
}

func TestUnreadDivider(t *testing.T) {
	tt := open(t, func() { UnreadDivider("New messages") }, 400, 200)
	uitest.Rests(t, tt, "divider")
	r, ink := uitest.Find(t, tt, "New messages"), rgba(ui.LightTheme().Accent)
	if !hasInk(tt, r, ink) {
		t.Error("divider not drawn")
	}
	tt.Advance(3500 * time.Millisecond)
	uitest.Rests(t, tt, "divider")
	if hasInk(tt, r, ink) {
		t.Error("divider does not fade")
	}
	rejects(t, "chat: UnreadDivider needs a label", func() { UnreadDivider("") })
}

func TestMessageTime(t *testing.T) {
	tt := open(t, func() {
		MessageTime(now, func() { shell(false).Children(func() { ui.Text("See you at noon") }) })
	}, 400, 200)
	uitest.Rests(t, tt, "message")
	r, muted := uitest.Find(t, tt, "9:30 AM"), rgba(ui.LightTheme().TextMuted)
	if hasInk(tt, r, muted) {
		t.Error("time shows before hover")
	}
	tt.MoveTo(uitest.Find(t, tt, "See you at noon").Center())
	uitest.Settles(t, tt, "time")
	if !hasInk(tt, r, muted) {
		t.Error("time does not show on hover")
	}
	rejects(t, "chat: MessageTime needs a time and content", func() { MessageTime(now, nil) })
}
