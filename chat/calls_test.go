package chat

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCallBanner(t *testing.T) {
	joined, changed := ui.NewSignal(false), 0
	tt := open(t, func() { counts(CallBanner("Call in progress", joined, CallBannerOptions{}), &changed) }, 500, 200)
	if !moves(tt, 200*time.Millisecond) {
		t.Error("beacon does not pulse")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Join")
	if !joined.Peek() || changed != 1 || !tt.HasText("Leave") {
		t.Fatalf("joined %v changed %d texts %q", joined.Peek(), changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Tap)
	uitest.Click(t, tt, "Leave")
	if joined.Peek() || changed != 2 {
		t.Errorf("joined %v changed %d", joined.Peek(), changed)
	}
	joined.Set(true)
	tt.Frame()
	if !tt.HasText("Leave") || !tt.Checked("Leave") || changed != 2 {
		t.Errorf("set from outside: texts %q changed %d", tt.Texts(), changed)
	}
	rejects(t, `chat: CallBanner "" needs a title and joined`, func() { CallBanner("", joined, CallBannerOptions{}) })
}

func TestJumpToLatest(t *testing.T) {
	count, changed, jumped := ui.NewSignal(0), 0, 0
	jump := func() { jumped++ }
	tt := open(t, func() { counts(JumpToLatest(count.Get, jump, JumpToLatestOptions{}), &changed) }, 400, 200)
	if tt.HasText("new message") {
		t.Errorf("pill shown at zero: %q", tt.Texts())
	}
	count.Set(3)
	tt.Frame()
	uitest.Settles(t, tt, "pill")
	before := uitest.Baseline()
	uitest.Click(t, tt, "3 new messages")
	if changed != 1 || jumped != 1 {
		t.Errorf("changed %d jumped %d", changed, jumped)
	}
	uitest.Cues(t, before, sound.Tap)
	count.Set(1)
	tt.Frame()
	if !tt.HasText("1 new message") {
		t.Errorf("texts %q", tt.Texts())
	}
	count.Set(0)
	tt.Frame()
	if tt.HasText("new message") {
		t.Errorf("pill stays at zero: %q", tt.Texts())
	}
	const bad = "chat: JumpToLatest needs a count from zero"
	rejects(t, bad, func() { JumpToLatest(fixed(-1), jump, JumpToLatestOptions{}) })
	rejects(t, "chat: JumpToLatest requires non-nil onJump", func() { JumpToLatest(fixed(1), nil, JumpToLatestOptions{}) })
	uitest.Panics(t, bad, func() { count.Set(-1) })
}

func TestMessageStatus(t *testing.T) {
	state := ui.NewSignal(Sending)
	retried, changed := 0, 0
	tt := open(t, func() { counts(MessageStatus(state.Get, func() { retried++ }, MessageStatusOptions{}), &changed) }, 400, 200)
	if !moves(tt, 200*time.Millisecond) {
		t.Error("clock does not spin")
	}
	quiet := uitest.Baseline()
	state.Set(Failed)
	tt.Frame()
	uitest.Rests(t, tt, "status")
	uitest.Cues(t, quiet)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Retry")
	if retried != 1 || changed != 1 {
		t.Errorf("retried %d changed %d", retried, changed)
	}
	uitest.Cues(t, before, sound.Send)
	rejects(t, "chat: MessageStatus state 0 needs a retry func", func() { MessageStatus(fixed(Sending), nil, MessageStatusOptions{}) })
	rejects(t, "chat: MessageStatus state 9 needs a retry func", func() { MessageStatus(fixed(SendState(9)), func() {}, MessageStatusOptions{}) })
}

func TestTranslate(t *testing.T) {
	shown, changed := ui.NewSignal(false), 0
	tt := open(t, func() {
		counts(Translate("See you at noon", "On se voit à midi", shown, TranslateOptions{}), &changed)
	}, 500, 300)
	uitest.Settles(t, tt, "translate")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Show translation")
	if !shown.Peek() || changed != 1 {
		t.Fatalf("shown %v changed %d", shown.Peek(), changed)
	}
	uitest.Settles(t, tt, "cross-fade")
	if !tt.HasText("On se voit à midi") || tt.HasText("See you at noon") {
		t.Errorf("texts %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Toggle)
	uitest.Click(t, tt, "Show original")
	uitest.Settles(t, tt, "translate")
	if !tt.HasText("See you at noon") {
		t.Errorf("texts %q", tt.Texts())
	}
	shown.Set(true)
	tt.Frame()
	uitest.Rests(t, tt, "translate")
	if !tt.HasText("On se voit à midi") || changed != 2 {
		t.Errorf("set from outside: texts %q changed %d", tt.Texts(), changed)
	}
	rejects(t, "chat: Translate needs an original, a translation and a toggle", func() { Translate("", "x", shown, TranslateOptions{}) })
}

func TestHoldToRecord(t *testing.T) {
	recording, changed, cancelled := ui.NewSignal(false), 0, 0
	tt := open(t, func() {
		counts(HoldToRecord("Voice note", recording, func() { cancelled++ }, HoldToRecordOptions{}), &changed)
	}, 400, 200)
	uitest.Rests(t, tt, "recorder")
	before := uitest.Baseline()
	r := uitest.Find(t, tt, "Voice note")
	p := ui.Point{X: r.X + r.H/2, Y: r.Y + r.H/2}
	away := ui.Point{X: p.X, Y: p.Y - 100}
	tt.Press(p, 0)
	tt.Frame()
	if !recording.Peek() || changed != 1 || !tt.HasText("Release to cancel") {
		t.Fatalf("recording %v changed %d texts %q", recording.Peek(), changed, tt.Texts())
	}
	tt.Release(p)
	tt.Frame()
	if recording.Peek() || changed != 2 || tt.HasText("Release to cancel") {
		t.Fatalf("recording %v changed %d texts %q", recording.Peek(), changed, tt.Texts())
	}
	tt.Press(p, 0)
	tt.Frame()
	tt.MoveTo(away)
	tt.Frame()
	if recording.Peek() || cancelled != 1 {
		t.Fatalf("teleport slide: recording %v cancelled %d", recording.Peek(), cancelled)
	}
	tt.Release(away)
	tt.Frame()
	tt.Press(p, 0)
	tt.Frame()
	for range 10 {
		p.Y -= 10
		tt.MoveTo(p)
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
	}
	if recording.Peek() || cancelled != 2 {
		t.Fatalf("gradual slide: recording %v cancelled %d", recording.Peek(), cancelled)
	}
	tt.Release(p)
	tt.Frame()
	if changed != 6 {
		t.Errorf("changed %d, want 6", changed)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle, sound.Close, sound.Toggle, sound.Close)
	recording.Set(true)
	tt.Frame()
	on := slices.ContainsFunc(tt.AccessAll(), func(a ui.AccessInfo) bool { return a.Name == "Voice note" && a.Checked })
	if !on || !tt.HasText("Release to cancel") || changed != 6 {
		t.Errorf("set from outside: texts %q changed %d", tt.Texts(), changed)
	}
	rejects(t, `chat: HoldToRecord "x" needs a label, recording and a cancel func`, func() { HoldToRecord("x", recording, nil, HoldToRecordOptions{}) })
}

func TestChatHeader(t *testing.T) {
	voice, video, changed := 0, 0, 0
	status := ui.NewSignal("Online")
	tt := open(t, func() {
		o := ChatHeaderOptions{OnVoice: func() { voice++ }, OnVideo: func() { video++ }}
		counts(ChatHeader("Ana Reyes", status, nil, o), &changed)
	}, 500, 200)
	uitest.Rests(t, tt, "header")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Voice call")
	if voice != 1 || changed != 1 {
		t.Errorf("voice %d changed %d", voice, changed)
	}
	uitest.Click(t, tt, "Video call")
	if video != 1 || changed != 2 {
		t.Errorf("video %d changed %d", video, changed)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	status.Set("Away")
	tt.Frame()
	if !tt.HasExactText("Away") || !tt.Animating() {
		t.Errorf("new status: animating %v, texts %q", tt.Animating(), tt.Texts())
	}
	const bad = `chat: ChatHeader "Ana" needs a name and a status`
	rejects(t, bad, func() { ChatHeader("Ana", "", nil, ChatHeaderOptions{}) })
	rejects(t, `chat: ChatHeader "" needs a name and a status`, func() { ChatHeader("", "Online", nil, ChatHeaderOptions{}) })
}

func TestChatWindow(t *testing.T) {
	list := ui.NewSignalFunc(sample(), nil)
	var sent []string
	changed, voice, attach := 0, 0, 0
	send := func(s string) { sent = append(sent, s) }
	tt := uitest.Open(t, func() {
		counts(ChatWindow("Ana Reyes", "Online", list, send, ChatWindowOptions{Height: 300,
			Header: ChatHeaderOptions{OnVoice: func() { voice++ }}, Composer: ComposerOptions{OnAttach: func() { attach++ }}}), &changed)
	}, 500, 600)
	uitest.Rests(t, tt, "window")
	if !tt.HasText("Online") || !tt.HasText("Morning!") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Message")
	tt.Type("on my way")
	tt.Key(0, ui.KeyEnter)
	if len(sent) != 1 || sent[0] != "on my way" || changed == 0 {
		t.Fatalf("sent %q changed %d", sent, changed)
	}
	uitest.Cues(t, before, sound.Send)
	again := uitest.Baseline()
	uitest.Click(t, tt, "Voice call")
	if voice != 1 {
		t.Errorf("voice %d", voice)
	}
	uitest.Click(t, tt, "Attach")
	if attach != 1 {
		t.Errorf("attach %d", attach)
	}
	uitest.Cues(t, again, sound.Tap, sound.Tap)
	add(tt, list, Message{ID: "d", Sender: "Ana", Text: "Great", At: now.Add(20 * time.Minute)})
	if !tt.HasText("Great") {
		t.Errorf("texts %q after a new message", tt.Texts())
	}
	const bad = "chat: ChatWindow needs a name, a status and a send func"
	rejects(t, bad, func() { ChatWindow("Ana", "Online", list, nil, ChatWindowOptions{}) })
	rejects(t, bad, func() { ChatWindow("Ana", "", list, send, ChatWindowOptions{}) })
	rejects(t, "chat: ChatWindow messages need a sender, text and a time", func() { ChatWindow("Ana", "Online", []Message{{}}, send, ChatWindowOptions{}) })
	rejects(t, "chat: ChatWindow sizes must be finite and not negative", func() { ChatWindow("Ana", "Online", list, send, ChatWindowOptions{Height: -1}) })
}
