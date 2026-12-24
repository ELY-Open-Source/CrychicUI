package mail

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestInbox(t *testing.T) {
	selected := sig("")
	tt := open(t, func() { Inbox([]Mail{testMail()}, selected, InboxOptions{}) }, 500, 220)
	clicked(t, tt, "Release", sound.Select)
	holds(t, "selected", selected, "m1")
}

func swipe(t *testing.T, tt *ui.Tester, by float32) {
	t.Helper()
	r := uitest.Find(t, tt, "Release")
	from := ui.Point{X: r.X + 5, Y: r.Y + 5}
	tt.Drag(from, ui.Point{X: from.X + by, Y: from.Y})
}

func TestMailRowSwipe(t *testing.T) {
	archived := sig(false)
	tt := open(t, func() { MailRow(testMail, archived) }, 500, 220)
	before := uitest.Baseline()
	swipe(t, tt, 495)
	tt.Advance(time.Second)
	holds(t, "archived", archived, true)
	uitest.Cues(t, before, sound.Swipe)
}

func TestMailRowSwipeWide(t *testing.T) {
	archived := sig(false)
	tt := open(t, func() { MailRow(testMail, archived) }, 900, 700)
	swipe(t, tt, 595)
	tt.Advance(3 * time.Second)
	holds(t, "archived", archived, true)
}

func TestMailRowShortSwipeReturns(t *testing.T) {
	archived := sig(false)
	tt := open(t, func() { MailRow(testMail, archived) }, 500, 220)
	at := uitest.Find(t, tt, "Release")
	before := uitest.Baseline()
	from := ui.Point{X: at.X + 5, Y: at.Y + 5}
	tt.Press(from, 0)
	tt.MoveTo(ui.Point{X: from.X + 60, Y: from.Y})
	if r := uitest.Find(t, tt, "Release"); r.X < at.X+50 {
		t.Errorf("row at %.1f did not follow from %.1f", r.X, at.X)
	}
	tt.Advance(time.Second)
	tt.Release(ui.Point{X: from.X + 60, Y: from.Y})
	settles(tt)
	if r := uitest.Find(t, tt, "Release"); r != at {
		t.Errorf("row rests at %v, want %v", r, at)
	}
	holds(t, "archived", archived, false)
	uitest.Cues(t, before)
}

func TestComposeWindow(t *testing.T) {
	value, sent := sig(Compose{To: "ana@example.com", Subject: "Release", Body: "Ready"}), 0
	tt := open(t, func() { ComposeWindow(value, func() { sent++ }, ComposeWindowOptions{}) }, 500, 400)
	clicked(t, tt, "Send", sound.Send)
	if sent != 1 {
		t.Errorf("sent %d times", sent)
	}
}

func TestComposeWindowValidation(t *testing.T) {
	value, sent := sig(Compose{To: "bad", Subject: "Release", Body: "Ready"}), 0
	tt := open(t, func() { ComposeWindow(value, func() { sent++ }, ComposeWindowOptions{}) }, 500, 400)
	uitest.Click(t, tt, "Send")
	if sent != 0 {
		t.Error("invalid message sent")
	}
	value.Set(Compose{To: "ana@example.com", Subject: "Release", Body: "Ready"})
	tt.Frame()
	uitest.Click(t, tt, "Send")
	if sent != 1 {
		t.Error("a corrected message is not sent")
	}
}

func TestRecipients(t *testing.T) {
	to := lists("ana@example.com", "ben@example.com")
	tt := open(t, func() { Recipients(to, lists[string](), lists[string](), RecipientsOptions{}) }, 600, 250)
	clicked(t, tt, "ana@example.com", sound.Pop)
	if got := to.Peek(); len(got) != 1 || got[0] != "ben@example.com" {
		t.Errorf("recipients %v", got)
	}
}

func TestFolders(t *testing.T) {
	selected := sig("inbox")
	folders := []Folder{{ID: "inbox", Name: "Inbox", Count: 2}, {ID: "sent", Name: "Sent"}}
	tt := open(t, func() { Folders(folders, selected) }, 500, 220)
	clicked(t, tt, "Sent", sound.Select)
	holds(t, "selected", selected, "sent")
	shows(t, tt, "2")
	clicked(t, tt, "Sent")
}

