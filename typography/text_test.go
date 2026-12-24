package typography

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

type textForm = func(*ui.Signal[string]) ui.Element

func TestTextTransitions(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name  string
		want  string
		build textForm
	}{
		{"Title", "second", Title[*ui.Signal[string]]},
		{"Subtitle", "second", Subtitle[*ui.Signal[string]]},
		{"Paragraph", "second", Paragraph[*ui.Signal[string]]},
		{"Caption", "second", Caption[*ui.Signal[string]]},
		{"Overline", "SECOND", Overline[*ui.Signal[string]]},
		{"InlineCode", "second", InlineCode[*ui.Signal[string]]},
		{"Truncate", "second", Truncate[*ui.Signal[string]]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			text := ui.NewSignal("first")
			tt := uitest.Open(t, func() { tc.build(text) }, 300, 200)
			text.Set("second")
			tt.Frame()
			uitest.Settles(t, tt, tc.name)
			if !tt.HasText(tc.want) || tt.HasText("first") || tt.HasText("FIRST") {
				t.Errorf("texts %q", tt.Texts())
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestHeading(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			for i, text := range []string{"One", "Two", "Three", "Four", "Five", "Six"} {
				Heading(text, i+1)
			}
		})
	}, 300, 300)
	uitest.Settles(t, tt, "Heading")
	last := float32(1000)
	for i, text := range []string{"One", "Two", "Three", "Four", "Five", "Six"} {
		if h := uitest.Find(t, tt, text).H; h >= last {
			t.Errorf("level %d is %v high, the one above %v", i+1, h, last)
		} else {
			last = h
		}
		if a, ok := tt.AccessByRole(ui.RoleHeading, text); !ok || a.Level != i+1 {
			t.Errorf("%s reads as level %d, heading %v", text, a.Level, ok)
		}
	}
	for _, level := range []int{0, 7} {
		refuses(t, "typography: Heading level must be 1 through 6", func() { Heading("Bad", level) })
	}
}

// onWay tells whether d is still over half of from.
func onWay(d, from float32) bool {
	if from < 0 {
		d, from = -d, -from
	}
	return d >= from/2 && d <= from
}

func TestTextArrivals(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name  string
		x, y  float32 // where it comes from
		build textForm
	}{
		{"Display", 0, 8, Display[*ui.Signal[string]]},
		{"Lead", 0, 0, Lead[*ui.Signal[string]]},
		{"Eyebrow", -8, 0, Eyebrow[*ui.Signal[string]]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			text := ui.NewSignal("Words")
			tt := uitest.Open(t, func() { tc.build(text) }, 300, 200)
			start := uitest.Find(t, tt, "Words")
			uitest.Settles(t, tt, tc.name)
			rest := uitest.Find(t, tt, "Words")
			// The first frame is 16 ms on its way.
			if x, y := start.X-rest.X, start.Y-rest.Y; !onWay(x, tc.x) || !onWay(y, tc.y) {
				t.Errorf("comes from %v, %v, want %v, %v", x, y, tc.x, tc.y)
			}
			text.Set("Others")
			tt.Frame()
			uitest.Find(t, tt, "Others")
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestLabel(t *testing.T) {
	text := ui.NewSignal("Email")
	tt := uitest.Open(t, func() { Label(text, LabelOptions{Required: true}) }, 300, 200)
	uitest.Settles(t, tt, "Label mark")
	if !tt.HasText("*") {
		t.Error("required mark missing")
	}
	text.Set("Account")
	tt.Frame()
	uitest.Settles(t, tt, "Label text")
	uitest.Find(t, tt, "Account")
	plain := uitest.Open(t, func() { Label("Email", LabelOptions{}) }, 300, 200)
	if plain.HasText("*") {
		t.Error("an optional field shows the mark")
	}
}
