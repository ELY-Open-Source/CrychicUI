package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var feedbackEntries2 = []Entry{
	{324, "OfflineState", "feedback", "Pulsing offline icon and Retry.", demoOfflineState},
	{325, "Maintenance", "feedback", "Rocking tools icon and a message.", demoMaintenance},
	{326, "LoadingVeil", "feedback", "Dims content under a spinner; fades in and out.", demoLoadingVeil},
	{327, "Busy", "feedback", "Inline spinner and text cross-fading to done.", demoBusy},
	{328, "UploadProgress", "feedback", "File rows with bars; rows come and go.", demoUploadProgress},
	{329, "StepCount", "feedback", "\"Step 2 of 5\" over a filling bar.", demoStepCount},
	{330, "TimeLeftBar", "feedback", "Bar draining over a duration.", demoTimeLeftBar},
	{331, "RetryIn", "feedback", "Counts down, then enables Retry.", demoRetryIn},
	{332, "ErrorList", "feedback", "Field errors; a click focuses the field.", demoErrorList},
	{333, "FieldError", "feedback", "Error text that shakes in.", demoFieldError},
	{334, "Hint", "feedback", "Muted help text with an info icon.", demoHint},
	{335, "Attention", "feedback", "Ring pulsing around a child.", demoAttention},
	{336, "Beacon", "feedback", "Pulsing hotspot; a click opens a tip.", demoBeacon},
	{337, "SaveStatus", "feedback", "Saving spinner cross-fading to a saved check.", demoSaveStatus},
	{338, "SyncStatus", "feedback", "Synced, syncing and failed; syncing spins.", demoSyncStatus},
	{339, "ConnectionStatus", "feedback", "Online, reconnecting and offline dot.", demoConnectionStatus},
	{340, "LiveDot", "feedback", "Red dot pulsing beside LIVE.", demoLiveDot},
	{341, "QuotaBar", "feedback", "Used of a limit; warning past 80%.", demoQuotaBar},
	{342, "StorageBar", "feedback", "Usage bar of growing parts with a legend.", demoStorageBar},
	{343, "Strength", "feedback", "Password strength in four bars and a word.", demoStrength},
	{344, "LevelMeter", "feedback", "Level bars whose peak falls back.", demoLevelMeter},
	{345, "Battery", "feedback", "Battery filling to a level; charging pulses.", demoBattery},
	{346, "Signal", "feedback", "Four bars by strength; bars rise.", demoSignal},
	{347, "ServiceStatus", "feedback", "Service rows with status dots and uptime.", demoServiceStatus},
	{348, "AnnouncementBar", "feedback", "Messages sliding up in turn.", demoAnnouncementBar},
	{349, "UndoToast", "feedback", "Toast with Undo and a countdown ring.", demoUndoToast},
	{350, "UnlockToast", "feedback", "Achievement toast with a passing shine.", demoUnlockToast},
}

func init() { register(feedbackEntries2...) }

// busyFor is true for d after each start.
func busyFor(d time.Duration) (busy *ui.Signal[bool], start func()) {
	c, stop := ui.Current(), func() {}
	busy = ui.NewSignal(false)
	ui.OnCleanup(func() { stop() })
	return busy, func() {
		busy.Set(true)
		stop()
		stop = c.After(d, func() { busy.Set(false) })
	}
}

func demoOfflineState(log func(string)) {
	feedback.OfflineState(func() { log("retry") }, feedback.OfflineStateOptions{})
}

func demoMaintenance(log func(string)) { feedback.Maintenance(feedback.MaintenanceOptions{}) }

func demoLoadingVeil(log func(string)) {
	loading, load := busyFor(2 * time.Second)
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		ui.Button("Reload").Disabled(loading).OnClick(func() {
			load()
			log("reloading")
		})
		feedback.LoadingVeil(loading, feedback.LoadingVeilOptions{}, func() {
			ui.Column().Style(s.Gap(6), s.Padding(16), s.Background(s.Palette.Surface)).Children(func() {
				ui.Text("Quarterly report").Style(s.FontWeight(s.Bold))
				ui.Text("Revenue rose eight percent.")
			})
		})
	})
}

func demoBusy(log func(string)) {
	busy := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Toggle").OnClick(func() {
			busy.Set(!busy.Peek())
			log(fmt.Sprintf("busy: %v", busy.Peek()))
		})
		feedback.Busy(busy, "Saving draft", "Draft saved")
	})
}