func TestMailLabels(t *testing.T) {
	selected := flags()
	tt := open(t, func() { MailLabels([]MailLabel{{ID: "work", Name: "Work", Color: red}}, selected) }, 500, 180)
	clicked(t, tt, "Work", sound.Toggle)
	if !selected.Peek()["work"] {
		t.Errorf("labels %v", selected.Peek())
	}
}

func twoMessages() []ThreadMessage {
	return []ThreadMessage{{ID: "m1", Sender: "Ana", Body: "First", Time: "09:00"}, {ID: "m2", Sender: "Ben", Body: "Last", Time: "10:00"}}
}

func TestMailThread(t *testing.T) {
	shown := flags("m2")
	tt := open(t, func() { MailThread(twoMessages(), shown) }, 500, 300)
	hides(t, tt, "First")
	shows(t, tt, "Last")
	clicked(t, tt, "Ana", sound.Toggle)
	shows(t, tt, "First")
	if !shown.Peek()["m1"] {
		t.Errorf("open %v", shown.Peek())
	}
}

func TestMailAttachments(t *testing.T) {
	tt := open(t, func() {
		MailAttachments([]Attachment{{ID: "n", Name: "notes.pdf", Size: 2048}}, MailAttachmentsOptions{})
	}, 500, 180)
	shows(t, tt, "notes.pdf", "2.0 KB")
}

func TestSnooze(t *testing.T) {
	at := sig(now())
	tt := open(t, func() { Snooze(at, SnoozeOptions{}) }, 500, 300)
	clicked(t, tt, "Tomorrow", sound.Select)
	want := tt.Now().AddDate(0, 0, 1)
	if got := at.Peek(); got.YearDay() != want.YearDay() || got.Hour() != 9 {
		t.Errorf("at %v want %v", got, want)
	}
}

func TestSendLater(t *testing.T) {
	at := sig(now())
	tt := open(t, func() { SendLater(at, SendLaterOptions{}) }, 500, 300)
	clicked(t, tt, "Tomorrow morning", sound.Select)
	if got := at.Peek(); got.Hour() != 9 || got.YearDay() != tt.Now().AddDate(0, 0, 1).YearDay() {
		t.Errorf("at %v", got)
	}
}

func TestNotification(t *testing.T) {
	opened := sig(false)
	tt := open(t, func() { Notification(Notice{ID: "n1", Text: "New reply", Time: "now"}, opened) }, 500, 180)
	clicked(t, tt, "New reply", sound.Tap)
	holds(t, "opened", opened, true)
}

func TestNotificationSettings(t *testing.T) {
	settings := lists(NotificationSetting{ID: "r", Event: "Replies", Email: true})
	tt := open(t, func() { NotificationSettings(settings, NotificationSettingsOptions{}) }, 500, 180)
	clicked(t, tt, "Replies Push", sound.Toggle)
	if got := settings.Peek()[0]; !got.Push || !got.Email {
		t.Errorf("settings %+v", got)
	}
}

func TestSignature(t *testing.T) {
	text := sig("Ana")
	tt := open(t, func() { Signature(text, SignatureOptions{}) }, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Signature")
	tt.Key(0, ui.KeyEnd)
	tt.Type("!")
	holds(t, "text", text, "Ana!")
	n := 0
	for _, s := range tt.Texts() {
		if s == "Ana!" {
			n++
		}
	}
	if n != 2 {
		t.Errorf("field and preview not both changed: %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick)
}

func away() AutoReply { return AutoReply{Start: now(), End: now().AddDate(0, 0, 1), Message: "Away"} }

func TestOutOfOffice(t *testing.T) {
	value := sig(away())
	tt := open(t, func() { OutOfOffice(value, OutOfOfficeOptions{}) }, 500, 350)
	clicked(t, tt, "Out of office", sound.Toggle)
	if !value.Peek().Enabled {
		t.Error("automatic reply disabled")
	}
}
