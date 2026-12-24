package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/egoist/mygo/ui"
)

var buttonEntries2 = []Entry{
	{114, "DownloadButton", "button", "Progress fill and done check.", demoDownloadButton},
	{115, "UploadButton", "button", "Dropped path, progress fill and done check.", demoUploadButton},
	{116, "SubmitButton", "button", "Idle, loading, success and error states.", demoSubmitButton},
	{117, "RippleButton", "button", "Ripple growing from the press point.", demoRippleButton},
	{118, "MagneticButton", "button", "Button leaning toward the pointer.", demoMagneticButton},
	{119, "ShimmerButton", "button", "Sheen sweeping across in a loop.", demoShimmerButton},
	{120, "PulseButton", "button", "Pulsing ring until clicked.", demoPulseButton},
	{121, "ArrowButton", "button", "Arrow sliding right on hover.", demoArrowButton},
	{122, "ChipButton", "button", "Filter chip with a growing check.", demoChipButton},
	{123, "CloseButton", "button", "Cross turning ninety degrees on hover.", demoCloseButton},
	{124, "MoreButton", "button", "Three dots opening a menu.", demoMoreButton},
	{125, "DropdownButton", "button", "Label with a flipping chevron and menu.", demoDropdownButton},
	{126, "TextButton", "button", "Inline text action with animated color.", demoTextButton},
	{127, "ProviderButton", "button", "Sign-in button with a provider icon.", demoProviderButton},
	{128, "ThemeToggle", "button", "Sun and moon swapping with a turn.", demoThemeToggle},
	{129, "VoiceButton", "button", "Mic toggle with pulsing recording rings.", demoVoiceButton},
	{130, "PlayButton", "button", "Play and pause icons crossing.", demoPlayButton},
	{131, "ExpandButton", "button", "Chevron turning one hundred eighty degrees.", demoExpandButton},
	{132, "SortButton", "button", "Cycles none, ascending and descending.", demoSortButton},
	{133, "RefreshButton", "button", "Icon spinning while refreshing.", demoRefreshButton},
	{134, "ShortcutButton", "button", "Click or shortcut firing one action.", demoShortcutButton},
	{135, "SlideConfirm", "button", "Thumb sliding to confirm or springing back.", demoSlideConfirm},
}

func init() { register(buttonEntries2...) }

func demoDownloadButton(log func(string)) {
	c, progress, stop := ui.Current(), ui.NewSignal(0.0), func() {}
	ui.OnCleanup(func() { stop() })
	var step func()
	step = func() {
		progress.Set(min(1, progress.Peek()+0.25))
		log(fmt.Sprintf("progress: %.0f", progress.Peek()*100))
		if progress.Peek() < 1 {
			stop = c.After(100*time.Millisecond, step)
		}
	}
	button.DownloadButton("Download", progress, func() {
		stop()
		progress.Set(0.25)
		stop = c.After(100*time.Millisecond, step)
		log("start")
	})
}

func demoUploadButton(log func(string)) {
	c, progress, stop := ui.Current(), ui.NewSignal(0.0), func() {}
	ui.OnCleanup(func() { stop() })
	var step func()
	step = func() {
		progress.Set(min(1, progress.Peek()+0.25))
		log(fmt.Sprintf("progress: %.0f", progress.Peek()*100))
		if progress.Peek() < 1 {
			stop = c.After(100*time.Millisecond, step)
		}
	}
	button.UploadButton("Upload", ui.NewSignal(""), progress, func() {
		stop()
		progress.Set(0.25)
		stop = c.After(100*time.Millisecond, step)
		log("start")
	}).OnChange(func() { log("files: 1") })
}

func demoSubmitButton(log func(string)) {
	c, state, stop := ui.Current(), ui.NewSignal(button.SubmitIdle), func() {}
	ui.OnCleanup(func() { stop() })
	button.SubmitButton("Submit", state.Get, func() {
		state.Set(button.SubmitLoading)
		log("loading")
		stop = c.After(500*time.Millisecond, func() {
			state.Set(button.SubmitSuccess)
			log("success")
		})
	})
}

