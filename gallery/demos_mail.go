package gallery

import (
	"fmt"
	"maps"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/mail"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mailEntries = []Entry{
	{ID: 1161, Name: "Inbox", Category: "mail", Summary: "Mail rows with unread bold; cue Select.", Demo: demoInbox},
	{ID: 1162, Name: "MailRow", Category: "mail", Summary: "Sender, subject, preview, time; swipe archives; cue Swipe.", Demo: demoMailRow},
	{ID: 1163, Name: "ComposeWindow", Category: "mail", Summary: "To, subject, body, send; cue Send.", Demo: demoComposeWindow},
	{ID: 1164, Name: "Recipients", Category: "mail", Summary: "To, Cc, Bcc chips; cue Pop.", Demo: demoRecipients},
	{ID: 1165, Name: "Folders", Category: "mail", Summary: "Inbox, sent, drafts with counts; cue Select.", Demo: demoFolders},
	{ID: 1166, Name: "MailLabels", Category: "mail", Summary: "Colored labels; cue Toggle.", Demo: demoMailLabels},
	{ID: 1167, Name: "MailThread", Category: "mail", Summary: "Messages collapsed but the last; cue Toggle.", Demo: demoMailThread},
	{ID: 1168, Name: "MailAttachments", Category: "mail", Summary: "Attachment cards with size.", Demo: demoMailAttachments},
	{ID: 1169, Name: "Snooze", Category: "mail", Summary: "Later today, tomorrow, pick; cue Select.", Demo: demoSnooze},
	{ID: 1170, Name: "SendLater", Category: "mail", Summary: "Scheduled send choices; cue Select.", Demo: demoSendLater},
	{ID: 1171, Name: "Notification", Category: "mail", Summary: "Notification row with icon and time; cue Tap.", Demo: demoNotification},
	{ID: 1172, Name: "NotificationSettings", Category: "mail", Summary: "Channels by event with toggles; cue Toggle.", Demo: demoNotificationSettings},
	{ID: 1173, Name: "Signature", Category: "mail", Summary: "Signature editor with preview.", Demo: demoSignature},
	{ID: 1174, Name: "OutOfOffice", Category: "mail", Summary: "Toggle, dates and message; cue Toggle.", Demo: demoOutOfOffice},
	{ID: 1175, Name: "Contacts", Category: "mail", Summary: "Contacts list with letters; cue Select.", Demo: demoContacts},
	{ID: 1176, Name: "ContactCard", Category: "mail", Summary: "Avatar, name, fields, actions.", Demo: demoContactCard},
	{ID: 1177, Name: "CallScreen", Category: "mail", Summary: "Caller, timer, end; cue Close.", Demo: demoCallScreen},
	{ID: 1178, Name: "IncomingCall", Category: "mail", Summary: "Accept and decline; rings pulse; cue Notify.", Demo: demoIncomingCall},
	{ID: 1179, Name: "CallControls", Category: "mail", Summary: "Mute, video, share, end; cue Toggle.", Demo: demoCallControls},
	{ID: 1180, Name: "VideoGrid", Category: "mail", Summary: "Participant tiles; speaker ring.", Demo: demoVideoGrid},
	{ID: 1181, Name: "Participants", Category: "mail", Summary: "List with mute marks.", Demo: demoParticipants},
	{ID: 1182, Name: "ScreenShare", Category: "mail", Summary: "\"You are sharing\" bar with stop; cue Close.", Demo: demoScreenShare},
	{ID: 1183, Name: "Voicemail", Category: "mail", Summary: "Messages with play and transcript; cue Toggle.", Demo: demoVoicemail},
	{ID: 1184, Name: "MessageTemplates", Category: "mail", Summary: "Saved replies; cue Select.", Demo: demoMessageTemplates},
	{ID: 1185, Name: "Unsubscribe", Category: "mail", Summary: "Reason and confirm; cue Success.", Demo: demoUnsubscribe},
	{ID: 1186, Name: "Spam", Category: "mail", Summary: "Spam banner with not spam; cue Tap.", Demo: demoSpam},
	{ID: 1187, Name: "PriorityInbox", Category: "mail", Summary: "Important and other sections.", Demo: demoPriorityInbox},
	{ID: 1188, Name: "MailSearch", Category: "mail", Summary: "Search with from and has chips.", Demo: demoMailSearch},
	{ID: 1189, Name: "UndoSend", Category: "mail", Summary: "Sent toast with undo; cue Close.", Demo: demoUndoSend},
	{ID: 1190, Name: "ReadingPane", Category: "mail", Summary: "Selected mail beside the list.", Demo: demoReadingPane},
}

