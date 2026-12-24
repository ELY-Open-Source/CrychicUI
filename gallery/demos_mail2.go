package gallery

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/mail"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func demoSignature(log func(string)) {
	text := ui.NewSignal("Maya Chen\nProduct lead, Atlas\nmaya.chen@atlas.app")
	ui.Column().Style(s.Width(400)).Children(func() {
		mail.Signature(text, mail.SignatureOptions{}).
			OnChange(func() { log("runes " + fmt.Sprint(utf8.RuneCountInString(text.Peek()))) })
	})
}

func demoOutOfOffice(log func(string)) {
	now := ui.Current().Now()
	value := ui.NewSignal(mail.AutoReply{Enabled: true, Start: now, End: now.AddDate(0, 0, 7),
		Message: "I'm away with little access to mail. For launch questions, write to Daniel Okafor."})
	ui.Column().Style(s.Width(420)).Children(func() {
		mail.OutOfOffice(value, mail.OutOfOfficeOptions{}).OnChange(func() { log("away " + fmt.Sprint(value.Peek().Enabled)) })
	})
}

// demoPeople is the launch team's address book.
func demoPeople() []mail.Contact {
	return []mail.Contact{
		{ID: "maya", Name: "Maya Chen", Email: "maya.chen@atlas.app", Role: "Product lead"},
		{ID: "daniel", Name: "Daniel Okafor", Email: "daniel.okafor@atlas.app", Role: "Backend engineer"},
		{ID: "priya", Name: "Priya Nair", Email: "priya.nair@atlas.app", Phone: "+1 415 555 0142", Role: "Product designer"},
		{ID: "lucas", Name: "Lucas Martin", Email: "lucas.martin@atlas.app", Role: "Android engineer"},
		{ID: "sofia", Name: "Sofia Rossi", Email: "sofia.rossi@atlas.app", Role: "QA lead"},
		{ID: "david", Name: "David Kim", Email: "david.kim@atlas.app", Role: "Support"},
	}
}

func demoContacts(log func(string)) {
	selected := ui.NewSignal("maya")
	ui.Column().Style(s.Width(360)).Children(func() {
		mail.Contacts(demoPeople(), selected, mail.ContactsOptions{}).OnChange(func() { log("contact " + selected.Peek()) })
	})
}

func demoContactCard(log func(string)) {
	ui.Column().Style(s.Width(340)).Children(func() {
		mail.ContactCard(demoPeople()[2], func(id string) { log("action " + id) }, mail.ContactCardOptions{})
	})
}

func demoCallScreen(log func(string)) {
	ended, started := ui.NewSignal(false), ui.Current().Now().Add(-4*time.Minute-12*time.Second)
	ui.Column().Style(s.Width(360)).Children(func() {
		mail.CallScreen("Daniel Okafor", started, ended, mail.CallScreenOptions{}).
			OnChange(func() { log("ended " + fmt.Sprint(ended.Peek())) })
	})
}

func demoIncomingCall(log func(string)) {
	accepted, declined := ui.NewSignal(false), ui.NewSignal(false)
	ui.Column().Style(s.Width(360)).Children(func() {
		mail.IncomingCall("Priya Nair", accepted, declined, mail.IncomingCallOptions{}).
			OnChange(func() { log(fmt.Sprintf("accepted %v declined %v", accepted.Peek(), declined.Peek())) })
	})
}

func demoCallControls(log func(string)) {
	state := ui.NewSignal(mail.CallState{Video: true})
	ui.Column().Style(s.Width(420)).Children(func() {
		mail.CallControls(state, mail.CallControlsOptions{}).
			OnChange(func() { log(fmt.Sprintf("muted %v ended %v", state.Peek().Muted, state.Peek().Ended)) })
	})
}

// demoCall is the launch stand-up's call.
func demoCall() []mail.Participant {
	return []mail.Participant{
		{ID: "maya", Name: "Maya Chen", Speaking: true}, {ID: "daniel", Name: "Daniel Okafor"},
		{ID: "priya", Name: "Priya Nair"}, {ID: "lucas", Name: "Lucas Martin", Muted: true},
	}
}

func demoVideoGrid(func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() { mail.VideoGrid(demoCall()) })
}

func demoParticipants(func(string)) {
	people := append(demoCall(), mail.Participant{ID: "sofia", Name: "Sofia Rossi", Muted: true})
	ui.Column().Style(s.Width(380)).Children(func() { mail.Participants(people, mail.ParticipantsOptions{}) })
}

