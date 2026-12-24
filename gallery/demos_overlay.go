package gallery

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var overlayEntries = []Entry{
	{611, "Modal", "overlay", "A dialog scaling in over a dim.", demoModal},
	{612, "ConfirmDialog", "overlay", "Title, text, Cancel and Confirm.", demoConfirmDialog},
	{613, "DangerDialog", "overlay", "A destructive confirm.", demoDangerDialog},
	{614, "PromptDialog", "overlay", "A dialog with one input.", demoPromptDialog},
	{615, "Drawer", "overlay", "A side panel sliding in.", demoDrawer},
	{616, "BottomSheet", "overlay", "A sheet dragged between heights.", demoBottomSheet},
	{617, "TopSheet", "overlay", "A panel dropping from the top.", demoTopSheet},
	{618, "PopoverCard", "overlay", "A card with an arrow.", demoPopoverCard},
	{619, "HoverCard", "overlay", "A card while hovering.", demoHoverCard},
	{620, "RichTooltip", "overlay", "A tooltip with a title.", demoRichTooltip},
	{621, "ContextMenu", "overlay", "A styled right-click menu.", demoContextMenu},
	{622, "Menu", "overlay", "A menu with icons and keys.", demoMenu},
	{623, "CommandPalette", "overlay", "Cmd+K commands.", demoCommandPalette},
	{624, "SpotlightSearch", "overlay", "Search with result groups.", demoSpotlightSearch},
	{625, "Lightbox", "overlay", "Images over a dark backdrop.", demoLightbox},
	{626, "FullscreenModal", "overlay", "A modal filling the window.", demoFullscreenModal},
	{627, "Inspector", "overlay", "A panel of properties.", demoInspector},
	{628, "Tour", "overlay", "Steps spotlighting anchors.", demoTour},
	{629, "Coachmark", "overlay", "One tip at an anchor.", demoCoachmark},
	{630, "WhatsNew", "overlay", "Pages of new features.", demoWhatsNew},
	{631, "NotificationPanel", "overlay", "A bell with grouped notices.", demoNotificationPanel},
	{632, "QuickView", "overlay", "A preview over a list item.", demoQuickView},
	{633, "PreviewPane", "overlay", "The selected item, cross-fading.", demoPreviewPane},
}

func init() { register(overlayEntries...) }

var overlayItems = []overlay.MenuItem{{ID: "rename", Label: "Rename", Icon: "pencil", Keys: "F2"}, {ID: "duplicate", Label: "Duplicate", Icon: "copy", Keys: "Ctrl D"},
	{ID: "share", Label: "Share", Icon: "share-2"}, {ID: "delete", Label: "Delete", Icon: "trash-2", Keys: "Del"}}

// overlayItem is the index of id, or -1.
func overlayItem(id string) int {
	return slices.IndexFunc(overlayItems, func(it overlay.MenuItem) bool { return it.ID == id })
}

// launch is a demo button that opens an overlay.
func launch(label string, open *ui.Signal[bool], log func(string)) ui.Element {
	return button.Outline(label, func() {
		open.Set(true)
		log("opened")
	})
}

// anchored is a demo button that toggles its overlay.
func anchored(label string, open *ui.Signal[bool], log func(string)) ui.Element {
	return button.Outline(label, func() {
		open.Set(!open.Peek())
		log(fmt.Sprint("open ", open.Peek()))
	})
}

// says returns a func that logs text.
func says(log func(string), text string) func() { return func() { log(text) } }

// told is says for a func that takes an ID.
func told(log func(string), text string) func(string) { return func(string) { log(text) } }

func demoModal(log func(string)) {
	open := ui.NewSignal(false)
	launch("Open settings", open, log)
	overlay.Modal("Settings", open, overlay.ModalOptions{OnClose: says(log, "closed")}, func() { kit.Muted("Notifications, theme and language.") })
}

func demoConfirmDialog(log func(string)) {
	open := ui.NewSignal(false)
	launch("Publish", open, log)
	overlay.ConfirmDialog("Publish post?", "Everyone will be able to read it.", open,
		overlay.ConfirmDialogOptions{OnAction: told(log, "confirmed"), OnClose: says(log, "canceled")})
}

func demoDangerDialog(log func(string)) {
	open := ui.NewSignal(false)
	launch("Delete project", open, log)
	overlay.DangerDialog("Delete project?", "Its files and history go for good.", open,
		overlay.DangerDialogOptions{OnAction: told(log, "deleted"), OnClose: says(log, "canceled")})
}

func demoPromptDialog(log func(string)) {
	open, name := ui.NewSignal(false), ui.NewSignal("Untitled")
	ui.Column().Style(s.Gap(8)).Children(func() {
		launch("Rename", open, log)
		kit.Muted(func() string { return "Name: " + name.Get() })
	})
	overlay.PromptDialog("Rename file", name, open, overlay.PromptDialogOptions{
		OnAction: func(string) { log(fmt.Sprintf("renamed, %d characters", len(name.Peek()))) }, OnClose: says(log, "closed")})
}

