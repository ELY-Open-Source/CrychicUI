package gallery

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var feedbackEntries = []Entry{
	{296, "Alert", "feedback", "Tinted message box with an icon; slides in.", demoAlert},
	{297, "DismissibleAlert", "feedback", "Alert with a close button; collapses out.", demoDismissibleAlert},
	{298, "Banner", "feedback", "Full-width bar with action and close; slides down.", demoBanner},
	{299, "Callout", "feedback", "Tinted box whose left border grows in.", demoCallout},
	{300, "InlineMessage", "feedback", "Icon and text in a line; fades in.", demoInlineMessage},
	{301, "Toaster", "feedback", "Styled toasts for c.AddToast; they slide and stack.", demoToaster},
	{302, "ToastCard", "feedback", "One toast card with action and close.", demoToastCard},
	{303, "Snackbar", "feedback", "Dark bar with one action; slides up.", demoSnackbar},
	{304, "Notice", "feedback", "Centered message on a surface; scales in.", demoNotice},
	{305, "ProgressBar", "feedback", "Bar whose fill eases to the value.", demoProgressBar},
	{306, "IndeterminateBar", "feedback", "Segment sliding along a track.", demoIndeterminateBar},
	{307, "StripedProgress", "feedback", "Bar with moving stripes.", demoStripedProgress},
	{308, "SegmentProgress", "feedback", "Segments filling in order.", demoSegmentProgress},
	{309, "ProgressRing", "feedback", "Circle whose arc draws; the value rolls.", demoProgressRing},
	{310, "Gauge", "feedback", "Half circle whose needle springs.", demoGauge},
	{311, "Spin", "feedback", "Arc spinner in three theme sizes.", demoSpin},
	{312, "DotsLoader", "feedback", "Three dots bouncing in turn.", demoDotsLoader},
	{313, "PulseLoader", "feedback", "Circle sending rings outward.", demoPulseLoader},
	{314, "BarsLoader", "feedback", "Equalizer bars rising and falling.", demoBarsLoader},
	{315, "OrbitLoader", "feedback", "Dot orbiting a ring.", demoOrbitLoader},
	{316, "Skeleton", "feedback", "Placeholder block with a moving sheen.", demoSkeleton},
	{317, "SkeletonText", "feedback", "Sheen lines, the last one shorter.", demoSkeletonText},
	{318, "SkeletonCard", "feedback", "Image block, title and lines of sheen.", demoSkeletonCard},
	{319, "SkeletonList", "feedback", "Rows of avatar and lines of sheen.", demoSkeletonList},
	{320, "EmptyState", "feedback", "Icon, title, text and action; rises in.", demoEmptyState},
	{321, "ErrorState", "feedback", "Shaking error icon, message and Retry.", demoErrorState},
	{322, "SuccessState", "feedback", "Check that draws, title and action.", demoSuccessState},
	{323, "NotFound", "feedback", "404 state with a home action; rises in.", demoNotFound},
}

func init() { register(feedbackEntries...) }

// progressControls steps a demo's value with two buttons.
func progressControls(v *ui.Signal[float64], log func(string)) {
	step := func(by float64) func() {
		return func() {
			v.Set(min(1, max(0, v.Peek()+by)))
			log(fmt.Sprintf("value: %.2f", v.Peek()))
		}
	}
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.Button("Less").Disabled(func() bool { return v.Get() <= 0 }).OnClick(step(-0.25))
		ui.Button("More").Disabled(func() bool { return v.Get() >= 1 }).OnClick(step(0.25))
	})
}

// showAgain is a button that opens what the user closed.
func showAgain(open *ui.Signal[bool], log func(string)) {
	ui.Show(func() bool { return !open.Get() }, func() {
		ui.Button("Show again").OnClick(func() {
			open.Set(true)
			log("shown")
		})
	})
}

func demoAlert(log func(string)) {
	ui.Column().Style(s.Gap(8), s.MaxWidth(480)).Children(func() {
		feedback.Alert(feedback.ToneInfo, "Heads up", "The beta ends on Friday.")
		feedback.Alert(feedback.ToneSuccess, "Deployed", "Version 2.4 is live.")
		feedback.Alert(feedback.ToneWarning, "Disk almost full", "Free some space soon.")
		feedback.Alert(feedback.ToneDanger, "Build failed", "Three tests did not pass.")
	})
}

func demoDismissibleAlert(log func(string)) {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Gap(8), s.MaxWidth(480)).Children(func() {
		feedback.DismissibleAlert(feedback.ToneWarning, "Trial ends soon", "Add a card to keep your data.", open, feedback.DismissibleAlertOptions{}).
			OnChange(func() { log("dismissed") })
		showAgain(open, log)
	})
}

func demoBanner(log func(string)) {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Gap(8)).Children(func() {
		feedback.Banner("A new version is ready.", "Update", func() { log("update") }, open, feedback.BannerOptions{}).
			OnChange(func() { log("closed") })
		showAgain(open, log)
	})
}

