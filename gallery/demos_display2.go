package gallery

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var displayEntries2 = []Entry{
	{164, "Feature", "display", "Icon box, title and text rising in.", demoFeature},
	{165, "Metric", "display", "Rolling value with a unit.", demoMetric},
	{166, "Stars", "display", "Read-only rating with halves.", demoStars},
	{167, "Price", "display", "New price rolls beside an old struck price.", demoPrice},
	{168, "Version", "display", "Version pill cross-fading on change.", demoVersion},
	{169, "Legend", "display", "Swatches with labels fading in.", demoLegend},
	{170, "Swatch", "display", "Color sample with a label and animated color.", demoSwatch},
	{171, "StepList", "display", "Done, current and next steps.", demoStepList},
	{172, "Checklist", "display", "Read-only checks growing in.", demoChecklist},
	{173, "Picture", "display", "Rounded image fading in with a Fit option.", demoPicture},
	{174, "Thumbnail", "display", "Small image with an icon fallback.", demoThumbnail},
	{175, "Figure", "display", "Image and caption fading in.", demoFigure},
	{176, "Locale", "display", "Language pill cross-fading.", demoLocale},
	{177, "Presence", "display", "Status dot and label with animated color.", demoPresence},
	{178, "OrSeparator", "display", "Label between two growing lines.", demoOrSeparator},
	{179, "Watermark", "display", "Faint tiled text over content.", demoWatermark},
	{180, "AccentCard", "display", "Card with a growing accent border.", demoAccentCard},
	{181, "Comparison", "display", "Before and after values with a rolling result.", demoComparison},
	{182, "Score", "display", "Number in a ring drawing to value.", demoScore},
	{183, "Level", "display", "Level number and bar to the next.", demoLevel},
	{184, "Streak", "display", "Flickering flame and rolling day count.", demoStreak},
	{185, "Achievement", "display", "Icon and name with an unlock shine.", demoAchievement},
	{186, "Counter", "display", "Big number counting toward a target.", demoCounter},
	{187, "LiveClock", "display", "Current time with ticking seconds.", demoLiveClock},
	{188, "CountdownTo", "display", "Days to seconds remaining with rolling digits.", demoCountdownTo},
	{189, "Weather", "display", "Condition icon and temperature.", demoWeather},
	{190, "IDCard", "display", "Avatar, name and fields rising on a card.", demoIDCard},
}

func init() { register(displayEntries2...) }

func demoFeature(log func(string)) {
	display.Feature("sparkles", "Fast", "Motion and sound included.")
}

func demoMetric(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("latency", 12, log)
		display.Metric(func() float64 { return float64(n.Get()) }, "ms")
	})
}

func demoStars(log func(string)) {
	display.Stars(3.5, display.StarsOptions{})
}

func demoPrice(log func(string)) {
	display.Price(10, 12, "USD")
}

func demoVersion(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("version", 1, log)
		display.Version(func() string { return fmt.Sprintf("1.%d.0", n.Get()) })
	})
}

func demoLegend(log func(string)) {
	display.Legend([]display.LegendItem{
		{ID: "now", Label: "Now", Color: s.Palette.Accent},
		{ID: "done", Label: "Done", Color: s.Palette.Success},
	})
}

func demoSwatch(log func(string)) {
	success := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(success, "Success").OnChange(func() { log(fmt.Sprintf("success: %v", success.Peek())) })
		display.Swatch(func() s.Color {
			if success.Get() {
				return s.Palette.Success
			}
			return s.Palette.Accent
		})
	})
}

func demoStepList(log func(string)) {
	current := ui.NewSignal(0)
	steps := []display.StepListItem{
		{ID: "draft", Label: "Draft"},
		{ID: "review", Label: "Review"},
		{ID: "ship", Label: "Ship"},
	}
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Next").OnClick(func() {
			current.Set(min(len(steps)-1, current.Peek()+1))
			log(fmt.Sprintf("current: %d", current.Peek()))
		})
		display.StepList(steps, func() string { return steps[current.Get()].ID })
	})
}

