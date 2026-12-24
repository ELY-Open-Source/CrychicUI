package gallery

import (
	"fmt"
	"image"
	stdcolor "image/color"
	"sync"

	"github.com/ELY-Open-Source/CrychicUI/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var displayEntries = []Entry{
	{136, "Badge", "display", "Small semantic pill popping in.", demoBadge},
	{137, "DotBadge", "display", "Dot popping over a child's corner.", demoDotBadge},
	{138, "CountBadge", "display", "Rolling count with a 99+ cap.", demoCountBadge},
	{139, "StatusBadge", "display", "Status dot pulsing while live.", demoStatusBadge},
	{140, "Tag", "display", "Rounded tag with an optional icon.", demoTag},
	{141, "RemovableTag", "display", "Tag collapsing out when removed.", demoRemovableTag},
	{142, "Chip", "display", "Avatar and text pill lifting on hover.", demoChip},
	{143, "Avatar", "display", "Image or initials in a circle.", demoAvatar},
	{144, "AvatarGroup", "display", "Overlapping avatars spreading on hover.", demoAvatarGroup},
	{145, "AvatarStatus", "display", "Avatar with an animated presence dot.", demoAvatarStatus},
	{146, "Persona", "display", "Avatar, name and role fading in.", demoPersona},
	{147, "InfoCard", "display", "Title, body and footer card lifting on hover.", demoInfoCard},
	{148, "MediaCard", "display", "Card whose top image zooms on hover.", demoMediaCard},
	{149, "StatCard", "display", "Label, rolling value and delta card.", demoStatCard},
	{150, "Stat", "display", "Muted label over a rolling value.", demoStat},
	{151, "KPI", "display", "Big number with a trend arrow.", demoKPI},
	{152, "Delta", "display", "Signed change colored up or down.", demoDelta},
	{153, "ListItem", "display", "Icon, text and trailing slot with optional click.", demoListItem},
	{154, "DescriptionList", "display", "Key and value rows fading in.", demoDescriptionList},
	{155, "KeyValue", "display", "One key-value pair with cross-fading value.", demoKeyValue},
	{156, "Timeline", "display", "Vertical events staggering in.", demoTimeline},
	{157, "Activity", "display", "Actor, action, object and time fading in.", demoActivity},
	{158, "Ribbon", "display", "Corner ribbon sliding in.", demoRibbon},
	{159, "Indicator", "display", "Status dot animating to a new color.", demoIndicator},
	{160, "IconView", "display", "Lucide icon swapping with a content transition.", demoIconView},
	{161, "IconBox", "display", "Icon in a tinted square with animated color.", demoIconBox},
	{162, "Logo", "display", "Mark turning in beside a wordmark.", demoLogo},
	{163, "Placeholder", "display", "Dashed box with hover-animated dashes.", demoPlaceholder},
}

func init() { register(displayEntries...) }

var sampleBitmap = sync.OnceValue(func() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			img.Set(x, y, stdcolor.RGBA{R: 80, G: 100, B: 220, A: 255})
		}
	}
	return ui.NewBitmap(img)
})

func demoBadge(log func(string)) {
	ui.Row().Style(s.Gap(8)).Children(func() {
		display.Badge("Neutral", display.BadgeOptions{})
		display.Badge("Accent", display.BadgeOptions{Variant: display.BadgeAccent})
		display.Badge("Success", display.BadgeOptions{Variant: display.BadgeSuccess})
		display.Badge("Warning", display.BadgeOptions{Variant: display.BadgeWarning})
		display.Badge("Danger", display.BadgeOptions{Variant: display.BadgeDanger})
	})
}

func demoDotBadge(log func(string)) {
	display.DotBadge(display.DotBadgeOptions{}, func() { ui.Text("Inbox") })
}

func demoCountBadge(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("count", 98, log)
		display.CountBadge(n.Get, func() { ui.Text("Inbox") })
	})
}

func demoStatusBadge(log func(string)) {
	live := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(live, "Live").OnChange(func() { log(fmt.Sprintf("live: %v", live.Peek())) })
		display.StatusBadge("Deploy", live)
	})
}

func demoTag(log func(string)) {
	display.Tag("Design", display.TagOptions{Icon: "tag"})
}

func demoRemovableTag(log func(string)) {
	visible := ui.NewSignal(true)
	display.RemovableTag("Docs", visible).OnChange(func() { log("removed") })
}

