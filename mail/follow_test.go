package mail

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// TestEditsAndOutsideChanges edits as a user, then as the app.
func TestEditsAndOutsideChanges(t *testing.T) {
	click := func(name string) func(*testing.T, *ui.Tester) {
		return func(t *testing.T, tt *ui.Tester) { uitest.Click(t, tt, name) }
	}
	typed := func(field string) func(*testing.T, *ui.Tester) {
		return func(t *testing.T, tt *ui.Tester) {
			uitest.Click(t, tt, field)
			tt.Type("x")
		}
	}
	selected, reply, playing, contact := sig("a"), sig(""), sig(""), sig("")
	folder, reading, reason := sig("inbox"), sig("m1"), sig("")
	accepted, ended, sharing, spam, visible, opened := sig(false), sig(false), sig(true), sig(true), sig(true), sig(false)
	call, query, compose := sig(CallState{}), sig(MailQuery{}), sig(Compose{})
	reply2, signature, labels, thread := sig(away()), sig("Ana"), flags(), flags()
	to, none := lists("ana@example.com", "ben@example.com"), lists[string]()
	settings := lists(NotificationSetting{ID: "r", Event: "Replies"})
	snoozed, later := sig(now()), sig(now())
	second := testMail()
	second.ID, second.Subject, second.Body = "m2", "Second", "Second body"
	for _, tc := range []struct {
		name string
		view func() ui.Element
		edit func(*testing.T, *ui.Tester)
		set  func()
	}{
		{"Inbox", func() ui.Element { return Inbox(twoMails(), selected, InboxOptions{}) }, click("Crash fix"), func() { selected.Set("a") }},
		{"MessageTemplates", func() ui.Element {
			return MessageTemplates([]SavedReply{{ID: "r", Title: "Thanks", Body: "x"}}, reply, MessageTemplatesOptions{})
		}, click("Thanks"), func() { reply.Set("") }},
		{"Voicemail", func() ui.Element { return Voicemail([]VoiceMessage{voice()}, playing, VoicemailOptions{}) }, click("Play"), func() { playing.Set("") }},
		{"Contacts", func() ui.Element { return Contacts([]Contact{ana()}, contact, ContactsOptions{}) }, click("Ana"), func() { contact.Set("") }},
		{"Folders", func() ui.Element {
			return Folders([]Folder{{ID: "inbox", Name: "Inbox"}, {ID: "sent", Name: "Sent"}}, folder)
		}, click("Sent"), func() { folder.Set("inbox") }},
		{"ReadingPane", func() ui.Element { return ReadingPane([]Mail{testMail(), second}, reading) }, click("Second"), func() { reading.Set("m1") }},
		{"Unsubscribe", func() ui.Element { return Unsubscribe([]string{"Too many"}, reason, sig(false), UnsubscribeOptions{}) },
			click("Too many"), func() { reason.Set("") }},
		{"IncomingCall", func() ui.Element { return IncomingCall("Ana", accepted, sig(false), IncomingCallOptions{}) }, click("Accept"), func() { accepted.Set(false) }},
		{"CallScreen", func() ui.Element { return CallScreen("Ana", now().Add(-time.Minute), ended, CallScreenOptions{}) }, click("End"), func() { ended.Set(false) }},
		{"ScreenShare", func() ui.Element { return ScreenShare(sharing, ScreenShareOptions{}) }, click("Stop"), func() { sharing.Set(true) }},
		{"Spam", func() ui.Element { return Spam(spam, SpamOptions{}) }, click("Not spam"), func() { spam.Set(true) }},
		{"UndoSend", func() ui.Element { return UndoSend(visible, UndoSendOptions{}) }, click("Undo"), func() { visible.Set(true) }},
		{"Notification", func() ui.Element { return Notification(Notice{ID: "n", Text: "New reply", Time: "now"}, opened) }, click("New reply"), func() { opened.Set(false) }},
		{"CallControls", func() ui.Element { return CallControls(call, CallControlsOptions{}) }, click("Mute"), func() { call.Set(CallState{}) }},
		{"MailSearch filter", func() ui.Element { return MailSearch(query, MailSearchOptions{}) }, click("Has link"), func() { query.Set(MailQuery{}) }},
		{"MailSearch text", func() ui.Element { return MailSearch(query, MailSearchOptions{}) }, typed("From"), func() { query.Set(MailQuery{}) }},
		{"ComposeWindow to", func() ui.Element { return ComposeWindow(compose, func() {}, ComposeWindowOptions{}) }, typed("To"), func() { compose.Set(Compose{}) }},
		{"ComposeWindow body", func() ui.Element { return ComposeWindow(compose, func() {}, ComposeWindowOptions{}) }, typed("Message"), func() { compose.Set(Compose{}) }},
		{"OutOfOffice", func() ui.Element { return OutOfOffice(reply2, OutOfOfficeOptions{}) }, click("Out of office"), func() { reply2.Set(away()) }},
		{"Signature", func() ui.Element { return Signature(signature, SignatureOptions{}) }, typed("Signature"), func() { signature.Set("Ana") }},
		{"MailLabels", func() ui.Element { return MailLabels([]MailLabel{{ID: "w", Name: "Work", Color: red}}, labels) }, click("Work"), func() { labels.Set(map[string]bool{}) }},
		{"MailThread", func() ui.Element { return MailThread(twoMessages(), thread) }, click("Ana"), func() { thread.Set(map[string]bool{}) }},
		{"Recipients", func() ui.Element { return Recipients(to, none, none, RecipientsOptions{}) }, click("ana@example.com"),
			func() { to.Set([]string{"ana@example.com", "ben@example.com"}) }},
		{"NotificationSettings", func() ui.Element { return NotificationSettings(settings, NotificationSettingsOptions{}) }, click("Replies Email"),
			func() { settings.Set([]NotificationSetting{{ID: "r", Event: "Replies"}}) }},
		{"Snooze", func() ui.Element { return Snooze(snoozed, SnoozeOptions{}) }, click("Tomorrow"), func() { snoozed.Set(now()) }},
		{"SendLater", func() ui.Element { return SendLater(later, SendLaterOptions{}) }, click("Monday morning"), func() { later.Set(now()) }},
	} {
		changes := 0
		tt := open(t, func() { tc.view().OnChange(func() { changes++ }) }, 700, 500)
		tc.edit(t, tt)
		settles(tt)
		if changes != 1 {
			t.Errorf("%s: %d changes for one edit", tc.name, changes)
		}
		look := tt.Image()
		tc.set()
		tt.Frame()
		settles(tt)
		if slices.Equal(look.Pix, tt.Image().Pix) {
			t.Errorf("%s: a change from outside does not show", tc.name)
		}
		if changes != 1 {
			t.Errorf("%s: the app's own change was reported", tc.name)
		}
	}
}

