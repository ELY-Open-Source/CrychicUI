package mail

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var red, blue = s.RGB(255, 0, 0), s.RGB(0, 0, 255)

// narrow puts a view in a 320-DIP column.
func narrow(view func()) func() {
	return func() { ui.Column().Style(s.Width(320)).Children(view) }
}

func inside(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	r := uitest.Find(t, tt, name)
	if r.W == 0 {
		t.Fatalf("%q has no width: %q", name, tt.Texts())
	}
	if r.X+r.W > 330.5 {
		t.Errorf("%q ends at %.1f, past 330", name, r.X+r.W)
	}
}

func TestContactsDottedI(t *testing.T) {
	people := []Contact{
		{ID: "irene", Name: "Irene Adler", Email: "irene@atlas.app"},
		{ID: "jules", Name: "Jules Martin", Email: "jules@atlas.app"},
		{ID: "irmak", Name: "ırmak Çelik", Email: "irmak@atlas.app"},
	}
	tt := open(t, func() { Contacts(people, sig(""), ContactsOptions{}) }, 500, 400)
	n := 0
	for _, s := range tt.Texts() {
		if s == "I" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d I groups: %q", n, tt.Texts())
	}
	shows(t, tt, "Irene Adler", "ırmak Çelik")
}

func TestLaterTodayLocalHour(t *testing.T) {
	kathmandu := time.FixedZone("NPT", 5*3600+45*60)
	early, _ := laterToday(time.Date(2026, 10, 24, 10, 5, 0, 0, kathmandu))
	late, _ := laterToday(time.Date(2026, 10, 24, 10, 50, 0, 0, kathmandu))
	if !early.Equal(late) || early.Hour() != 13 || early.Minute() != 0 {
		t.Errorf("10:05 gives %v, 10:50 gives %v", early, late)
	}
	helsinki, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2027, 10, 31, 0, 30, 0, 0, helsinki)
	if later, _ := laterToday(now); later.Sub(now) != 150*time.Minute {
		t.Errorf("repeated hour: %v is %v after %v", later, later.Sub(now), now)
	}
}

func TestRepeatChoiceReportsOnce(t *testing.T) {
	for _, tc := range []struct {
		name, choice string
		view         func(at *ui.Signal[time.Time]) ui.Element
	}{
		{"Snooze", "Tomorrow", func(at *ui.Signal[time.Time]) ui.Element { return Snooze(at, SnoozeOptions{}) }},
		{"SendLater", "Tomorrow morning", func(at *ui.Signal[time.Time]) ui.Element { return SendLater(at, SendLaterOptions{}) }},
	} {
		at, changes := sig(now()), 0
		tt := open(t, func() { tc.view(at).OnChange(func() { changes++ }) }, 500, 300)
		uitest.Click(t, tt, tc.choice)
		tt.Advance(time.Second)
		uitest.Click(t, tt, tc.choice)
		if changes != 1 {
			t.Errorf("%s: %d changes for one new value", tc.name, changes)
		}
	}
}

func TestChipsStayInside(t *testing.T) {
	long := "Customer support and escalation for Europe and Asia Pacific"
	labels := []MailLabel{{ID: "work", Name: "Work", Color: red}, {ID: "cs", Name: long, Color: blue}}
	inside(t, open(t, narrow(func() { MailLabels(labels, flags()) }), 600, 300), long)
	inside(t, open(t, narrow(func() { MailLabels(labels, flags("cs")) }), 600, 300), long)

	to := "customer.support.escalations.europe.asiapacific@atlas.app"
	tt := open(t, narrow(func() { Recipients(lists(to), lists[string](), lists[string](), RecipientsOptions{}) }), 600, 300)
	inside(t, tt, "Remove "+to)
}

func TestVideoCaptionInsideTile(t *testing.T) {
	long := "Bartholomew Montgomery-Fitzwilliam"
	people := []Participant{
		{ID: "a", Name: "Maya Chen"}, {ID: "b", Name: "Daniel Okafor"}, {ID: "c", Name: "Priya Nair"},
		{ID: "d", Name: "Lucas Martin"}, {ID: "e", Name: "Sofia Rossi"}, {ID: "f", Name: long, Muted: true},
	}
	inside(t, open(t, narrow(func() { VideoGrid(people) }), 600, 400), long)
}

func TestAttachmentNamesUnique(t *testing.T) {
	refuses(t, `mail: MailAttachments has an empty or repeated "launch.pdf"`, func() {
		MailAttachments([]Attachment{{ID: "a", Name: "launch.pdf", Size: 10}, {ID: "b", Name: "launch.pdf", Size: 20}}, MailAttachmentsOptions{})
	})
	refuses(t, "mail: MailAttachments duplicate key a (keys must be unique)", func() {
		MailAttachments([]Attachment{{ID: "a", Name: "launch.pdf"}, {ID: "a", Name: "notes.pdf"}}, MailAttachmentsOptions{})
	})
}