func demoRippleButton(log func(string)) {
	button.RippleButton("Ripple", func() { log("ripple") })
}

func demoMagneticButton(log func(string)) {
	button.MagneticButton("Magnetic", func() { log("magnetic") })
}

func demoShimmerButton(log func(string)) {
	button.ShimmerButton("Shimmer", func() { log("shimmer") })
}

func demoPulseButton(log func(string)) {
	button.PulseButton("Pulse", func() { log("pulse") })
}

func demoArrowButton(log func(string)) {
	button.ArrowButton("Continue", func() { log("continue") })
}

func demoChipButton(log func(string)) {
	on := ui.NewSignal(false)
	button.ChipButton("Active", on).OnChange(func() { log(fmt.Sprintf("on: %v", on.Peek())) })
}

func demoCloseButton(log func(string)) {
	button.CloseButton("Close", func() { log("close") })
}

func demoMoreButton(log func(string)) {
	selected := ui.NewSignal("")
	targets := []button.Item{{ID: "rename", Label: "Rename"}, {ID: "delete", Label: "Delete"}}
	button.MoreButton("More", targets, selected).OnChange(func() {
		i := slices.IndexFunc(targets, func(it button.Item) bool { return it.ID == selected.Peek() })
		log("selected: " + targets[i].Label)
	})
}

func demoDropdownButton(log func(string)) {
	open, selected := ui.NewSignal(false), ui.NewSignal("")
	items := []button.Item{{ID: "email", Label: "Email"}, {ID: "call", Label: "Call"}}
	button.DropdownButton("Assign", items, open, selected).OnChange(func() {
		i := slices.IndexFunc(items, func(it button.Item) bool { return it.ID == selected.Peek() })
		log(fmt.Sprintf("open: %v, selected: %d", open.Peek(), i))
	})
}

func demoTextButton(log func(string)) {
	button.TextButton("Learn more", func() { log("learn more") })
}

func demoProviderButton(log func(string)) {
	button.ProviderButton("Continue with Provider", "globe", func() { log("provider") })
}

func demoThemeToggle(log func(string)) {
	dark := ui.NewSignal(false)
	button.ThemeToggle(dark, button.ThemeToggleOptions{}).OnChange(func() { log(fmt.Sprintf("dark: %v", dark.Peek())) })
}

func demoVoiceButton(log func(string)) {
	recording := ui.NewSignal(false)
	button.VoiceButton(recording, button.VoiceButtonOptions{}).OnChange(func() {
		log(fmt.Sprintf("recording: %v", recording.Peek()))
	})
}

func demoPlayButton(log func(string)) {
	playing := ui.NewSignal(false)
	button.PlayButton(playing, button.PlayButtonOptions{}).OnChange(func() {
		log(fmt.Sprintf("playing: %v", playing.Peek()))
	})
}

func demoExpandButton(log func(string)) {
	expanded := ui.NewSignal(false)
	button.ExpandButton(expanded, button.ExpandButtonOptions{}).OnChange(func() {
		log(fmt.Sprintf("expanded: %v", expanded.Peek()))
	})
}

func demoSortButton(log func(string)) {
	direction := ui.NewSignal(button.SortNone)
	button.SortButton("Sort", direction).OnChange(func() { log(fmt.Sprintf("direction: %d", direction.Peek())) })
}

func demoRefreshButton(log func(string)) {
	c, refreshing, stop := ui.Current(), ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	button.RefreshButton("Refresh", refreshing, func() {
		refreshing.Set(true)
		log("refresh")
		stop()
		stop = c.After(time.Second, func() {
			refreshing.Set(false)
			log("ready")
		})
	})
}

func demoShortcutButton(log func(string)) {
	button.ShortcutButton("Command", ui.Cmd, ui.KeyK, []string{"Ctrl", "K"}, func() { log("shortcut") })
}

func demoSlideConfirm(log func(string)) {
	button.SlideConfirm("Slide to confirm", func() { log("confirmed") }, button.SlideConfirmOptions{})
}