func TestListsFollow(t *testing.T) {
	m := sig(testMail())
	tt := open(t, func() { MailRow(m.Get, sig(false)) }, 500, 220)
	m.Set(Mail{ID: "m1", Sender: "Ben", Subject: "Beta", Time: "11:00"})
	tt.Frame()
	shows(t, tt, "Ben", "Beta", "11:00")
	hides(t, tt, "Notes")

	people := lists(Participant{ID: "a", Name: "Ana"})
	tt = open(t, func() { VideoGrid(people) }, 500, 400)
	wide := uitest.Find(t, tt, "Ana")
	people.Set([]Participant{{ID: "a", Name: "Ana"}, {ID: "b", Name: "Ben"}, {ID: "c", Name: "Cem"}})
	settles(tt)
	shows(t, tt, "Ben", "Cem")
	if a, b := uitest.Find(t, tt, "Ana"), uitest.Find(t, tt, "Ben"); a.Y != b.Y || b.X <= a.X || a.X != wide.X {
		t.Errorf("two columns: Ana %v, Ben %v", a, b)
	}
}

func TestLaterBadValuesPanic(t *testing.T) {
	selected := sig("m1")
	open(t, func() { ReadingPane([]Mail{testMail()}, selected) }, 600, 400)
	uitest.Panics(t, `mail: ReadingPane selection "zz" needs a message with a body`, func() { selected.Set("zz") })
	selected.Set("m1")
	playing := sig("")
	open(t, func() { Voicemail([]VoiceMessage{voice()}, playing, VoicemailOptions{}) }, 600, 400)
	uitest.Panics(t, "mail: Voicemail needs messages and valid state", func() { playing.Set("zz") })
	playing.Set("")
	at := sig(now())
	open(t, func() { Snooze(at, SnoozeOptions{}) }, 600, 400)
	uitest.Panics(t, "mail: Snooze needs a time", func() { at.Set(time.Time{}) })
	at.Set(now())
	value := sig(away())
	open(t, func() { OutOfOffice(value, OutOfOfficeOptions{}) }, 600, 400)
	uitest.Panics(t, "mail: OutOfOffice needs a valid range", func() { value.Set(AutoReply{}) })
	value.Set(away())
	refuses(t, "mail: SendLater needs a time", func() { SendLater(sig(time.Time{}), SendLaterOptions{}) })
	refuses(t, `mail: CallScreen "Ana" needs a past start and state`,
		func() { CallScreen("Ana", now().Add(time.Hour), sig(false), CallScreenOptions{}) })
}