func init() { register(mailEntries...) }

// demoMails is one product team's inbox during a launch week.
func demoMails() []mail.Mail {
	return []mail.Mail{
		{ID: "m1", Sender: "Maya Chen", Subject: "Atlas 2.0 launch checklist", Time: "9:42", Unread: true, Attached: true,
			Preview: "Three items left before Thursday: screenshots, notes, support brief.",
			Body:    "Three items left before Thursday: App Store screenshots, release notes and the support brief. I attached the checklist; tick yours off when done."},
		{ID: "m2", Sender: "Daniel Okafor", Subject: "Crash fix is in review", Time: "9:10", Unread: true,
			Preview: "The deep link guard is ready. Can you look before lunch?",
			Body:    "The deep link guard is ready, with a test for cold starts. Can you look before lunch? It blocks the beta build."},
		{ID: "m3", Sender: "Priya Nair", Subject: "Onboarding copy, final pass", Time: "Yesterday", Attached: true,
			Preview: "I tightened the second screen and cut the jargon.",
			Body:    "I tightened the second screen and cut the jargon. The new copy fits on small phones without wrapping."},
		{ID: "m4", Sender: "Lucas Martin", Subject: "Android widget mockups", Time: "Yesterday",
			Preview: "Two options attached. I lean toward the compact one.",
			Body:    "Two options attached. I lean toward the compact one: it shows the next trip and its weather in one line."},
		{ID: "m5", Sender: "Sofia Rossi", Subject: "Regression run: 214 passed", Time: "Mon",
			Preview: "All green on iOS 18 and Android 15.",
			Body:    "All green on iOS 18 and Android 15. Two flaky tests are quarantined until Friday."},
	}
}

func demoInbox(log func(string)) {
	selected := ui.NewSignal("")
	ui.Column().Style(s.Width(440)).Children(func() {
		mail.Inbox(demoMails(), selected, mail.InboxOptions{}).OnChange(func() { log("selected " + selected.Peek()) })
	})
}

func demoMailRow(log func(string)) {
	archived := ui.NewSignal(false)
	ui.Column().Style(s.Width(440)).Children(func() {
		ui.Show(archived, func() {
			button.Outline("Undo archive", func() {
				archived.Set(false)
				log("restored")
			})
		}, func() {
			message := func() mail.Mail { return demoMails()[1] }
			mail.MailRow(message, archived).OnChange(func() { log("archived " + fmt.Sprint(archived.Peek())) })
		})
	})
}

func demoComposeWindow(log func(string)) {
	value := ui.NewSignal(mail.Compose{To: "daniel.okafor@atlas.app", Subject: "Re: Crash fix is in review",
		Body: "Looks good to me. Ship it after the regression run, then tag the beta build."})
	ui.Column().Style(s.Width(440)).Children(func() {
		mail.ComposeWindow(value, func() { log("sent") }, mail.ComposeWindowOptions{}).
			OnChange(func() { log("edited " + fmt.Sprint(utf8.RuneCountInString(value.Peek().Body))) })
	})
}

func demoRecipients(log func(string)) {
	to := ui.NewSignalFunc([]string{"maya.chen@atlas.app", "daniel.okafor@atlas.app"}, nil)
	cc := ui.NewSignalFunc([]string{"priya.nair@atlas.app"}, nil)
	bcc := ui.NewSignalFunc([]string{}, nil)
	ui.Column().Style(s.Width(440)).Children(func() {
		mail.Recipients(to, cc, bcc, mail.RecipientsOptions{}).
			OnChange(func() { log("recipients " + fmt.Sprint(len(to.Peek())+len(cc.Peek())+len(bcc.Peek()))) })
	})
}

func demoFolders(log func(string)) {
	selected := ui.NewSignal("inbox")
	folders := []mail.Folder{
		{ID: "inbox", Name: "Inbox", Icon: "inbox", Count: 12},
		{ID: "starred", Name: "Starred", Icon: "star", Count: 3},
		{ID: "sent", Name: "Sent", Icon: "send"},
		{ID: "drafts", Name: "Drafts", Icon: "file-pen", Count: 2},
		{ID: "archive", Name: "Archive", Icon: "archive"},
		{ID: "trash", Name: "Trash", Icon: "trash-2"},
	}
	ui.Column().Style(s.Width(320)).Children(func() {
		mail.Folders(folders, selected).OnChange(func() { log("folder " + selected.Peek()) })
	})
}

