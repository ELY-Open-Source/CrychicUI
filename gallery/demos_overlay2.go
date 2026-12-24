package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var overlayEntries2 = []Entry{
	{634, "EmojiPicker", "overlay", "Emoji by group, with search.", demoEmojiPicker},
	{635, "DropOverlay", "overlay", "A veil while files drag over.", demoDropOverlay},
	{636, "BusyVeil", "overlay", "Blocks content with a message.", demoBusyVeil},
	{637, "LockOverlay", "overlay", "A locked panel over blurred content.", demoLockOverlay},
	{638, "Paywall", "overlay", "An upgrade card over blurred content.", demoPaywall},
	{639, "ShareSheet", "overlay", "Share targets and a link to copy.", demoShareSheet},
	{640, "ActionSheet", "overlay", "Bottom actions with Cancel.", demoActionSheet},
	{641, "MiniPlayer", "overlay", "A floating player bar.", demoMiniPlayer},
	{642, "FloatingPanel", "overlay", "A panel dragged anywhere.", demoFloatingPanel},
	{643, "PiPBox", "overlay", "A box thrown to a corner.", demoPiPBox},
	{644, "CalloutPopover", "overlay", "A popover with a toned edge.", demoCalloutPopover},
	{645, "InfoPopover", "overlay", "An info button with text.", demoInfoPopover},
	{646, "ConfirmPopover", "overlay", "Are you sure? by its anchor.", demoConfirmPopover},
	{647, "SelectMenu", "overlay", "A searchable menu of choices.", demoSelectMenu},
	{648, "MentionMenu", "overlay", "People matching @ text.", demoMentionMenu},
	{649, "SlashMenu", "overlay", "Commands matching / text.", demoSlashMenu},
	{650, "ShortcutSheet", "overlay", "Shortcuts listed by group.", demoShortcutSheet},
	{651, "StepDialog", "overlay", "A dialog paging through steps.", demoStepDialog},
	{652, "RenameDialog", "overlay", "A name field, stem selected.", demoRenameDialog},
	{653, "SessionTimeout", "overlay", "A countdown with Stay.", demoSessionTimeout},
	{654, "FeedbackWidget", "overlay", "A corner button with a form.", demoFeedbackWidget},
	{655, "SheetStack", "overlay", "Sheets stacked, lower ones back.", demoSheetStack},
}

func init() { register(overlayEntries2...) }

var demoEmoji = []overlay.EmojiGroup{
	{Title: "Smileys", Emoji: []overlay.Emoji{{Char: "😀", Name: "grinning"}, {Char: "😂", Name: "joy"}, {Char: "😍", Name: "heart eyes"}, {Char: "🤔", Name: "thinking"}}},
	{Title: "Animals", Emoji: []overlay.Emoji{{Char: "🐶", Name: "dog"}, {Char: "🐱", Name: "cat"}, {Char: "🦊", Name: "fox"}, {Char: "🐼", Name: "panda"}}},
	{Title: "Food", Emoji: []overlay.Emoji{{Char: "🍎", Name: "apple"}, {Char: "🍕", Name: "pizza"}, {Char: "🍣", Name: "sushi"}, {Char: "☕", Name: "coffee"}}},
}

func demoEmojiPicker(log func(string)) {
	chosen := ui.NewSignal("")
	overlay.EmojiPicker("Emoji", demoEmoji, chosen, overlay.EmojiPickerOptions{}).OnChange(func() { log("chose " + chosen.Peek()) })
}

func demoDropOverlay(log func(string)) {
	files := ui.NewSignalFunc([]string(nil), nil)
	ui.Column().Style(s.Width(360)).Children(func() {
		overlay.DropOverlay(files, overlay.DropOverlayOptions{}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(140), s.Align(s.Center), s.Justify(s.Center), s.Radius(kit.Radius(1)),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() { kit.Muted("Drag files from your desktop here") })
		}).OnChange(func() { log(fmt.Sprint("dropped ", len(files.Peek()), " files")) })
	})
}

// veiled is sample content for the veils to cover.
func veiled(title string) {
	ui.Column().BaseStyle(s.Padding(16), s.Gap(8)).Style(s.Width(s.Fill), s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			kit.Muted("Quarterly revenue grew 12% on the year.")
			button.Outline("Open report", func() {})
		})
}

