package mail

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
)

func ana() Contact { return Contact{ID: "ana", Name: "Ana", Email: "ana@example.com", Phone: "123"} }

func TestContacts(t *testing.T) {
	selected := sig("")
	tt := open(t, func() { Contacts([]Contact{ana()}, selected, ContactsOptions{}) }, 500, 180)
	clicked(t, tt, "Ana", sound.Select)
	holds(t, "selected", selected, "ana")
	shows(t, tt, "A")
}

func TestContactCard(t *testing.T) {
	action := ""
	tt := open(t, func() { ContactCard(ana(), func(id string) { action += id + " " }, ContactCardOptions{}) }, 500, 300)
	clicked(t, tt, "Call", sound.Tap)
	clicked(t, tt, "Call", sound.Tap)
	clicked(t, tt, "Message", sound.Tap)
	if action != "call call message " {
		t.Errorf("action %q", action)
	}
}

func TestCallScreen(t *testing.T) {
	ended := sig(false)
	tt := uitest.Open(t, uitest.Padded(func() { CallScreen("Ana", now().Add(-65*time.Second), ended, CallScreenOptions{}) }), 500, 500)
	tt.Advance(100 * time.Millisecond)
	shows(t, tt, "01:05")
	clicked(t, tt, "End", sound.Close)
	holds(t, "ended", ended, true)
}

func TestIncomingCall(t *testing.T) {
	accepted, declined := sig(false), sig(false)
	tt := uitest.Open(t, uitest.Padded(func() { IncomingCall("Ana", accepted, declined, IncomingCallOptions{}) }), 500, 300)
	tt.Advance(100 * time.Millisecond)
	clicked(t, tt, "Accept", sound.Notify)
	clicked(t, tt, "Decline")
	holds(t, "accepted", accepted, true)
	holds(t, "declined", declined, false)
}

func TestCallControls(t *testing.T) {
	state := sig(CallState{Video: true})
	tt := open(t, func() { CallControls(state, CallControlsOptions{}) }, 600, 180)
	clicked(t, tt, "Mute", sound.Toggle)
	clicked(t, tt, "End", sound.Toggle)
	clicked(t, tt, "Video")
	holds(t, "state", state, CallState{Muted: true, Video: true, Ended: true})
}

func TestVideoGrid(t *testing.T) {
	tt := open(t, func() { VideoGrid([]Participant{{ID: "ana", Name: "Ana", Speaking: true}}) }, 500, 250)
	shows(t, tt, "Ana")
}

func TestParticipants(t *testing.T) {
	people := lists(Participant{ID: "ana", Name: "Ana", Muted: true})
	tt := open(t, func() { Participants(people, ParticipantsOptions{}) }, 500, 180)
	shows(t, tt, "Ana", "Muted")
	people.Set([]Participant{{ID: "ana", Name: "Ana", Speaking: true}})
	tt.Frame()
	shows(t, tt, "Speaking")
}

func TestScreenShare(t *testing.T) {
	sharing := sig(true)
	tt := open(t, func() { ScreenShare(sharing, ScreenShareOptions{}) }, 500, 180)
	clicked(t, tt, "Stop", sound.Close)
	holds(t, "sharing", sharing, false)
}

func voice() VoiceMessage {
	return VoiceMessage{ID: "v1", Sender: "Ana", Time: "1m", Transcript: "Call me"}
}

func TestVoicemail(t *testing.T) {
	playing := sig("")
	tt := open(t, func() { Voicemail([]VoiceMessage{voice()}, playing, VoicemailOptions{}) }, 500, 250)
	clicked(t, tt, "Play", sound.Toggle)
	holds(t, "playing", playing, "v1")
	shows(t, tt, "Call me")
}

func TestMessageTemplates(t *testing.T) {
	selected := sig("")
	replies := []SavedReply{{ID: "r1", Title: "Thanks", Body: "Thank you"}}
	tt := open(t, func() { MessageTemplates(replies, selected, MessageTemplatesOptions{}) }, 500, 220)
	clicked(t, tt, "Thanks", sound.Select)
	holds(t, "selected", selected, "r1")
}

func TestUnsubscribe(t *testing.T) {
	reason, confirmed, reported := sig(""), sig(false), 0
	tt := open(t, func() {
		Unsubscribe([]string{"Too many"}, reason, confirmed, UnsubscribeOptions{}).OnChange(func() { reported++ })
	}, 500, 300)
	clicked(t, tt, "Too many", sound.Select)
	clicked(t, tt, "Unsubscribe", sound.Success)
	holds(t, "reason", reason, "Too many")
	holds(t, "confirmed", confirmed, true)
	if reported != 2 {
		t.Errorf("%d changes for a reason and a confirmation", reported)
	}
}

func TestSpam(t *testing.T) {
	spam := sig(true)
	tt := open(t, func() { Spam(spam, SpamOptions{}) }, 500, 180)
	clicked(t, tt, "Not spam", sound.Tap)
	holds(t, "spam", spam, false)
}

func TestPriorityInbox(t *testing.T) {
	other := testMail()
	other.ID, other.Subject = "m2", "Later"
	tt := open(t, func() { PriorityInbox([]Mail{testMail()}, []Mail{other}, PriorityInboxOptions{}) }, 500, 350)
	shows(t, tt, "Important", "Other", "Later")
}

func TestMailSearch(t *testing.T) {
	query := sig(MailQuery{})
	tt := open(t, func() { MailSearch(query, MailSearchOptions{}) }, 500, 300)
	clicked(t, tt, "Has attachment", sound.Toggle)
	holds(t, "query", query, MailQuery{Attachments: true})
}

func TestUndoSend(t *testing.T) {
	visible := sig(true)
	tt := open(t, func() { UndoSend(visible, UndoSendOptions{}) }, 500, 180)
	clicked(t, tt, "Undo", sound.Close)
	holds(t, "visible", visible, false)
}

func TestReadingPane(t *testing.T) {
	selected, second := sig("m1"), testMail()
	second.ID, second.Subject, second.Body = "m2", "Second", "Second body"
	tt := open(t, func() { ReadingPane([]Mail{testMail(), second}, selected) }, 700, 350)
	clicked(t, tt, "Second", sound.Select)
	holds(t, "selected", selected, "m2")
	shows(t, tt, "Second body")
}