func demoChip(log func(string)) {
	display.Chip("Ada", sampleBitmap)
}

func demoAvatar(log func(string)) {
	ui.Row().Style(s.Gap(12)).Children(func() {
		display.Avatar("Crychic UI", nil)
		display.Avatar("Ada", sampleBitmap)
	})
}

func demoAvatarGroup(log func(string)) {
	display.AvatarGroup([]display.AvatarGroupItem{
		{ID: "ada", Name: "Ada Lovelace"},
		{ID: "grace", Name: "Grace Hopper"},
		{ID: "alan", Name: "Alan Turing"},
		{ID: "katherine", Name: "Katherine Johnson"},
	}, display.AvatarGroupOptions{})
}

func demoAvatarStatus(log func(string)) {
	status := ui.NewSignal(display.PresenceOffline)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Button("Cycle").OnClick(func() {
			status.Set((status.Peek() + 1) % 4)
			log(fmt.Sprintf("status: %d", status.Peek()))
		})
		display.AvatarStatus("Ada", nil, status.Get)
	})
}

func demoPersona(log func(string)) {
	display.Persona("Ada Lovelace", "Engineer", nil)
}

func demoInfoCard(log func(string)) {
	display.InfoCard("Release", "Version two is ready.", func() { ui.Text("Read the notes") })
}

func demoMediaCard(log func(string)) {
	display.MediaCard("Photo", "A useful caption", sampleBitmap())
}

func demoStatCard(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("revenue", 1234, log)
		display.StatCard("Revenue", func() float64 { return float64(n.Get()) + 0.5 }, 4.5)
	})
}

func demoStat(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("users", 12, log)
		display.Stat("Users", func() float64 { return float64(n.Get()) })
	})
}

func demoKPI(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("growth", 12000, log)
		value := func() float64 { return float64(n.Get()) }
		delta := func() float64 { return float64(n.Get()-11900) / 100 }
		display.KPI("Growth", value, delta)
	})
}

func demoDelta(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("delta", 8, log)
		display.Delta(func() float64 { return float64(n.Get() - 10) })
	})
}

func demoListItem(log func(string)) {
	display.ListItem("Inbox", "Three messages", display.ListItemOptions{
		Icon:    "inbox",
		OnClick: func() { log("open inbox") },
	}, func() { ui.Text("Now") })
}

func demoDescriptionList(log func(string)) {
	display.DescriptionList([]display.KeyValuePair{
		{ID: "name", Key: "Name", Value: "Crychic"},
		{ID: "kind", Key: "Kind", Value: "UI"},
	})
}

func demoKeyValue(log func(string)) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		n := counter("status", 1, log)
		display.KeyValue("Status", func() string { return fmt.Sprintf("Revision %d", n.Get()) })
	})
}

func demoTimeline(log func(string)) {
	display.Timeline([]display.TimelineItem{
		{ID: "created", Text: "Created"},
		{ID: "reviewed", Text: "Reviewed"},
		{ID: "shipped", Text: "Shipped"},
	})
}

func demoActivity(log func(string)) {
	display.Activity("Ada", "edited", "Spec", "now")
}

func demoRibbon(log func(string)) {
	display.Ribbon("New", func() { ui.Box().Style(s.Size(160, 100), s.Background(s.Palette.Surface)) })
}

func demoIndicator(log func(string)) {
	on := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(on, "Success").OnChange(func() { log(fmt.Sprintf("on: %v", on.Peek())) })
		display.Indicator(func() s.Color {
			if on.Get() {
				return s.Palette.Success
			}
			return s.Palette.Accent
		})
	})
}

func demoIconView(log func(string)) {
	settings := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(settings, "Settings").OnChange(func() { log(fmt.Sprintf("settings: %v", settings.Peek())) })
		display.IconView(func() string {
			if settings.Get() {
				return "settings"
			}
			return "house"
		}, display.IconViewOptions{})
	})
}

func demoIconBox(log func(string)) {
	success := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Toggle(success, "Success").OnChange(func() { log(fmt.Sprintf("success: %v", success.Peek())) })
		display.IconBox("bell", display.IconBoxOptions{Color: func() s.Color {
			if success.Get() {
				return s.Palette.Success
			}
			return s.Palette.Accent
		}})
	})
}

func demoLogo(log func(string)) {
	display.Logo("sparkles", "CrychicUI")
}

func demoPlaceholder(log func(string)) {
	display.Placeholder("Drop files", 240, 120)
}