// countOn is how many IDs are on.
func countOn(all map[string]bool) string {
	n := 0
	for _, on := range all {
		if on {
			n++
		}
	}
	return fmt.Sprint(n)
}

func demoMailLabels(log func(string)) {
	selected := ui.NewSignalFunc(map[string]bool{"launch": true}, maps.Equal)
	labels := []mail.MailLabel{
		{ID: "launch", Name: "Launch", Color: s.Palette.Accent}, {ID: "design", Name: "Design", Color: s.Palette.Success},
		{ID: "bugs", Name: "Bugs", Color: s.Palette.Danger}, {ID: "follow", Name: "Follow up", Color: s.Palette.Warning},
	}
	ui.Column().Style(s.Width(400)).Children(func() {
		mail.MailLabels(labels, selected).OnChange(func() { log("labels " + countOn(selected.Peek())) })
	})
}

func demoMailThread(log func(string)) {
	open := ui.NewSignalFunc(map[string]bool{}, maps.Equal)
	messages := []mail.ThreadMessage{
		{ID: "t1", Sender: "Daniel Okafor", Time: "09:02", Body: "Found the crash: the map router runs before the trip store loads on a cold start."},
		{ID: "t2", Sender: "Maya Chen", Time: "09:15", Body: "Nice catch. Can we guard it and add a cold-start test so it stays fixed?"},
		{ID: "t3", Sender: "Priya Nair", Time: "09:40", Body: "I checked the fix on my phone. Shared links open straight to the map now."},
	}
	ui.Column().Style(s.Width(440)).Children(func() {
		mail.MailThread(messages, open).OnChange(func() { log("open " + countOn(open.Peek())) })
	})
}

func demoMailAttachments(func(string)) {
	files := []mail.Attachment{
		{ID: "checklist", Name: "launch-checklist.pdf", Size: 248 << 10}, {ID: "screenshots", Name: "store-screenshots.zip", Size: 18<<20 + 400<<10},
		{ID: "mockup", Name: "widget-mockup.png", Size: 1200 << 10}, {ID: "budget", Name: "launch-budget.xlsx", Size: 42 << 10},
	}
	ui.Column().Style(s.Width(440)).Children(func() { mail.MailAttachments(files, mail.MailAttachmentsOptions{}) })
}

func demoSnooze(log func(string)) {
	at := ui.NewSignal(ui.Current().Now())
	ui.Column().Style(s.Width(380)).Children(func() {
		mail.Snooze(at, mail.SnoozeOptions{}).OnChange(func() { log("snoozed " + at.Peek().Format("2006-01-02")) })
	})
}

func demoSendLater(log func(string)) {
	at := ui.NewSignal(ui.Current().Now())
	ui.Column().Style(s.Width(380)).Children(func() {
		mail.SendLater(at, mail.SendLaterOptions{}).OnChange(func() { log("scheduled " + at.Peek().Format("2006-01-02")) })
	})
}

func demoNotification(log func(string)) {
	first, second := ui.NewSignal(false), ui.NewSignal(true)
	reply := mail.Notice{ID: "n1", Icon: "reply", Time: "2m ago", Text: "Daniel Okafor replied to Crash fix is in review",
		Detail: "The fix and its test are in review now."}
	shared := mail.Notice{ID: "n2", Icon: "file-text", Time: "1h ago", Text: "Sofia Rossi shared Regression run: 214 passed"}
	opened := func() { log("opened " + countOn(map[string]bool{reply.ID: first.Peek(), shared.ID: second.Peek()})) }
	ui.Column().Style(s.Width(420), s.Gap(8)).Children(func() {
		mail.Notification(reply, first).OnChange(opened)
		mail.Notification(shared, second).OnChange(opened)
	})
}

func demoNotificationSettings(log func(string)) {
	settings := ui.NewSignalFunc([]mail.NotificationSetting{
		{ID: "replies", Event: "Replies", Email: true, Push: true}, {ID: "mentions", Event: "Mentions", Push: true},
		{ID: "digest", Event: "Weekly digest", Email: true}, {ID: "security", Event: "Security alerts", Email: true, Push: true},
	}, nil)
	ui.Column().Style(s.Width(420)).Children(func() {
		mail.NotificationSettings(settings, mail.NotificationSettingsOptions{}).OnChange(func() {
			on := 0
			for _, v := range settings.Peek() {
				for _, set := range []bool{v.Email, v.Push} {
					if set {
						on++
					}
				}
			}
			log("channels " + fmt.Sprint(on))
		})
	})
}
