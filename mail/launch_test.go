package mail

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestInboxIdentityAndEmpty(t *testing.T) {
	mails, selected := lists(twoMails()...), sig("")
	tt := open(t, func() { Inbox(mails, selected, InboxOptions{}) }, 500, 400)
	shows(t, tt, "1 unread")
	swapUnderPress(t, tt, "Launch", func() { swap2(mails) })
	if selected.Peek() == "b" {
		t.Error("release picked the mail that slid in")
	}
	mails.Set(nil)
	tt.Frame()
	shows(t, tt, "No mail here")
	hides(t, tt, "1 unread", "Launch")
	refuses(t, `mail: Inbox has an empty or repeated "a"`, func() {
		Inbox([]Mail{twoMails()[0], twoMails()[0]}, selected, InboxOptions{})
	})
}

func TestLabelsAndTemplatesKeepIdentity(t *testing.T) {
	labels, on := lists(MailLabel{ID: "launch", Name: "Launch"}, MailLabel{ID: "bugs", Name: "Bugs"}), flags()
	tt := open(t, func() { MailLabels(labels, on) }, 500, 200)
	swapUnderPress(t, tt, "Launch", func() { swap2(labels) })
	if on.Peek()["bugs"] {
		t.Error("toggled the label that slid in")
	}
	replies, selected := lists(SavedReply{ID: "a", Title: "Thanks", Body: "x"}, SavedReply{ID: "b", Title: "Later", Body: "y"}), sig("")
	tt = open(t, func() { MessageTemplates(replies, selected, MessageTemplatesOptions{}) }, 500, 400)
	swapUnderPress(t, tt, "Thanks", func() { swap2(replies) })
	if got := selected.Peek(); got == "b" {
		t.Errorf("selected the reply that slid in: %q", got)
	}
}

func TestAttachmentsSummary(t *testing.T) {
	files := lists(Attachment{ID: "n", Name: "notes.pdf", Size: 2048})
	tt := open(t, func() { MailAttachments(files, MailAttachmentsOptions{}) }, 500, 200)
	shows(t, tt, "1 attachment · 2.0 KB")
	files.Set(append(files.Peek(), Attachment{ID: "m", Name: "map.png", Size: 1024}))
	tt.Frame()
	shows(t, tt, "2 attachments · 3.0 KB")
	refuses(t, `mail: MailAttachments has an invalid file "b"`, func() {
		MailAttachments([]Attachment{{ID: "a", Name: "a", Size: math.MaxInt64}, {ID: "b", Name: "b", Size: 1}}, MailAttachmentsOptions{})
	})
}

func TestLaterTodayHoldsWithinTheHour(t *testing.T) {
	zone := time.FixedZone("test", 0)
	a, okA := laterToday(time.Date(2026, 10, 23, 10, 5, 0, 0, zone))
	b, okB := laterToday(time.Date(2026, 10, 23, 10, 50, 0, 0, zone))
	if !okA || !okB || !a.Equal(b) || a.Hour() != 13 || a.Minute() != 0 {
		t.Errorf("later %v and %v differ within one hour", a, b)
	}
}

func TestSendLaterChoicesDiffer(t *testing.T) {
	at := sig(now())
	tt := open(t, func() { SendLater(at, SendLaterOptions{}) }, 500, 400)
	uitest.Click(t, tt, "Monday morning")
	if !at.Peek().Equal(mondayAfter(tt.Now())) {
		t.Errorf("at %v", at.Peek())
	}
	sunday := time.Date(2026, 10, 25, 20, 0, 0, 0, time.UTC)
	for _, now := range []time.Time{sunday, sunday.AddDate(0, 0, 1), sunday.AddDate(0, 0, 6)} {
		m := mondayAfter(now)
		if m.Weekday() != time.Monday || m.Hour() != 9 || m.Sub(now) <= 24*time.Hour {
			t.Errorf("from %v, Monday choice %v is not past tomorrow", now.Weekday(), m)
		}
	}
}