func demoScreenShare(log func(string)) {
	sharing := ui.NewSignal(true)
	ui.Column().Style(s.Width(440)).Children(func() {
		mail.ScreenShare(sharing, mail.ScreenShareOptions{Detail: "Atlas 2.0 roadmap · Keynote"}).
			OnChange(func() { log("sharing " + fmt.Sprint(sharing.Peek())) })
	})
}

func demoVoicemail(log func(string)) {
	playing := ui.NewSignal("")
	messages := []mail.VoiceMessage{
		{ID: "v1", Sender: "Daniel Okafor", Time: "10:24", Length: 38 * time.Second,
			Transcript: "Hey, the beta build is up. Give it a spin on your phone when you get a minute."},
		{ID: "v2", Sender: "David Kim", Time: "Yesterday", Length: 1*time.Minute + 12*time.Second,
			Transcript: "Support is ready for launch. We have answers for the top ten offline questions."},
		{ID: "v3", Sender: "Sofia Rossi", Time: "Mon", Length: 21 * time.Second,
			Transcript: "Quick one: two tests are flaky on Android 15. I quarantined them until Friday."},
	}
	ui.Column().Style(s.Width(440)).Children(func() {
		mail.Voicemail(messages, playing, mail.VoicemailOptions{}).OnChange(func() { log("playing " + playing.Peek()) })
	})
}

func demoMessageTemplates(log func(string)) {
	selected := ui.NewSignal("")
	replies := []mail.SavedReply{
		{ID: "thanks", Title: "Thanks, on it", Body: "Thanks for the heads-up. I'm on it and will reply by end of day."},
		{ID: "later", Title: "Next week", Body: "Good idea. Let's pick this up after the launch next week."},
		{ID: "review", Title: "Ready for review", Body: "The change is ready for review. The test plan is in the description."},
		{ID: "away", Title: "Out until Monday", Body: "I'm out until Monday. For urgent launch issues, ask Daniel Okafor."},
	}
	ui.Column().Style(s.Width(420)).Children(func() {
		mail.MessageTemplates(replies, selected, mail.MessageTemplatesOptions{}).OnChange(func() { log("reply " + selected.Peek()) })
	})
}

func demoUnsubscribe(log func(string)) {
	reason, confirmed := ui.NewSignal(""), ui.NewSignal(false)
	reasons := []string{"I get too many emails", "The content isn't relevant to me", "I never signed up", "Other"}
	ui.Column().Style(s.Width(400)).Children(func() {
		mail.Unsubscribe(reasons, reason, confirmed, mail.UnsubscribeOptions{}).OnChange(func() {
			if confirmed.Peek() {
				log("confirmed")
			} else {
				log("reason picked")
			}
		})
	})
}

func demoSpam(log func(string)) {
	spam := ui.NewSignal(true)
	ui.Column().Style(s.Width(440)).Children(func() {
		mail.Spam(spam, mail.SpamOptions{}).OnChange(func() { log("spam " + fmt.Sprint(spam.Peek())) })
	})
}

func demoPriorityInbox(func(string)) {
	m := demoMails()
	ui.Column().Style(s.Width(440)).Children(func() {
		mail.PriorityInbox(m[:2], m[3:], mail.PriorityInboxOptions{})
	})
}

func demoMailSearch(log func(string)) {
	query := ui.NewSignal(mail.MailQuery{Text: "launch", From: "maya.chen@atlas.app"})
	ui.Column().Style(s.Width(420)).Children(func() {
		mail.MailSearch(query, mail.MailSearchOptions{}).OnChange(func() {
			q := query.Peek()
			log(fmt.Sprintf("runes %d attachments %v", utf8.RuneCountInString(q.Text), q.Attachments))
		})
	})
}

func demoUndoSend(log func(string)) {
	visible := ui.NewSignal(true)
	ui.Column().Style(s.Width(400)).Children(func() {
		mail.UndoSend(visible, mail.UndoSendOptions{}).OnChange(func() { log("visible " + fmt.Sprint(visible.Peek())) })
	})
}

func demoReadingPane(log func(string)) {
	selected := ui.NewSignal("m1")
	ui.Column().Style(s.Width(520)).Children(func() {
		mail.ReadingPane(demoMails()[:4], selected).OnChange(func() { log("reading " + selected.Peek()) })
	})
}