func demoDrawer(log func(string)) {
	open := ui.NewSignal(false)
	launch("Filters", open, log)
	overlay.Drawer("Filters", open, overlay.DrawerOptions{OnClose: says(log, "closed")}, func() { kit.Muted("Price, size and color.") })
}

func demoBottomSheet(log func(string)) {
	open, snap := ui.NewSignal(false), ui.NewSignal(0)
	launch("Details", open, log)
	changed := func() { log(fmt.Sprintf("open %v, height %d", open.Peek(), snap.Peek())) }
	overlay.BottomSheet("Details", open, snap, overlay.BottomSheetOptions{OnChange: changed, OnClose: changed}, func() { kit.Muted("Drag the sheet up or down.") })
}

func demoTopSheet(log func(string)) {
	open := ui.NewSignal(false)
	launch("Announcements", open, log)
	overlay.TopSheet("Announcements", open, overlay.TopSheetOptions{OnClose: says(log, "closed")}, func() { kit.Muted("Maintenance on Sunday at 02:00.") })
}

func demoPopoverCard(log func(string)) {
	open := ui.NewSignal(false)
	overlay.PopoverCard(anchored("About this plan", open, log), open, func() { kit.Muted("Five seats, 100 GB and priority support.") }).
		OnChange(says(log, "dismissed"))
}

func demoHoverCard(log func(string)) {
	a := ui.Text("@ada").Label("Ada").Style(s.TextColor(s.Palette.Accent))
	overlay.HoverCard("Ada Lovelace", a, func() {
		ui.Text("Ada Lovelace").Style(s.FontWeight(s.Bold))
		kit.Muted("Wrote the first program.")
	})
}

func demoRichTooltip(log func(string)) {
	overlay.RichTooltip(button.Outline("Share", says(log, "shared")), "Share", "Send a link to this page.")
}