func demoBusyVeil(log func(string)) {
	busy := ui.NewSignal(false)
	ui.Column().Style(s.Width(360), s.Gap(12)).Children(func() {
		button.Outline(func() string {
			if busy.Get() {
				return "Finish"
			}
			return "Start saving"
		}, func() {
			busy.Set(!busy.Peek())
			log(fmt.Sprint("busy ", busy.Peek()))
		})
		overlay.BusyVeil(busy, "Saving…", func() { veiled("Report") })
	})
}

func demoLockOverlay(log func(string)) {
	locked := ui.NewSignal(true)
	ui.Column().Style(s.Width(360), s.Gap(12)).Children(func() {
		ui.Show(func() bool { return !locked.Get() }, func() {
			button.Outline("Lock", func() {
				locked.Set(true)
				log("locked")
			})
		})
		overlay.LockOverlay("Vault is locked", locked, overlay.LockOverlayOptions{Text: "Unlock to read your notes."}, func() { veiled("Notes") }).
			OnChange(says(log, "unlocked"))
	})
}

func demoPaywall(log func(string)) {
	ui.Column().Style(s.Width(360)).Children(func() {
		overlay.Paywall("Pro charts", "Upgrade to see every quarter.", says(log, "upgrade"), overlay.PaywallOptions{}, func() { veiled("Charts") })
	})
}

func demoShareSheet(log func(string)) {
	open, chosen := ui.NewSignal(false), ui.NewSignal("")
	targets := []overlay.ShareTarget{{ID: "mail", Label: "Mail", Icon: "mail"}, {ID: "messages", Label: "Messages", Icon: "message-circle"},
		{ID: "notes", Label: "Notes", Icon: "notebook-pen"}, {ID: "drive", Label: "Drive", Icon: "hard-drive"}}
	launch("Share", open, log)
	changed := func() {
		i := slices.IndexFunc(targets, func(t overlay.ShareTarget) bool { return t.ID == chosen.Peek() })
		log(fmt.Sprintf("target %d, open %v", i, open.Peek()))
	}
	overlay.ShareSheet("Share report", "https://crychic.dev/r/42", targets, chosen, open,
		overlay.ShareSheetOptions{OnCopy: changed, OnAction: func(string) { changed() }, OnClose: changed})
}

func demoActionSheet(log func(string)) {
	open, chosen := ui.NewSignal(false), ui.NewSignal("")
	launch("Message actions", open, log)
	changed := func() { log(fmt.Sprintf("chose %d, open %v", overlayItem(chosen.Peek()), open.Peek())) }
	overlay.ActionSheet("Message", overlayItems, chosen, open, overlay.ActionSheetOptions{OnAction: func(string) { changed() }, OnClose: changed})
}

func demoMiniPlayer(log func(string)) {
	playing := ui.NewSignal(false)
	ui.Column().Style(s.Width(380)).Children(func() {
		overlay.MiniPlayer("Haruhikage", "CRYCHIC", playing, 0.4, overlay.MiniPlayerOptions{}).
			OnChange(func() { log(fmt.Sprint("playing ", playing.Peek())) })
	})
}

func demoFloatingPanel(log func(string)) {
	at := ui.NewSignal(ui.Point{X: 16, Y: 16})
	ui.Column().Style(s.Width(420)).Children(func() {
		overlay.FloatingPanel("Layers", at, overlay.FloatingPanelOptions{Height: 260}, func() { kit.Muted("Drag me anywhere.") }).
			OnChange(func() { log(fmt.Sprintf("moved to %.0f, %.0f", at.Peek().X, at.Peek().Y)) })
	})
}

func demoPiPBox(log func(string)) {
	corner := ui.NewSignal(3)
	ui.Column().Style(s.Width(420)).Children(func() {
		overlay.PiPBox("Call", corner, overlay.PiPBoxOptions{Height: 260}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent.Alpha(0.12))).
				Children(func() { ui.Text("Ada").Style(s.FontWeight(s.Bold)) })
		}).OnChange(func() { log(fmt.Sprint("corner ", corner.Peek())) })
	})
}

func demoCalloutPopover(log func(string)) {
	open := ui.NewSignal(false)
	overlay.CalloutPopover(anchored("Before you publish", open, log), open, feedback.ToneWarning, "Check the links", "Two links point to drafts.").
		OnChange(says(log, "dismissed"))
}

