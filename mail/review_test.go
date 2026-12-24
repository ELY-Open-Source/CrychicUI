package mail

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
)

func TestContactCardLocalizedAction(t *testing.T) {
	action, person := "", Contact{ID: "ana", Name: "Ana", Email: "ana@example.com"}
	tt := open(t, func() { ContactCard(person, func(id string) { action = id }, ContactCardOptions{Call: "呼叫"}) }, 500, 250)
	uitest.Click(t, tt, "呼叫")
	if action != "call" {
		t.Errorf("action %q", action)
	}
}

func TestUnsubscribeRejectsUnknownReason(t *testing.T) {
	confirmed, reported := sig(false), false
	tt := open(t, func() {
		Unsubscribe([]string{"Too many"}, sig("stale"), confirmed, UnsubscribeOptions{}).OnChange(func() { reported = true })
	}, 500, 300)
	uitest.Click(t, tt, "Unsubscribe")
	if confirmed.Peek() || reported {
		t.Error("unknown reason confirmed")
	}
}

func TestEndedCallsStopUpdating(t *testing.T) {
	call := open(t, func() { CallScreen("Ana", now().Add(-time.Minute), sig(true), CallScreenOptions{}) }, 500, 250)
	still(t, call, "ended call")
	if n := call.Timers(); n != 0 {
		t.Errorf("ended call keeps %d timers", n)
	}
	still(t, open(t, func() { IncomingCall("Ana", sig(true), sig(false), IncomingCallOptions{}) }, 500, 300), "answered call")
}

func TestSendLaterNextMonday(t *testing.T) {
	at := sig(now())
	tt := open(t, func() { SendLater(at, SendLaterOptions{}) }, 500, 300)
	uitest.Click(t, tt, "Monday morning")
	if got := at.Peek(); got.Weekday() != time.Monday || !got.After(tt.Now()) || got.Hour() != 9 {
		t.Errorf("at %v", got)
	}
}

func TestAttachmentSizeBoundaries(t *testing.T) {
	cases := map[int64]string{0: "0 B", 1023: "1023 B", 1024: "1.0 KB", 1048576: "1.0 MB"}
	for size, want := range cases {
		if got := bytes(size); got != want {
			t.Errorf("bytes(%d) = %q, want %q", size, got, want)
		}
	}
}