func TestSendHandsTheFocusOn(t *testing.T) {
	value := sig(Compose{To: "ana@example.com", Subject: "Release", Body: "Ready"})
	tt := open(t, func() { ComposeWindow(value, func() { value.Set(Compose{}) }, ComposeWindowOptions{}) }, 500, 400)
	if err := tt.Focus("Send"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != (Compose{}) || !tt.Focused("To") {
		t.Errorf("value %+v, To focused %v", value.Peek(), tt.Focused("To"))
	}
}

func TestRefusedEditGoesBack(t *testing.T) {
	query := sig(MailQuery{Text: "a"})
	tt := open(t, func() {
		MailSearch(query, MailSearchOptions{}).OnChange(func() { query.Set(MailQuery{Text: "a"}) })
	}, 500, 300)
	uitest.Click(t, tt, "Search mail")
	tt.Type("b")
	shows(t, tt, "a")
	hides(t, tt, "ab", "ba")
}

func TestChoicesMoveWithTheHour(t *testing.T) {
	at := sig(now())
	tt := open(t, func() { Snooze(at, SnoozeOptions{}) }, 500, 300)
	first, _ := laterToday(tt.Now())
	shows(t, tt, first.Format("Mon 15:04"))
	tt.Advance(time.Hour)
	next, _ := laterToday(tt.Now())
	shows(t, tt, next.Format("Mon 15:04"))
	if first.Equal(next) {
		t.Fatal("the hour did not change")
	}
}

func TestSpacingScalesTheParts(t *testing.T) {
	var c *ui.Context
	tt := open(t, func() {
		c = ui.Current()
		NotificationSettings(lists(NotificationSetting{ID: "r", Event: "Replies"}), NotificationSettingsOptions{})
		Voicemail([]VoiceMessage{voice()}, sig(""), VoicemailOptions{})
	}, 600, 600)
	size := func(name string) ui.Point {
		r := uitest.Find(t, tt, name)
		return ui.Point{X: r.W, Y: r.H}
	}
	toggled, play := size("Replies Email"), size("Play")
	th := *c.Theme()
	th.Spacing = 6
	c.SetTheme(&th)
	settles(tt)
	if got := size("Replies Email"); toggled != (ui.Point{X: 36, Y: 20}) || got != (ui.Point{X: 54, Y: 30}) {
		t.Errorf("switch %v, then %v", toggled, got)
	}
	if got := size("Play"); play != (ui.Point{X: 36, Y: 36}) || got != (ui.Point{X: 54, Y: 54}) {
		t.Errorf("play %v, then %v", play, got)
	}
}
