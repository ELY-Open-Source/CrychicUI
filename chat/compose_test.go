package chat

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestComposer(t *testing.T) {
	draft, changed, attached := ui.NewSignal(""), 0, 0
	var sent []string
	tt := open(t, func() {
		counts(Composer(draft, func(s string) {
			if draft.Peek() != "" {
				t.Error("sent with a draft left")
			}
			sent = append(sent, s)
		}, ComposerOptions{OnAttach: func() { attached++ }}), &changed)
	}, 500, 300)
	uitest.Rests(t, tt, "composer")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Message")
	tt.Type("hello")
	if draft.Peek() != "hello" || changed == 0 {
		t.Fatalf("draft %q changed %d after typing", draft.Peek(), changed)
	}
	edits := changed
	tt.Key(0, ui.KeyEnter)
	if len(sent) != 1 || sent[0] != "hello" || draft.Peek() != "" || changed != edits+1 {
		t.Fatalf("sent %q draft %q changed %d, then %d", sent, draft.Peek(), edits, changed)
	}
	uitest.Cues(t, before, sound.Send)
	tt.Type("   ")
	tt.Key(0, ui.KeyEnter)
	if len(sent) != 1 {
		t.Errorf("blank text sent: %q", sent)
	}
	tt.Command("selectAll")
	tt.Type("yo")
	edits = changed
	again := uitest.Baseline()
	uitest.Click(t, tt, "Send")
	if len(sent) != 2 || sent[1] != "yo" || draft.Peek() != "" || changed != edits+1 {
		t.Errorf("sent %q draft %q changed %d, then %d", sent, draft.Peek(), edits, changed)
	}
	if !tt.Focused("Message") {
		t.Error("the focus is lost as Send turns off")
	}
	uitest.Cues(t, again, sound.Send)
	third := uitest.Baseline()
	uitest.Click(t, tt, "Attach")
	if attached != 1 {
		t.Errorf("attached %d", attached)
	}
	uitest.Cues(t, third, sound.Tap)
	edits = changed
	draft.Set("from outside")
	tt.Frame()
	if !tt.HasText("from outside") || changed != edits {
		t.Errorf("texts %q changed %d, want %d", tt.Texts(), changed, edits)
	}
	rejects(t, "chat: Composer needs a draft and a send func", func() { Composer(draft, nil, ComposerOptions{}) })
}

func TestQuickReplies(t *testing.T) {
	sent, changed := ui.NewSignal(""), 0
	replies := ui.NewSignalFunc([]QuickReply{{"yes", "Yes"}, {"no", "No"}, {"later", "Later"}}, nil)
	tt := open(t, func() { counts(QuickReplies("Quick replies", replies, sent), &changed) }, 500, 200)
	uitest.Settles(t, tt, "chips")
	before := uitest.Baseline()
	uitest.Click(t, tt, "No")
	uitest.Click(t, tt, "No")
	if sent.Peek() != "no" || changed != 2 {
		t.Errorf("sent %q changed %d", sent.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Send, sound.Send)
	replies.Set([]QuickReply{{"no", "Nope"}, {"maybe", "Maybe"}})
	tt.Frame()
	if !tt.HasExactText("Nope") || !tt.HasExactText("Maybe") || tt.HasText("Later") {
		t.Errorf("texts %q after new replies", tt.Texts())
	}
	const bad = `chat: QuickReplies "x" needs a label, replies and a choice or -1`
	rejects(t, bad, func() { QuickReplies("x", []QuickReply(nil), sent) })
	rejects(t, bad, func() { QuickReplies("x", []QuickReply{{"a", "a"}}, ui.NewSignal("z")) })
	rejects(t, `chat: QuickReplies "x" replies must not be empty`, func() { QuickReplies("x", []QuickReply{{"a", ""}}, ui.NewSignal("")) })
}

func TestAttachment(t *testing.T) {
	clicked := 0
	opened := func() { clicked++ }
	tt := open(t, func() { Attachment("report.pdf", fixed(int64(1234567)), opened) }, 400, 200)
	uitest.Settles(t, tt, "chip")
	if !tt.HasText("1.2 MB") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "report.pdf")
	if clicked != 1 {
		t.Errorf("clicked %d", clicked)
	}
	uitest.Cues(t, before, sound.Tap)
	rejects(t, `chat: Attachment "x" needs a name and a size`, func() { Attachment("x", fixed(int64(-1)), opened) })
	rejects(t, `chat: Attachment "x" requires non-nil onOpen`, func() { Attachment("x", fixed(int64(1)), nil) })
}

