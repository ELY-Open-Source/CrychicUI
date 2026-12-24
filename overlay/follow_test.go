package overlay

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestInspectorFollowsItsProps(t *testing.T) {
	props := ui.NewSignalFunc([]Prop{{"w", "Width", "320"}}, nil)
	tt := uitest.Open(t, func() { Inspector("Layer", props, ui.NewSignal(true), InspectorOptions{}) }, 800, 500)
	props.Set([]Prop{{"w", "Width", "480"}, {"h", "Height", "240"}})
	uitest.Rests(t, tt, "changed")
	if !tt.HasText("480") || !tt.HasText("Height") || tt.HasText("320") {
		t.Errorf("after a change: %q", tt.Texts())
	}
}

func TestNotificationPanelFollowsItsGroups(t *testing.T) {
	groups := ui.NewSignalFunc([]NoticeGroup{{"a", "Today", []Notice{{"n", "Build", "green", true}}}}, nil)
	tt := uitest.Open(t, func() { NotificationPanel("Bell", groups, ui.NewSignal(true), NotificationPanelOptions{}) }, 500, 400)
	groups.Set([]NoticeGroup{{"a", "Now", []Notice{{"n", "Build", "red", false}}}})
	uitest.Rests(t, tt, "changed")
	if !tt.HasText("Now") || !tt.HasText("red") || tt.HasText("green") || tt.HasExactText("1") {
		t.Errorf("after a change: %q", tt.Texts())
	}
}

func TestMiniPlayerFollowsItsProgress(t *testing.T) {
	progress := ui.NewSignal(0.0)
	tt := uitest.Open(t, func() { MiniPlayer("Song", "", ui.NewSignal(false), progress, MiniPlayerOptions{}) }, 400, 200)
	uitest.Rests(t, tt, "player")
	r := uitest.Find(t, tt, "Song")
	lit := func() bool { return is(tt, r.X+r.W/2, r.Y+r.H-2, ui.LightTheme().Accent) }
	if lit() {
		t.Error("lit half way at 0")
	}
	progress.Set(0.9)
	tt.Frame()
	uitest.Settles(t, tt, "progress")
	if !lit() {
		t.Error("not lit half way at 0.9")
	}
}

func TestHoverCardOpensOnFocus(t *testing.T) {
	tt := uitest.Open(t, func() {
		HoverCard("Profile", block("Ada", 100, 32), func() { ui.Text("Mathematician") })
		block("Next", 100, 32)
	}, 600, 400)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.HasText("Mathematician") {
		t.Error("focus did not show the card")
	}
}
