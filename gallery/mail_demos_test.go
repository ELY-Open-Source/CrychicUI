package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestMailDemosLog(t *testing.T) {
	press := func(name string) func(tt *ui.Tester) error {
		return func(tt *ui.Tester) error { return tt.Click(name) }
	}
	acts := map[string]struct {
		do   func(tt *ui.Tester) error
		want string
	}{
		"Inbox": {press("Atlas 2.0 launch checklist"), "selected m1"},
		"MailRow": {func(tt *ui.Tester) error {
			r, ok := tt.Find("Crash fix is in review")
			if !ok {
				return fmt.Errorf("subject not found: %q", tt.Texts())
			}
			tt.Drag(ui.Point{X: r.X + 5, Y: r.Y + 5}, ui.Point{X: r.X + 600, Y: r.Y + 5})
			tt.Advance(3 * time.Second)
			return nil
		}, "archived true"},
		"ComposeWindow":        {press("Send"), "sent"},
		"Recipients":           {press("maya.chen@atlas.app"), "recipients 2"},
		"Folders":              {press("Sent"), "folder sent"},
		"MailLabels":           {press("Design"), "labels 2"},
		"MailThread":           {press("Daniel Okafor"), "open 1"},
		"Snooze":               {press("Tomorrow"), "snoozed"},
		"SendLater":            {press("Tomorrow morning"), "scheduled"},
		"Notification":         {press("Daniel Okafor replied to Crash fix is in review"), "opened 2"},
		"NotificationSettings": {press("Mentions Email"), "channels 7"},
		"Signature": {func(tt *ui.Tester) error {
			if err := tt.Click("Signature"); err != nil {
				return err
			}
			tt.Type("!")
			return nil
		}, "runes 50"},
		"OutOfOffice":      {press("Out of office"), "away false"},
		"Contacts":         {press("Lucas Martin"), "contact lucas"},
		"ContactCard":      {press("Call"), "action call"},
		"CallScreen":       {press("End"), "ended true"},
		"IncomingCall":     {press("Accept"), "accepted true"},
		"CallControls":     {press("Mute"), "muted true"},
		"ScreenShare":      {press("Stop"), "sharing false"},
		"Voicemail":        {press("Play"), "playing v1"},
		"MessageTemplates": {press("Next week"), "reply later"},
		"Unsubscribe": {func(tt *ui.Tester) error {
			if err := tt.Click("I never signed up"); err != nil {
				return err
			}
			tt.Frame()
			return tt.Click("Unsubscribe")
		}, "confirmed"},
		"Spam":        {press("Not spam"), "spam false"},
		"MailSearch":  {press("Has attachment"), "attachments true"},
		"UndoSend":    {press("Undo"), "visible false"},
		"ReadingPane": {press("Crash fix is in review"), "reading m2"},
	}
	quiet := map[string]bool{"MailAttachments": true, "VideoGrid": true, "Participants": true, "PriorityInbox": true}
	seen := 0
	for _, e := range Entries() {
		if e.Category != "mail" {
			continue
		}
		seen++
		if quiet[e.Name] {
			continue
		}
		act, ok := acts[e.Name]
		if !ok {
			t.Errorf("%s has no logged action", e.Name)
			continue
		}
		var logs []string
		tt := uitest.Open(t, func() { e.Demo(func(s string) { logs = append(logs, s) }) }, 900, 700)
		tt.Advance(2 * time.Second)
		if err := act.do(tt); err != nil {
			t.Errorf("%s: %v", e.Name, err)
			continue
		}
		tt.Frame()
		if !strings.Contains(strings.Join(logs, "\n"), act.want) {
			t.Errorf("%s logs %q, want %q", e.Name, logs, act.want)
		}
	}
	if seen != 30 {
		t.Errorf("checked %d mail demos", seen)
	}
}