func TestImageMessage(t *testing.T) {
	large, changed := ui.NewSignal(false), 0
	tt := open(t, func() { counts(ImageMessage("Photo", red, large, ImageMessageOptions{}), &changed) }, 500, 400)
	uitest.Settles(t, tt, "thumbnail")
	r := uitest.Find(t, tt, "Photo")
	if !at(tt, r.X+r.W/2, r.Y+r.H/2, redInk) || r.W != 240 || r.H < 170 {
		t.Errorf("thumbnail not drawn at %v", r)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Photo")
	if !large.Peek() || changed != 1 {
		t.Fatalf("open %v changed %d", large.Peek(), changed)
	}
	uitest.Rests(t, tt, "lightbox")
	if !at(tt, 250, 200, redInk) {
		t.Error("lightbox does not show the photo")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if large.Peek() || changed != 2 {
		t.Errorf("after Escape: open %v changed %d", large.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open, sound.Close)
	uitest.Rests(t, tt, "closed")
	large.Set(true)
	tt.Frame()
	uitest.Rests(t, tt, "opened from outside")
	if _, ok := tt.AccessNamed("Close"); !ok || changed != 2 {
		t.Errorf("opened from outside: close button %v, changed %d", ok, changed)
	}
	rejects(t, `chat: ImageMessage "x" needs a label, an image and open`, func() { ImageMessage("x", nil, large, ImageMessageOptions{}) })
	rejects(t, "chat: ImageMessage sizes must be finite and not negative", func() { ImageMessage("x", red, large, ImageMessageOptions{Width: -1}) })
}

func TestVoiceMessage(t *testing.T) {
	playing, changed := ui.NewSignal(false), 0
	levels := []float64{0.2, 0.8, 0.5, 1, 0.3}
	tt := open(t, func() {
		counts(VoiceMessage("Voice note", levels, 3*time.Second, playing, VoiceMessageOptions{}), &changed)
	}, 500, 200)
	uitest.Settles(t, tt, "voice")
	if !tt.HasText("0:03") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Play")
	if !playing.Peek() || changed != 1 {
		t.Fatalf("playing %v changed %d", playing.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Toggle)
	tt.Advance(1100 * time.Millisecond)
	if _, ok := tt.AccessNamed("Pause"); !ok || !tt.HasText("0:02") {
		t.Errorf("texts %q after a second", tt.Texts())
	}
	tt.Advance(2500 * time.Millisecond)
	if playing.Peek() || changed != 2 || !tt.HasText("0:00") {
		t.Errorf("at the end: playing %v changed %d texts %q", playing.Peek(), changed, tt.Texts())
	}
	uitest.Rests(t, tt, "voice")
	playing.Set(true)
	tt.Frame()
	if !tt.HasText("0:03") {
		t.Errorf("texts %q as it plays again", tt.Texts())
	}
	tt.Advance(1500 * time.Millisecond)
	playing.Set(false)
	tt.Advance(5 * time.Second)
	if !tt.HasText("0:02") || changed != 2 || tt.Timers() != 0 {
		t.Errorf("paused: texts %q changed %d timers %d", tt.Texts(), changed, tt.Timers())
	}
	rejects(t, `chat: VoiceMessage "x" needs a label, levels, a length and playing`, func() {
		VoiceMessage("x", levels, 0, playing, VoiceMessageOptions{})
	})
}