func demoInfoPopover(log func(string)) {
	open := ui.NewSignal(false)
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text("Price per seat")
		overlay.InfoPopover("About pricing", "Billed monthly; taxes added at checkout.", open).
			OnChange(func() { log(fmt.Sprint("open ", open.Peek())) })
	})
}

func demoConfirmPopover(log func(string)) {
	open, deleted := ui.NewSignal(false), false
	yes := func() {
		deleted = true
		log("deleted")
	}
	overlay.ConfirmPopover(anchored("Delete draft", open, log), open, yes, overlay.ConfirmPopoverOptions{Question: "Delete this draft?"}).
		OnChange(func() {
			if !deleted {
				log("kept")
			}
			deleted = false
		})
}

func demoSelectMenu(log func(string)) {
	open, chosen := ui.NewSignal(false), ui.NewSignal("")
	fruits := []string{"Apple", "Banana", "Cherry", "Grape", "Lemon", "Mango", "Peach", "Pear"}
	overlay.SelectMenu("Fruit", fruits, chosen, open, overlay.SelectMenuOptions{}).OnChange(func() {
		log(fmt.Sprintf("chose %d, open %v", slices.Index(fruits, chosen.Peek()), open.Peek()))
	})
}

// typedMenu opens a menu when its field gains mark.
func typedMenu(label, mark string, menu func(field ui.Element, text *ui.Signal[string], open *ui.Signal[bool], write func(string))) {
	c, text, open := ui.Current(), ui.NewSignal(""), ui.NewSignal(false)
	ui.Column().Style(s.Width(320)).Children(func() {
		field := ui.TextInput(text).Placeholder("Type " + mark)
		el := field.Label(label).Style(s.Width(s.Fill)).OnChange(func() {
			word := text.Peek()[strings.LastIndex(text.Peek(), " ")+1:]
			if strings.HasPrefix(word, mark) {
				open.Set(true)
			}
		})
		menu(el, text, open, func(now string) {
			text.Set(now)
			end := utf8.RuneCountInString(now)
			// The field holds the new text only after this event.
			c.Post(func() { field.SetTextSelection(end, end) })
		})
	})
}

func demoMentionMenu(log func(string)) {
	people := []string{"Ada Lovelace", "Alan Turing", "Grace Hopper", "Linus Torvalds"}
	typedMenu("Message", "@", func(field ui.Element, text *ui.Signal[string], open *ui.Signal[bool], write func(string)) {
		chosen := ui.NewSignal("")
		query := func() string { return text.Get()[strings.LastIndex(text.Get(), "@")+1:] }
		overlay.MentionMenu("People", field, query, people, chosen, open, overlay.MentionMenuOptions{}).OnChange(func() {
			at, name := strings.LastIndex(text.Peek(), "@"), chosen.Peek()
			if open.Peek() || name == "" || at < 0 {
				log(fmt.Sprint("open ", open.Peek()))
				return
			}
			write(text.Peek()[:at] + "@" + name + " ")
			chosen.Set("")
			log("mentioned")
		})
	})
}

func demoSlashMenu(log func(string)) {
	blocks := []overlay.MenuItem{{ID: "Heading", Label: "Heading", Icon: "heading"}, {ID: "List", Label: "List", Icon: "list"},
		{ID: "Image", Label: "Image", Icon: "image"}, {ID: "Table", Label: "Table", Icon: "table"}, {ID: "Quote", Label: "Quote", Icon: "quote"}}
	typedMenu("Note", "/", func(field ui.Element, text *ui.Signal[string], open *ui.Signal[bool], write func(string)) {
		chosen := ui.NewSignal("")
		query := func() string { return text.Get()[strings.LastIndex(text.Get(), "/")+1:] }
		overlay.SlashMenu("Blocks", field, query, blocks, chosen, open, overlay.SlashMenuOptions{}).OnChange(func() {
			at, block := strings.LastIndex(text.Peek(), "/"), chosen.Peek()
			if open.Peek() || block == "" || at < 0 {
				log(fmt.Sprint("open ", open.Peek()))
				return
			}
			write(text.Peek()[:at])
			chosen.Set("")
			log("inserted " + block)
		})
	})
}