func demoChecklist(log func(string)) {
	done := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(done, "Write").OnChange(func() { log(fmt.Sprintf("done: %v", done.Peek())) })
		display.Checklist(func() []display.ChecklistItem {
			return []display.ChecklistItem{
				{ID: "write", Label: "Write", Done: done.Get()},
				{ID: "review", Label: "Review", Done: true},
			}
		})
	})
}

func demoPicture(log func(string)) {
	display.Picture(sampleBitmap, display.PictureOptions{Fit: ui.Cover})
}

func demoThumbnail(log func(string)) {
	ui.Row().Style(s.Gap(12)).Children(func() {
		display.Thumbnail(sampleBitmap, "image")
		display.Thumbnail(nil, "image")
	})
}

func demoFigure(log func(string)) {
	display.Figure(sampleBitmap, "A generated square")
}

func demoLocale(log func(string)) {
	chinese := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(chinese, "中文").OnChange(func() { log(fmt.Sprintf("chinese: %v", chinese.Peek())) })
		display.Locale(func() string {
			if chinese.Get() {
				return "中文"
			}
			return "EN"
		})
	})
}

func demoPresence(log func(string)) {
	status := ui.NewSignal(display.PresenceOffline)
	labels := []string{"Offline", "Online", "Away", "Busy"}
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Cycle").OnClick(func() {
			status.Set((status.Peek() + 1) % 4)
			log("presence: " + labels[status.Peek()])
		})
		display.Presence(status.Get, func() string { return labels[status.Get()] })
	})
}

func demoOrSeparator(log func(string)) {
	display.OrSeparator("OR")
}

func demoWatermark(log func(string)) {
	display.Watermark("DRAFT", func() { ui.Box().Style(s.Size(220, 120), s.Background(s.Palette.Surface)) })
}

func demoAccentCard(log func(string)) {
	display.AccentCard(func() { ui.Text("An important card") })
}

func demoComparison(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("after", 12, log)
		display.Comparison(10, func() float64 { return float64(n.Get()) })
	})
}

func demoScore(log func(string)) {
	value := ui.NewSignal(42)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("+10").OnClick(func() {
			value.Set((value.Peek() + 10) % 101)
			log(fmt.Sprintf("score: %d", value.Peek()))
		})
		display.Score(func() float64 { return float64(value.Get()) }, display.ScoreOptions{})
	})
}

func demoLevel(log func(string)) {
	progress := ui.NewSignal(0.25)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Add progress").OnClick(func() {
			next := progress.Peek() + 0.25
			if next > 1 {
				next = 0.25
			}
			progress.Set(next)
			log(fmt.Sprintf("progress: %.2f", next))
		})
		display.Level(func() int { return 2 }, progress, display.LevelOptions{})
	})
}

func demoStreak(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("days", 4, log)
		display.Streak(n.Get)
	})
}

func demoAchievement(log func(string)) {
	unlocked := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(unlocked, "Unlocked").OnChange(func() { log(fmt.Sprintf("unlocked: %v", unlocked.Peek())) })
		display.Achievement("First ship", "trophy", unlocked)
	})
}

func demoCounter(log func(string)) {
	target := ui.NewSignal(100)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Add 25").OnClick(func() {
			target.Set(target.Peek() + 25)
			log(fmt.Sprintf("target: %d", target.Peek()))
		})
		display.Counter(target.Get)
	})
}

func demoLiveClock(log func(string)) {
	display.LiveClock()
}

func demoCountdownTo(log func(string)) {
	display.CountdownTo(ui.Current().Now().Add(90 * time.Second))
}

func demoWeather(log func(string)) {
	condition := ui.NewSignal(display.WeatherSunny)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Cycle").OnClick(func() {
			condition.Set((condition.Peek() + 1) % 4)
			log(fmt.Sprintf("condition: %d", condition.Peek()))
		})
		display.Weather(condition.Get, 22.5, "°C")
	})
}

func demoIDCard(log func(string)) {
	display.IDCard("Ada Lovelace", nil, []display.KeyValuePair{
		{ID: "role", Key: "Role", Value: "Engineer"},
		{ID: "team", Key: "Team", Value: "Interface"},
	})
}
