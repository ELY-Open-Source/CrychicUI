package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/egoist/mygo/ui"
)

var buttonEntries = []Entry{
	{91, "Solid", "button", "Accent button with animated hover and press.", demoSolid},
	{92, "Soft", "button", "Accent-tinted button with animated hover and press.", demoSoft},
	{93, "Outline", "button", "Bordered button with animated border color.", demoOutline},
	{94, "Ghost", "button", "Transparent button gaining a hover surface.", demoGhost},
	{95, "Destructive", "button", "Danger button with a delete cue.", demoDestructive},
	{96, "IconButton", "button", "Square icon button with an accessible label.", demoIconButton},
	{97, "IconLabel", "button", "Icon and text with a nudging icon.", demoIconLabel},
	{98, "Pill", "button", "Fully rounded solid button.", demoPill},
	{99, "Fab", "button", "Floating round action bouncing in.", demoFab},
	{100, "SpeedDial", "button", "Fab fanning actions out with a stagger.", demoSpeedDial},
	{101, "SplitButton", "button", "Main action beside a chevron menu.", demoSplitButton},
	{102, "ButtonGroup", "button", "Joined buttons with a tinted selection.", demoButtonGroup},
	{103, "ToggleButton", "button", "Pressed state with an animated tint.", demoToggleButton},
	{104, "LoadingButton", "button", "Spinner and disabled state while busy.", demoLoadingButton},
	{105, "ConfirmButton", "button", "Two-step confirmation with a timeout.", demoConfirmButton},
	{106, "HoldButton", "button", "Hold fill completing an action.", demoHoldButton},
	{107, "CopyButton", "button", "Clipboard action with a temporary check.", demoCopyButton},
	{108, "ShareButton", "button", "Menu of share targets.", demoShareButton},
	{109, "LikeButton", "button", "Heart filling and bursting as the count rolls.", demoLikeButton},
	{110, "StarButton", "button", "Star filling with a spin.", demoStarButton},
	{111, "FollowButton", "button", "Follow and Following with a width transition.", demoFollowButton},
	{112, "CounterButton", "button", "Label with a rolling count badge.", demoCounterButton},
	{113, "UndoButton", "button", "Countdown ring with an undo action.", demoUndoButton},
}

func init() { register(buttonEntries...) }

func demoSolid(log func(string)) {
	button.Solid("Continue", func() { log("continue") })
}

func demoSoft(log func(string)) {
	button.Soft("Continue", func() { log("continue") })
}

func demoOutline(log func(string)) {
	button.Outline("Continue", func() { log("continue") })
}

func demoGhost(log func(string)) {
	button.Ghost("Continue", func() { log("continue") })
}

func demoDestructive(log func(string)) {
	button.Destructive("Delete", func() { log("delete") })
}

func demoIconButton(log func(string)) {
	button.IconButton("Edit", "pencil", func() { log("edit") })
}

func demoIconLabel(log func(string)) {
	button.IconLabel("Edit", "pencil", func() { log("edit") })
}

func demoPill(log func(string)) {
	button.Pill("Continue", func() { log("continue") })
}

func demoFab(log func(string)) {
	button.Fab("Add", "plus", func() { log("add") })
}

func demoSpeedDial(log func(string)) {
	open, selected := ui.NewSignal(false), ui.NewSignal("")
	actions := []button.SpeedDialAction{{ID: "edit", Label: "Edit", Icon: "pencil"}, {ID: "share", Label: "Share", Icon: "share-2"}}
	button.SpeedDial(open, actions, selected, button.SpeedDialOptions{}).OnChange(func() {
		i := slices.IndexFunc(actions, func(a button.SpeedDialAction) bool { return a.ID == selected.Peek() })
		log(fmt.Sprintf("open: %v, selected: %d", open.Peek(), i))
	})
}

func demoSplitButton(log func(string)) {
	selected := ui.NewSignal("")
	targets := []button.Item{{ID: "draft", Label: "Draft"}, {ID: "schedule", Label: "Schedule"}}
	button.SplitButton("Publish", targets, selected, func() { log("publish") }).OnChange(func() {
		i := slices.IndexFunc(targets, func(it button.Item) bool { return it.ID == selected.Peek() })
		log(fmt.Sprintf("selected: %d", i))
	})
}

func demoButtonGroup(log func(string)) {
	selected := ui.NewSignal("day")
	items := []button.Item{{ID: "day", Label: "Day"}, {ID: "week", Label: "Week"}, {ID: "month", Label: "Month"}}
	button.ButtonGroup(items, selected).OnChange(func() {
		i := slices.IndexFunc(items, func(it button.Item) bool { return it.ID == selected.Peek() })
		log("selected: " + items[i].Label)
	})
}

func demoToggleButton(log func(string)) {
	on := ui.NewSignal(false)
	button.ToggleButton("Bold", on).OnChange(func() { log(fmt.Sprintf("on: %v", on.Peek())) })
}

func demoLoadingButton(log func(string)) {
	c, busy, stop := ui.Current(), ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	button.LoadingButton("Save", busy, func() {
		busy.Set(true)
		log("saving")
		stop = c.After(2*time.Second, func() {
			busy.Set(false)
			log("ready")
		})
	})
}

func demoConfirmButton(log func(string)) {
	button.ConfirmButton("Delete", func() { log("confirmed") }, button.ConfirmButtonOptions{})
}

func demoHoldButton(log func(string)) {
	button.HoldButton("Hold to confirm", func() { log("completed") }, button.HoldButtonOptions{})
}

func demoCopyButton(log func(string)) {
	button.CopyButton("Copy", "CrychicUI", button.CopyButtonOptions{OnCopy: func() { log("copied") }})
}

func demoShareButton(log func(string)) {
	selected := ui.NewSignal("")
	targets := []button.Item{{ID: "email", Label: "Email"}, {ID: "link", Label: "Copy link"}}
	button.ShareButton("Share", targets, selected).OnChange(func() {
		i := slices.IndexFunc(targets, func(it button.Item) bool { return it.ID == selected.Peek() })
		log("selected: " + targets[i].Label)
	})
}

func demoLikeButton(log func(string)) {
	liked, likes := ui.NewSignal(false), ui.NewSignal(4)
	button.LikeButton(liked, likes, button.LikeButtonOptions{}).OnChange(func() {
		log(fmt.Sprintf("likes: %d", likes.Peek()))
	})
}

func demoStarButton(log func(string)) {
	on := ui.NewSignal(false)
	button.StarButton(on, button.StarButtonOptions{}).OnChange(func() { log(fmt.Sprintf("on: %v", on.Peek())) })
}

func demoFollowButton(log func(string)) {
	following := ui.NewSignal(false)
	button.FollowButton(following, button.FollowButtonOptions{}).OnChange(func() {
		log(fmt.Sprintf("following: %v", following.Peek()))
	})
}

func demoCounterButton(log func(string)) {
	n := ui.NewSignal(2)
	button.CounterButton("Notifications", n).OnChange(func() { log(fmt.Sprintf("count: %d", n.Peek())) })
}

func demoUndoButton(log func(string)) {
	button.UndoButton("Undo", func() { log("undo") }, button.UndoButtonOptions{OnCommit: func() { log("commit") }})
}