func TestOutOfOfficeFoldsFields(t *testing.T) {
	value := sig(away())
	tt := open(t, func() { OutOfOffice(value, OutOfOfficeOptions{}) }, 500, 400)
	hides(t, tt, "Start")
	shows(t, tt, "Automatic replies are off")
	uitest.Click(t, tt, "Out of office")
	settles(tt)
	shows(t, tt, "Start")
	if !tt.HasText("Replying") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestContactsLetters(t *testing.T) {
	people := lists(Contact{ID: "s", Name: "Sofia Rossi", Email: "s@x.io"}, Contact{ID: "d", Name: "Daniel Okafor", Email: "d@x.io"})
	tt := open(t, func() { Contacts(people, sig(""), ContactsOptions{}) }, 500, 400)
	d, s := uitest.Find(t, tt, "D"), uitest.Find(t, tt, "S")
	if d.W == 0 || s.Y <= d.Y {
		t.Errorf("letters not sorted: D %v S %v", d, s)
	}
	people.Set(nil)
	tt.Frame()
	shows(t, tt, "No contacts")
	hides(t, tt, "D", "S")
}

func TestCallLoopsStop(t *testing.T) {
	sharing := sig(true)
	tt := open(t, func() { ScreenShare(sharing, ScreenShareOptions{}) }, 500, 200)
	if !tt.Animating() {
		t.Error("a live share does not beat")
	}
	uitest.Click(t, tt, "Stop")
	settles(tt)
	still(t, tt, "stopped share")
	playing, m := sig("v1"), voice()
	tt = open(t, func() { Voicemail([]VoiceMessage{m}, playing, VoicemailOptions{}) }, 500, 400)
	if !tt.Animating() {
		t.Error("a playing voicemail does not sweep")
	}
	uitest.Click(t, tt, "Pause")
	settles(tt)
	still(t, tt, "paused voicemail")
	hides(t, tt, m.Transcript)
}

func TestClockPastAnHour(t *testing.T) {
	if got := clock(time.Hour + 65*time.Second); got != "1:01:05" {
		t.Errorf("clock %q", got)
	}
	if got := clock(65 * time.Second); got != "01:05" {
		t.Errorf("clock %q", got)
	}
}

func TestUnsubscribeDoneNote(t *testing.T) {
	reason, confirmed := sig(""), sig(false)
	tt := open(t, func() {
		Unsubscribe([]string{"Too many", "Never signed up"}, reason, confirmed, UnsubscribeOptions{})
	}, 500, 500)
	uitest.Click(t, tt, "Never signed up")
	uitest.Click(t, tt, "Unsubscribe")
	holds(t, "confirmed", confirmed, true)
	shows(t, tt, "You are unsubscribed")
	refuses(t, `mail: Unsubscribe has an empty or repeated "Other"`, func() {
		Unsubscribe([]string{"Other", "Other"}, reason, confirmed, UnsubscribeOptions{})
	})
}

func TestPriorityInboxEmptyAndRepeats(t *testing.T) {
	tt := open(t, func() { PriorityInbox(twoMails(), []Mail(nil), PriorityInboxOptions{}) }, 500, 500)
	shows(t, tt, "Nothing here")
	refuses(t, `mail: PriorityInbox has an empty or repeated "a"`, func() {
		PriorityInbox(twoMails()[:1], twoMails()[:1], PriorityInboxOptions{})
	})
}

func TestReadingPaneKeepsIdentity(t *testing.T) {
	all := append([]Mail{{ID: "c", Sender: "Priya Nair", Subject: "Copy pass", Time: "Mon"}}, twoMails()...)
	all[0], all[1], all[2] = all[2], all[0], all[1] // Crash fix, Copy pass, Launch
	all[2].Body = "Three items left"
	mails, selected := lists(all...), sig("a")
	tt := open(t, func() { ReadingPane(mails, selected) }, 700, 400)
	swapUnderPress(t, tt, "Crash fix", func() { swap2(mails) })
	if selected.Peek() == "c" {
		t.Error("release selected the mail that slid in")
	}
	refuses(t, `mail: ReadingPane selection "zz" needs a message with a body`, func() { ReadingPane(mails, sig("zz")) })
}

func TestRecipientsLabelsAndRepeats(t *testing.T) {
	to, none := lists("maya@atlas.app"), lists[string]()
	tt := open(t, func() { Recipients(to, none, none, RecipientsOptions{}) }, 600, 300)
	uitest.Click(t, tt, "Remove maya@atlas.app")
	if len(to.Peek()) != 0 {
		t.Errorf("to %v", to.Peek())
	}
	refuses(t, `mail: Recipients Cc has an invalid address "nope"`, func() { Recipients(to, lists("nope"), none, RecipientsOptions{}) })
}

func TestDateMovesTheOther(t *testing.T) {
	value := sig(away())
	v := value.Peek()
	v.Enabled = true
	value.Set(v)
	changes := 0
	tt := open(t, func() { OutOfOffice(value, OutOfOfficeOptions{}).OnChange(func() { changes++ }) }, 600, 700)
	before := value.Peek()
	uitest.Click(t, tt, "Start")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	settles(tt)
	after := value.Peek()
	if after.Start.Equal(before.Start) || after.End.Before(after.Start) || !after.End.Equal(after.Start) {
		t.Errorf("start a week on gives %v to %v, from %v to %v", after.Start, after.End, before.Start, before.End)
	}
	if changes != 1 {
		t.Errorf("%d changes for one date", changes)
	}
}
