package mail

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
)

func TestRecipientIdentityDuringReorder(t *testing.T) {
	to, none := lists("ana@example.com", "ben@example.com"), lists[string]()
	tt := open(t, func() { Recipients(to, none, none, RecipientsOptions{}) }, 600, 250)
	followPress(t, tt, "ana@example.com", func() { swap2(to) })
	if got := to.Peek(); len(got) != 1 || got[0] != "ben@example.com" {
		t.Errorf("wrong recipient removed: %v", got)
	}
}

func TestNotificationSettingIdentityDuringReorder(t *testing.T) {
	settings := lists(NotificationSetting{ID: "r", Event: "Replies"}, NotificationSetting{ID: "m", Event: "Mentions"})
	tt := open(t, func() { NotificationSettings(settings, NotificationSettingsOptions{}) }, 600, 250)
	followPress(t, tt, "Replies Push", func() { swap2(settings) })
	if got := settings.Peek(); !got[1].Push || got[0].Push {
		t.Errorf("wrong setting toggled: %+v", got)
	}
}

func TestUnsubscribeReasonIdentityDuringReorder(t *testing.T) {
	reasons, reason := lists("Too many", "Other"), sig("")
	tt := open(t, func() { Unsubscribe(reasons, reason, sig(false), UnsubscribeOptions{}) }, 500, 300)
	followPress(t, tt, "Too many", func() { swap2(reasons) })
	holds(t, "reason", reason, "Too many")
}

func TestMailRowArchiveConsumed(t *testing.T) {
	archived := sig(false)
	tt := open(t, func() { MailRow(testMail, archived) }, 500, 220)
	swipe(t, tt, 495)
	tt.Advance(3 * time.Second)
	if !archived.Peek() {
		t.Fatal("message not archived")
	}
	before := uitest.Baseline()
	archived.Set(false)
	tt.Frame()
	tt.Advance(3 * time.Second)
	holds(t, "archived again", archived, false)
	uitest.Cues(t, before)
}

func TestEndedCallFreezesDuration(t *testing.T) {
	tt := open(t, func() { CallScreen("Ana", now().Add(-65*time.Second), sig(true), CallScreenOptions{}) }, 500, 400)
	shows(t, tt, "01:05")
	tt.Advance(2 * time.Second)
	shows(t, tt, "01:05")
}

func TestCallerEndedCallFreezesCurrentDuration(t *testing.T) {
	ended := sig(false)
	tt := open(t, func() { CallScreen("Ana", now().Add(-65*time.Second), ended, CallScreenOptions{}) }, 500, 400)
	ended.Set(true)
	tt.Frame()
	shows(t, tt, "01:07", "Call ended")
	tt.Advance(2 * time.Second)
	shows(t, tt, "01:07")
	ended.Set(false)
	tt.Advance(time.Second)
	shows(t, tt, "01:10", "Connected")
}

func TestLaterTodayBoundary(t *testing.T) {
	zone := time.FixedZone("test", 0)
	evening := time.Date(2026, 10, 23, 22, 0, 0, 0, zone)
	if _, ok := laterToday(evening); ok {
		t.Error("late evening offers tomorrow as later today")
	}
	morning := time.Date(2026, 10, 23, 10, 0, 0, 0, zone)
	later, ok := laterToday(morning)
	if !ok || later.Day() != morning.Day() || later.Hour() != 13 {
		t.Errorf("later %v available %v", later, ok)
	}
}

func TestMailThreadLastDefault(t *testing.T) {
	shown := flags()
	tt := open(t, func() { MailThread(twoMessages(), shown) }, 500, 300)
	hides(t, tt, "First")
	shows(t, tt, "Last")
	uitest.Click(t, tt, "Ben")
	settles(tt)
	hides(t, tt, "Last")
	if v, set := shown.Peek()["m2"]; v || !set {
		t.Errorf("last did not collapse: %v", shown.Peek())
	}
}