func demoUploadProgress(log func(string)) {
	ups, next := ui.NewSignalFunc([]feedback.Upload{{ID: "1", Name: "cover.png", Progress: 0.4}, {ID: "2", Name: "notes.pdf", Progress: 1}}, slices.Equal), 3
	ui.Column().Style(s.Gap(12), s.Width(360)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Advance").OnClick(func() {
				list := slices.Clone(ups.Peek())
				for i := range list {
					list[i].Progress = min(1, list[i].Progress+0.2)
				}
				ups.Set(list)
				log("advanced")
			})
			ui.Button("Add").OnClick(func() {
				ups.Set(append(slices.Clone(ups.Peek()), feedback.Upload{ID: fmt.Sprint(next), Name: fmt.Sprintf("file-%d.txt", next)}))
				next++
				log("added")
			})
			ui.Button("Clear done").OnClick(func() {
				ups.Set(slices.DeleteFunc(slices.Clone(ups.Peek()), func(u feedback.Upload) bool { return u.Progress >= 1 }))
				log("cleared")
			})
		})
		feedback.UploadProgress(ups)
	})
}

func demoStepCount(log func(string)) {
	step := ui.NewSignal(2)
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		feedback.StepCount(step.Get, 5, feedback.StepCountOptions{})
		ui.Button("Next").Disabled(func() bool { return step.Get() >= 5 }).OnClick(func() {
			step.Set(step.Peek() + 1)
			log(fmt.Sprintf("step: %d", step.Peek()))
		})
	})
}

func demoTimeLeftBar(log func(string)) {
	c, ends := ui.Current(), ui.NewSignal(time.Time{})
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		ui.Button("Start 5 s").OnClick(func() {
			ends.Set(c.Now().Add(5 * time.Second))
			log("started")
		})
		feedback.TimeLeftBar("Offer", ends.Get, 5*time.Second)
	})
}

func demoRetryIn(log func(string)) {
	c, at := ui.Current(), ui.NewSignal(time.Time{})
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.Button("Fail").OnClick(func() {
			at.Set(c.Now().Add(5 * time.Second))
			log("failed")
		})
		feedback.RetryIn(at.Get, func() { log("retry") }, feedback.RetryInOptions{})
	})
}

func demoErrorList(log func(string)) {
	name, email := ui.NewSignal(""), ui.NewSignal("ada@")
	field := func(v *ui.Signal[string], label, key string) ui.Element {
		return ui.TextInput(v).Placeholder(label).
			OnChange(func() { log(fmt.Sprintf("%s length: %d", key, len(v.Peek()))) }).
			OnFocus(func(on bool) {
				if on {
					log("focused: " + key)
				}
			})
	}
	ui.Column().Style(s.Gap(8), s.Width(320)).Children(func() {
		na, em := field(name, "Name", "name"), field(email, "Email", "email")
		feedback.ErrorList([]feedback.FormError{{ID: "name", Message: "Name is required", Field: na}, {ID: "email", Message: "Email is invalid", Field: em}},
			feedback.ErrorListOptions{})
	})
}

func demoFieldError(log func(string)) {
	v := ui.NewSignal("ab")
	ui.Column().Style(s.Gap(6), s.Width(320)).Children(func() {
		ui.TextInput(v).Placeholder("Username").OnChange(func() { log(fmt.Sprintf("length: %d", len(v.Peek()))) })
		feedback.FieldError(func() string {
			if len(v.Get()) < 3 {
				return "Use three characters or more."
			}
			return ""
		})
	})
}

func demoHint(log func(string)) { feedback.Hint("Passwords need eight characters or more.") }

func demoAttention(log func(string)) {
	on := ui.NewSignal(true)
	ui.Box().Style(s.Padding(12)).Children(func() {
		feedback.Attention(on, func() {
			ui.Button("Try the new editor").OnClick(func() {
				on.Set(false)
				log("clicked")
			})
		})
	})
}

func demoBeacon(log func(string)) {
	ui.Row().Style(s.Gap(12), s.Padding(12)).Children(func() {
		ui.Text("Export")
		feedback.Beacon("What is new", "Charts now export to PNG and SVG.").OnChange(func() { log("tip toggled") })
	})
}

func demoSaveStatus(log func(string)) {
	saving, save := busyFor(1500 * time.Millisecond)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Edit").OnClick(func() {
			save()
			log("saving")
		})
		feedback.SaveStatus(saving, feedback.SaveStatusOptions{})
	})
}

func demoSyncStatus(log func(string)) {
	state := ui.NewSignal(feedback.Synced)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			for i, name := range []string{"Synced", "Syncing", "Failed"} {
				ui.Button(name).OnClick(func() {
					state.Set(feedback.SyncState(i))
					log("state: " + name)
				})
			}
		})
		feedback.SyncStatus(state.Get, feedback.SyncStatusOptions{})
	})
}

func demoConnectionStatus(log func(string)) {
	state := ui.NewSignal(feedback.Online)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			for i, name := range []string{"Online", "Reconnecting", "Offline"} {
				ui.Button("Set " + name).OnClick(func() {
					state.Set(feedback.Connection(i))
					log("state: " + name)
				})
			}
		})
		feedback.ConnectionStatus(state.Get, feedback.ConnectionStatusOptions{})
	})
}