func demoShortcutSheet(log func(string)) {
	open := ui.NewSignal(false)
	groups := []overlay.ShortcutGroup{
		{Title: "General", Shortcuts: []overlay.Shortcut{{Label: "Command palette", Keys: []string{"Ctrl", "K"}}, {Label: "Settings", Keys: []string{"Ctrl", ","}}}},
		{Title: "Editing", Shortcuts: []overlay.Shortcut{{Label: "Undo", Keys: []string{"Ctrl", "Z"}}, {Label: "Redo", Keys: []string{"Ctrl", "Shift", "Z"}}}},
		{Title: "View", Shortcuts: []overlay.Shortcut{{Label: "Zoom in", Keys: []string{"Ctrl", "+"}}, {Label: "Zoom out", Keys: []string{"Ctrl", "-"}}}},
	}
	launch("Keyboard shortcuts", open, log)
	overlay.ShortcutSheet("Keyboard shortcuts", groups, open, overlay.ShortcutSheetOptions{OnClose: says(log, "closed")})
}

func demoStepDialog(log func(string)) {
	open, step := ui.NewSignal(false), ui.NewSignal("Account")
	names := []string{"Account", "Plan", "Payment"}
	var steps []overlay.DialogStep
	for _, name := range names {
		steps = append(steps, overlay.DialogStep{ID: name, Name: name})
	}
	button.Outline("Start setup", func() {
		step.Set("Account")
		open.Set(true)
		log("opened")
	})
	changed := func() { log(fmt.Sprintf("step %d, open %v", slices.Index(names, step.Peek()), open.Peek())) }
	overlay.StepDialog("Set up workspace", steps, step, open, func(id string) {
		kit.Muted(fmt.Sprintf("Fill in the %s details.", strings.ToLower(id)))
	}, overlay.StepDialogOptions{OnChange: changed, OnAction: func(string) { changed() }, OnClose: changed})
}

func demoRenameDialog(log func(string)) {
	open, name := ui.NewSignal(false), ui.NewSignal("report.pdf")
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text(name)
		launch("Rename", open, log)
	})
	overlay.RenameDialog("Rename file", name, open, overlay.RenameDialogOptions{
		OnAction: func(string) { log(fmt.Sprint("renamed, ", len(name.Peek()), " characters")) }, OnClose: says(log, "closed")})
}

func demoSessionTimeout(log func(string)) {
	c, open := ui.Current(), ui.NewSignal(false)
	deadline := ui.NewSignal(c.Now().Add(10 * time.Second))
	button.Outline("Simulate idle", func() {
		deadline.Set(c.Now().Add(10 * time.Second))
		open.Set(true)
		log("opened")
	})
	said := map[string]string{"stay": "stayed", "leave": "signed out", "expire": "open false"}
	overlay.SessionTimeout(deadline.Get, open, overlay.SessionTimeoutOptions{
		OnAction: func(id string) { log(said[id]) }, OnClose: says(log, "open false")})
}

func demoFeedbackWidget(log func(string)) {
	open, text, sent := ui.NewSignal(false), ui.NewSignal(""), false
	ui.Column().Style(s.Width(420), s.Height(300), s.Justify(s.End)).Children(func() {
		overlay.FeedbackWidget(text, open, func() {
			log(fmt.Sprint("sent ", len(text.Peek()), " characters"))
			text.Set("")
			sent = true
		}, overlay.FeedbackWidgetOptions{}).OnChange(func() {
			if !sent {
				log(fmt.Sprint("open ", open.Peek(), ", ", len(text.Peek()), " characters"))
			}
			sent = false
		})
	})
}

func demoSheetStack(log func(string)) {
	depth := ui.NewSignal(0)
	names := []string{"Settings", "Account", "Password"}
	var sheets []overlay.Sheet
	for _, name := range names {
		sheets = append(sheets, overlay.Sheet{ID: name, Title: name})
	}
	dive := func(to int) func() {
		return func() {
			depth.Set(to)
			log(fmt.Sprint("depth ", to))
		}
	}
	button.Outline("Open settings", dive(1))
	overlay.SheetStack(sheets, depth, func(id string) {
		kit.Muted(id + " options go here.")
		if i := slices.Index(names, id); i+1 < len(names) {
			button.Solid("Open "+names[i+1], dive(i+2))
		}
	}, overlay.SheetStackOptions{OnClose: func() { log(fmt.Sprint("depth ", depth.Peek())) }})
}