func demoContextMenu(log func(string)) {
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	target := ui.ButtonBase().Label("report.pdf").Style(s.Padding(16), s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Children(func() { ui.Text("Right-click report.pdf") })
	overlay.ContextMenu("File actions", target, overlayItems, chosen, open).OnChange(func() {
		log(fmt.Sprintf("open %v, chose %d", open.Peek(), overlayItem(chosen.Peek())))
	})
}

func demoMenu(log func(string)) {
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	overlay.Menu("Actions", overlayItems, chosen, open).OnChange(func() {
		log(fmt.Sprintf("open %v, chose %d", open.Peek(), overlayItem(chosen.Peek())))
	})
}

func demoCommandPalette(log func(string)) {
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	ui.Column().Style(s.Gap(8)).Children(func() {
		launch("Commands", open, log)
		kit.Muted("Or press Ctrl+K.")
	})
	changed := func() { log(fmt.Sprintf("open %v, chose %d", open.Peek(), overlayItem(chosen.Peek()))) }
	overlay.CommandPalette("Commands", overlayItems, chosen, open,
		overlay.CommandPaletteOptions{OnAction: func(string) { changed() }, OnClose: changed})
}

func demoSpotlightSearch(log func(string)) {
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	groups := []overlay.ResultGroup{
		{Title: "Files", Results: []overlay.Result{{ID: "budget", Text: "budget.xlsx"}, {ID: "roadmap", Text: "roadmap.md"}, {ID: "logo", Text: "logo.svg"}}},
		{Title: "People", Results: []overlay.Result{{ID: "ada", Text: "Ada Lovelace"}, {ID: "alan", Text: "Alan Turing"}}},
		{Title: "Settings", Results: []overlay.Result{{ID: "appearance", Text: "Appearance"}, {ID: "accounts", Text: "Accounts"}}}}
	place := func() [2]int {
		for g, group := range groups {
			if i := slices.IndexFunc(group.Results, func(r overlay.Result) bool { return r.ID == chosen.Peek() }); i >= 0 {
				return [2]int{g, i}
			}
		}
		return [2]int{-1, -1}
	}
	launch("Search", open, log)
	changed := func() { log(fmt.Sprintf("open %v, chose %v", open.Peek(), place())) }
	overlay.SpotlightSearch("Search", groups, chosen, open,
		overlay.SpotlightSearchOptions{OnAction: func(string) { changed() }, OnClose: changed})
}

func demoLightbox(log func(string)) {
	names := []string{"Sunset", "Lake", "Meadow"}
	var shots []overlay.Photo
	for i, img := range photos() {
		shots = append(shots, overlay.Photo{ID: names[i], Image: img, Caption: names[i]})
	}
	at, open := ui.NewSignal(names[0]), ui.NewSignal(false)
	launch("View photos", open, log)
	changed := func() { log(fmt.Sprintf("open %v, photo %d", open.Peek(), slices.Index(names, at.Peek())+1)) }
	overlay.Lightbox("Photos", shots, at, open, overlay.LightboxOptions{OnChange: changed, OnClose: changed})
}

func demoFullscreenModal(log func(string)) {
	open := ui.NewSignal(false)
	launch("Open editor", open, log)
	overlay.FullscreenModal("Editor", open, overlay.FullscreenModalOptions{OnClose: says(log, "closed")}, func() { kit.Muted("A full-window canvas.") })
}

func demoInspector(log func(string)) {
	open := ui.NewSignal(false)
	props := []overlay.Prop{{ID: "width", Name: "Width", Value: "320"}, {ID: "height", Name: "Height", Value: "240"},
		{ID: "fill", Name: "Fill", Value: "Accent"}, {ID: "radius", Name: "Radius", Value: "8"}}
	launch("Inspect layer", open, log)
	overlay.Inspector("Layer", props, open, overlay.InspectorOptions{}).OnChange(says(log, "closed"))
}

func demoTour(log func(string)) {
	open, step := ui.NewSignal(false), ui.NewSignal("search")
	steps := []overlay.TourStep{{ID: "search", Title: "Search", Text: "Find anything here."}, {ID: "create", Title: "Create", Text: "Start a new document."}}
	ui.Column().Style(s.Gap(16)).Children(func() {
		button.Outline("Start tour", func() {
			step.Set("search")
			open.Set(true)
			log("opened")
		})
		ui.Row().Style(s.Gap(24)).Children(func() {
			anchors := []ui.Element{button.IconButton("Search", "search", func() {}), button.Solid("New document", func() {})}
			changed := func() {
				i := slices.IndexFunc(steps, func(p overlay.TourStep) bool { return p.ID == step.Peek() })
				log(fmt.Sprintf("open %v, step %d", open.Peek(), i+1))
			}
			overlay.Tour("Welcome tour", anchors, steps, step, open, overlay.TourOptions{OnChange: changed, OnClose: changed})
		})
	})
}

func demoCoachmark(log func(string)) {
	open := ui.NewSignal(false)
	ui.Column().Style(s.Gap(16)).Children(func() {
		launch("Show tip", open, log)
		overlay.Coachmark(button.Outline("Export", func() {}), "New: export", "Save any page as a PDF.", open, overlay.CoachmarkOptions{}).
			OnChange(says(log, "dismissed"))
	})
}

func demoWhatsNew(log func(string)) {
	open, page := ui.NewSignal(false), ui.NewSignal("themes")
	features := []overlay.Feature{{ID: "themes", Icon: "palette", Title: "Themes", Text: "Pick light, dark or your own colors."},
		{ID: "faster", Icon: "zap", Title: "Faster", Text: "Pages open twice as fast."}, {ID: "alerts", Icon: "bell", Title: "Alerts", Text: "Hear about what matters."}}
	button.Outline("What's new", func() {
		page.Set("themes")
		open.Set(true)
		log("opened")
	})
	changed := func() {
		i := slices.IndexFunc(features, func(f overlay.Feature) bool { return f.ID == page.Peek() })
		log(fmt.Sprintf("open %v, page %d", open.Peek(), i+1))
	}
	overlay.WhatsNew("What's new", features, page, open, overlay.WhatsNewOptions{OnChange: changed, OnClose: changed})
}

func demoNotificationPanel(log func(string)) {
	open := ui.NewSignal(false)
	groups := []overlay.NoticeGroup{{ID: "today", Title: "Today", Notices: []overlay.Notice{
		{ID: "build", Title: "Build passed", Text: "main is green", Unread: true},
		{ID: "comment", Title: "New comment", Text: "Ada replied to your post", Unread: true}}},
		{ID: "earlier", Title: "Earlier", Notices: []overlay.Notice{{ID: "deploy", Title: "Deployed", Text: "Version 1.2 is live"}}}}
	overlay.NotificationPanel("Notifications", groups, open, overlay.NotificationPanelOptions{}).
		OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
}

func demoQuickView(log func(string)) {
	ui.Column().Style(s.Width(320), s.Gap(4)).Children(func() {
		for _, name := range []string{"Invoice 1042", "Invoice 1043"} {
			open := ui.NewSignal(false)
			row := ui.ButtonBase().Label(name).Style(s.Width(s.Fill), s.Padding(10), s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
				OnClick(func() {
					open.Set(true)
					log("previewed " + name)
				}).Children(func() { ui.Text(name) })
			overlay.QuickView(row, name, open, overlay.QuickViewOptions{}, func() { kit.Muted("Total 1,240.00, due in 14 days") }).
				OnChange(says(log, "closed"))
		}
	})
}

func demoPreviewPane(log func(string)) {
	selected := ui.NewSignal(-1)
	names := []string{"Design brief", "Budget", "Timeline"}
	ui.Row().Style(s.Width(460), s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Width(140), s.Gap(4)).Children(func() {
			for i, name := range names {
				button.Ghost(name, func() {
					selected.Set(i)
					log("selected " + name)
				})
			}
		})
		overlay.PreviewPane("Preview", selected.Get, overlay.PreviewPaneOptions{}, func() {
			ui.Text(names[selected.Peek()]).Style(s.FontWeight(s.Bold))
			kit.Muted("Last edited today.")
		}).Style(s.Grow(1))
	})
}