func demoLiveDot(log func(string)) { feedback.LiveDot(feedback.LiveDotOptions{}) }

func demoQuotaBar(log func(string)) {
	used := ui.NewSignal(6.0)
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		feedback.QuotaBar("Seats", used, 10, feedback.QuotaBarOptions{})
		ui.Button("Add seat").Disabled(func() bool { return used.Get() >= 10 }).OnClick(func() {
			used.Set(used.Peek() + 1)
			log(fmt.Sprintf("seats: %.0f", used.Peek()))
		})
	})
}

func demoStorageBar(log func(string)) {
	parts := []feedback.StoragePart{{ID: "photos", Name: "Photos", Size: 48, Color: s.Palette.Accent},
		{ID: "apps", Name: "Apps", Size: 22, Color: s.Palette.Success}, {ID: "mail", Name: "Mail", Size: 9, Color: s.Palette.Warning}}
	ui.Column().Style(s.Width(360)).Children(func() {
		feedback.StorageBar("Disk", parts, 128, feedback.StorageBarOptions{})
	})
}

func demoStrength(log func(string)) {
	pw := ui.NewSignal("hunter")
	ui.Column().Style(s.Gap(8), s.Width(320)).Children(func() {
		ui.TextInput(pw).Password(true).Placeholder("Password").OnChange(func() { log(fmt.Sprintf("length: %d", len(pw.Peek()))) })
		feedback.Strength("Password strength", func() int { return min(4, len(pw.Get())/3) }, feedback.StrengthOptions{})
	})
}

func demoLevelMeter(log func(string)) {
	v := ui.NewSignal(0.6)
	ui.Row().Style(s.Gap(16)).Children(func() {
		feedback.LevelMeter("Input", v)
		ui.Slider(v, 0, 1).Label("Level").Style(s.Width(200)).OnChange(func() { log(fmt.Sprintf("level: %.2f", v.Peek())) })
	})
}

func demoBattery(log func(string)) {
	v, charging := ui.NewSignal(0.15), ui.NewSignal(false)
	ui.Row().Style(s.Gap(16)).Children(func() {
		feedback.Battery("Battery", v, charging)
		ui.Checkbox(charging, "Charging").OnChange(func() { log(fmt.Sprintf("charging: %v", charging.Peek())) })
		ui.Slider(v, 0, 1).Label("Level").Style(s.Width(160)).OnChange(func() { log(fmt.Sprintf("level: %.2f", v.Peek())) })
	})
}

func demoSignal(log func(string)) {
	v := ui.NewSignal(3)
	step := func(by int) func() {
		return func() {
			v.Set(v.Peek() + by)
			log(fmt.Sprintf("bars: %d", v.Peek()))
		}
	}
	ui.Row().Style(s.Gap(16)).Children(func() {
		feedback.Signal("Wi-Fi", v.Get)
		ui.Button("Weaker").Disabled(func() bool { return v.Get() == 0 }).OnClick(step(-1))
		ui.Button("Stronger").Disabled(func() bool { return v.Get() == 4 }).OnClick(step(1))
	})
}

func demoServiceStatus(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() {
		feedback.ServiceStatus([]feedback.Service{
			{ID: "api", Name: "API", State: feedback.Operational, Uptime: 0.9998},
			{ID: "dashboard", Name: "Dashboard", State: feedback.Operational, Uptime: 0.9991},
			{ID: "search", Name: "Search", State: feedback.Degraded, Uptime: 0.973},
			{ID: "webhooks", Name: "Webhooks", State: feedback.Down, Uptime: 0.912},
		}, feedback.ServiceStatusOptions{})
	})
}

func demoAnnouncementBar(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() {
		feedback.AnnouncementBar([]string{"Free shipping over $50", "New colors just landed", "Members save ten percent"},
			feedback.AnnouncementBarOptions{Every: 3 * time.Second}).OnChange(func() { log("rotated") })
	})
}

func demoUndoToast(log func(string)) {
	open, undone := ui.NewSignal(false), false
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Delete message").OnClick(func() {
			open.Set(true)
			log("deleted")
		})
		feedback.UndoToast("Message deleted", open, func() {
			undone = true
			log("undo")
		}, feedback.UndoToastOptions{}).OnChange(func() {
			if !undone {
				log("closed")
			}
			undone = false
		})
	})
}

func demoUnlockToast(log func(string)) {
	open := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Finish lesson").OnClick(func() {
			open.Set(true)
			log("unlocked")
		})
		feedback.UnlockToast("Seven-day streak", "You studied every day this week.", open)
	})
}