func demoCallout(log func(string)) {
	ui.Column().Style(s.MaxWidth(480)).Children(func() {
		feedback.Callout(feedback.ToneInfo, "Tip", func() {
			ui.Text("Press Ctrl+K anywhere to search every component.")
		})
	})
}

func demoInlineMessage(log func(string)) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		feedback.InlineMessage(feedback.ToneSuccess, "Changes saved")
		feedback.InlineMessage(feedback.ToneDanger, "Name is taken")
	})
}

func demoToaster(log func(string)) {
	c, n := ui.Current(), 0
	ui.Row().Style(s.Gap(8)).Children(func() {
		for _, kind := range []string{"info", "success", "error"} {
			ui.Button("Toast " + kind).OnClick(func() {
				n++
				id := fmt.Sprint(n)
				c.AddToast(ui.Toast{ID: id, Title: "Toast " + id, Description: "A " + kind + " message.", Type: kind,
					Action: "Undo", OnAction: func() { log("undo " + id) }, OnClose: func() { log("closed " + id) }})
				log("added " + id)
			})
		}
	})
	feedback.Toaster(feedback.ToasterOptions{})
}

func demoToastCard(log func(string)) {
	feedback.ToastCard(feedback.ToneSuccess, "Invite sent", "Ada will get an email.", func() { log("close") },
		feedback.ToastCardOptions{Action: "Copy link", OnAction: func() { log("copy link") }})
}

func demoSnackbar(log func(string)) {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Gap(12), s.Width(420)).Children(func() {
		ui.Button("Archive").OnClick(func() {
			open.Set(true)
			log("archived")
		})
		feedback.Snackbar("Conversation archived", "Undo", func() { log("undo") }, open)
	})
}

func demoNotice(log func(string)) {
	feedback.Notice("inbox", "All caught up", "Nothing new since this morning.")
}

func demoProgressBar(log func(string)) {
	v := ui.NewSignal(0.5)
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		feedback.ProgressBar("Upload", v)
		progressControls(v, log)
	})
}

func demoIndeterminateBar(log func(string)) {
	ui.Column().Style(s.Width(320)).Children(func() { feedback.IndeterminateBar("Connecting") })
}

func demoStripedProgress(log func(string)) {
	v := ui.NewSignal(0.5)
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		feedback.StripedProgress("Sync", v)
		progressControls(v, log)
	})
}

func demoSegmentProgress(log func(string)) {
	v := ui.NewSignal(0.5)
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		feedback.SegmentProgress("Steps", 4, func() int { return int(v.Get() * 4) })
		progressControls(v, log)
	})
}

func demoProgressRing(log func(string)) {
	v := ui.NewSignal(0.75)
	ui.Column().Style(s.Gap(12)).Children(func() {
		feedback.ProgressRing("Storage", v, feedback.ProgressRingOptions{})
		progressControls(v, log)
	})
}

func demoGauge(log func(string)) {
	v := ui.NewSignal(0.5)
	ui.Column().Style(s.Gap(12)).Children(func() {
		feedback.Gauge("CPU", func() float64 { return v.Get() * 100 }, 0, 100, feedback.GaugeOptions{Format: "%.0f%%"})
		progressControls(v, log)
	})
}

func demoSpin(log func(string)) {
	ui.Row().Style(s.Gap(16)).Children(func() {
		feedback.Spin("Loading small", feedback.SpinOptions{Size: feedback.SpinSmall})
		feedback.Spin("Loading", feedback.SpinOptions{})
		feedback.Spin("Loading large", feedback.SpinOptions{Size: feedback.SpinLarge})
	})
}

func demoDotsLoader(log func(string)) { feedback.DotsLoader("Loading") }

func demoPulseLoader(log func(string)) { feedback.PulseLoader("Loading") }

func demoBarsLoader(log func(string)) { feedback.BarsLoader("Loading") }

func demoOrbitLoader(log func(string)) { feedback.OrbitLoader("Loading") }

func demoSkeleton(log func(string)) {
	ui.Column().Style(s.Gap(8), s.Width(320)).Children(func() {
		feedback.Skeleton()
		feedback.Skeleton().Style(s.Height(80))
	})
}

func demoSkeletonText(log func(string)) {
	ui.Column().Style(s.Width(320)).Children(func() { feedback.SkeletonText(4) })
}

func demoSkeletonCard(log func(string)) { feedback.SkeletonCard() }

func demoSkeletonList(log func(string)) {
	ui.Column().Style(s.Width(360)).Children(func() { feedback.SkeletonList(3) })
}

func demoEmptyState(log func(string)) {
	feedback.EmptyState("inbox", "No messages", "Mail you get shows up here.", "Compose", func() { log("compose") })
}

func demoErrorState(log func(string)) {
	feedback.ErrorState("The server did not answer in time.", func() { log("retry") }, feedback.ErrorStateOptions{})
}

func demoSuccessState(log func(string)) {
	feedback.SuccessState("Payment complete", "A receipt is on its way.", "View order", func() { log("view order") })
}

func demoNotFound(log func(string)) {
	feedback.NotFound(func() { log("home") }, feedback.NotFoundOptions{})
}
