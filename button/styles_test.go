package button

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestActions holds every button that only runs its action.
func TestActions(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name   string
		cue    sound.Cue
		hovers bool
		build  func(label string, onClick func()) ui.Element
	}{
		{"Solid", sound.Tap, true, Solid[string]},
		{"Soft", sound.Tap, true, Soft[string]},
		{"Outline", sound.Tap, true, Outline[string]},
		{"Ghost", sound.Tap, true, Ghost[string]},
		{"Destructive", sound.Delete, true, Destructive[string]},
		{"Pill", sound.Tap, true, Pill[string]},
		{"TextButton", sound.Tap, true, TextButton[string]},
		{"ArrowButton", sound.Tap, true, ArrowButton[string]},
		{"CloseButton", sound.Close, true, CloseButton[string]},
		{"IconButton", sound.Tap, true, func(l string, fn func()) ui.Element { return IconButton(l, "pencil", fn) }},
		{"IconLabel", sound.Tap, true, func(l string, fn func()) ui.Element { return IconLabel(l, "pencil", fn) }},
		{"ProviderButton", sound.Tap, true, func(l string, fn func()) ui.Element { return ProviderButton(l, "globe", fn) }},
		{"Fab", sound.Pop, true, func(l string, fn func()) ui.Element { return Fab(l, "plus", fn) }},
		{"RippleButton", sound.Tap, false, RippleButton[string]},
		{"PulseButton", sound.Tap, false, PulseButton[string]},
		{"ShimmerButton", sound.Tap, false, ShimmerButton[string]},
		{"MagneticButton", sound.Tap, false, MagneticButton[string]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			clicks, off := 0, ui.NewSignal(false)
			tt := show(t, func() { tc.build("Continue", counts(&clicks)).Disabled(off) })
			if tc.hovers {
				uitest.Rests(t, tt, tc.name)
				before := tt.Image()
				tt.MoveTo(middle(box(t, tt, "Continue")))
				uitest.Settles(t, tt, tc.name+" hover")
				hovered := tt.Image()
				if same(before, hovered) {
					t.Error("hover shows nothing")
				}
				tt.Press(middle(box(t, tt, "Continue")), 0)
				uitest.Settles(t, tt, tc.name+" press")
				if same(hovered, tt.Image()) {
					t.Error("a press shows nothing")
				}
				tt.MoveTo(at(290, 190))
				tt.Release(at(290, 190))
				if clicks != 0 {
					t.Error("a release outside clicked")
				}
			}
			cues := uitest.Baseline()
			uitest.Click(t, tt, "Continue")
			if clicks != 1 {
				t.Errorf("%d clicks, want 1", clicks)
			}
			uitest.Cues(t, cues, tc.cue)
			off.Set(true)
			tt.Frame()
			tt.ClickAt(middle(box(t, tt, "Continue")))
			if clicks != 1 {
				t.Error("a disabled button ran its action")
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// TestPressedLook finds both the press colour and its scale.
func TestPressedLook(t *testing.T) {
	tt := show(t, func() { ui.Column().Style(s.Padding(20)).Children(func() { Solid("Continue", nothing) }) })
	r := box(t, tt, "Continue")
	tt.Press(middle(r), 0)
	uitest.Settles(t, tt, "press")
	if got := box(t, tt, "Continue"); got.W >= r.W {
		t.Errorf("width %v pressed, %v at rest", got.W, r.W)
	}
	if x, y := int(r.X+r.W/2), int(r.Y+4); !near(tt.Image(), x, y, ui.LightTheme().AccentPressed) {
		t.Errorf("pressed color %v", tt.Image().RGBAAt(x, y))
	}
}

// TestMovingButtonsShrink holds the press of buttons that draw or lean.
func TestMovingButtonsShrink(t *testing.T) {
	for name, build := range map[string]func(string, func()) ui.Element{
		"RippleButton": RippleButton[string], "PulseButton": PulseButton[string],
		"ShimmerButton": ShimmerButton[string], "MagneticButton": MagneticButton[string],
		"HoldButton": func(l string, fn func()) ui.Element { return HoldButton(l, fn, HoldButtonOptions{}) },
	} {
		tt := show(t, func() { build("Continue", nothing) })
		r := box(t, tt, "Continue")
		tt.Press(middle(r), 0)
		rest(tt)
		if got := box(t, tt, "Continue"); got.W >= r.W {
			t.Errorf("%s: width %v pressed, %v at rest", name, got.W, r.W)
		}
	}
}

func TestFabArrives(t *testing.T) {
	tt := show(t, func() { Fab("Add", "plus", nothing) })
	small := box(t, tt, "Add").W
	uitest.Settles(t, tt, "Fab arrival")
	if got := box(t, tt, "Add").W; small >= got || got != 56 {
		t.Errorf("width %v on arrival, %v at rest", small, got)
	}
}

// TestDestructiveFollowsTheme finds its mixed colours in both appearances.
func TestDestructiveFollowsTheme(t *testing.T) {
	tt := show(t, func() { Destructive("Delete", nothing) })
	r := box(t, tt, "Delete")
	tt.MoveTo(middle(r))
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		img, theme := rest(tt), ui.LightTheme()
		if dark {
			theme = ui.DarkTheme()
		}
		if want := theme.Danger.Mix(theme.Text, 0.08); !near(img, int(r.X+r.W/2), int(r.Y+3), want) {
			t.Errorf("dark %v: hover %v, want %v", dark, img.RGBAAt(int(r.X+r.W/2), int(r.Y+3)), want)
		}
	}
}

func TestLabelsFollow(t *testing.T) {
	yes, n, progress := ui.NewSignal(false), ui.NewSignal(2), ui.NewSignal(0.5)
	some, none := items("Draft"), ui.NewSignal("")
	cases := map[string]func(l *ui.Signal[string]){
		"Solid":          func(l *ui.Signal[string]) { Solid(l, nothing) },
		"Soft":           func(l *ui.Signal[string]) { Soft(l, nothing) },
		"Outline":        func(l *ui.Signal[string]) { Outline(l, nothing) },
		"Ghost":          func(l *ui.Signal[string]) { Ghost(l, nothing) },
		"Destructive":    func(l *ui.Signal[string]) { Destructive(l, nothing) },
		"Pill":           func(l *ui.Signal[string]) { Pill(l, nothing) },
		"TextButton":     func(l *ui.Signal[string]) { TextButton(l, nothing) },
		"ArrowButton":    func(l *ui.Signal[string]) { ArrowButton(l, nothing) },
		"CloseButton":    func(l *ui.Signal[string]) { CloseButton(l, nothing) },
		"IconButton":     func(l *ui.Signal[string]) { IconButton(l, "pencil", nothing) },
		"IconLabel":      func(l *ui.Signal[string]) { IconLabel(l, "pencil", nothing) },
		"ProviderButton": func(l *ui.Signal[string]) { ProviderButton(l, "globe", nothing) },
		"Fab":            func(l *ui.Signal[string]) { Fab(l, "plus", nothing) },
		"RippleButton":   func(l *ui.Signal[string]) { RippleButton(l, nothing) },
		"PulseButton":    func(l *ui.Signal[string]) { PulseButton(l, nothing) },
		"ShimmerButton":  func(l *ui.Signal[string]) { ShimmerButton(l, nothing) },
		"MagneticButton": func(l *ui.Signal[string]) { MagneticButton(l, nothing) },
		"ToggleButton":   func(l *ui.Signal[string]) { ToggleButton(l, yes) },
		"ChipButton":     func(l *ui.Signal[string]) { ChipButton(l, yes) },
		"CounterButton":  func(l *ui.Signal[string]) { CounterButton(l, n) },
		"SortButton":     func(l *ui.Signal[string]) { SortButton(l, ui.NewSignal(SortNone)) },
		"LoadingButton":  func(l *ui.Signal[string]) { LoadingButton(l, yes, nothing) },
		"RefreshButton":  func(l *ui.Signal[string]) { RefreshButton(l, yes, nothing) },
		"SubmitButton":   func(l *ui.Signal[string]) { SubmitButton(l, func() SubmitState { return SubmitIdle }, nothing) },
		"DownloadButton": func(l *ui.Signal[string]) { DownloadButton(l, progress, nothing) },
		"UploadButton":   func(l *ui.Signal[string]) { UploadButton(l, ui.NewSignal(""), progress, nothing) },
		"ConfirmButton":  func(l *ui.Signal[string]) { ConfirmButton(l, nothing, ConfirmButtonOptions{}) },
		"HoldButton":     func(l *ui.Signal[string]) { HoldButton(l, nothing, HoldButtonOptions{}) },
		"CopyButton":     func(l *ui.Signal[string]) { CopyButton(l, "text", CopyButtonOptions{}) },
		"UndoButton":     func(l *ui.Signal[string]) { UndoButton(l, nothing, UndoButtonOptions{}) },
		"ShareButton":    func(l *ui.Signal[string]) { ShareButton(l, some, none) },
		"MoreButton":     func(l *ui.Signal[string]) { MoreButton(l, some, none) },
		"SplitButton":    func(l *ui.Signal[string]) { SplitButton(l, some, none, nothing) },
		"DropdownButton": func(l *ui.Signal[string]) { DropdownButton(l, some, yes, none) },
		"ShortcutButton": func(l *ui.Signal[string]) { ShortcutButton(l, ui.Cmd, ui.KeyK, []string{"K"}, nothing) },
		"SlideConfirm":   func(l *ui.Signal[string]) { SlideConfirm(l, nothing, SlideConfirmOptions{}) },
	}
	iconOnly := map[string]bool{"CloseButton": true, "IconButton": true, "Fab": true, "MoreButton": true}
	for name, build := range cases {
		label := ui.NewSignal("Before")
		tt := show(t, func() { build(label) })
		label.Set("After")
		tt.Frame()
		if !has(tt, "After") || has(tt, "Before") {
			t.Errorf("%s keeps its old name", name)
		}
		if !iconOnly[name] && (!tt.HasExactText("After") || tt.HasExactText("Before")) {
			t.Errorf("%s shows %q", name, tt.Texts())
		}
	}
}

// TestAnotherSpacing holds the paddings and the bound radius.
func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			Solid("Solid", nothing)
			TextButton("Text", nothing)
			IconButton("Icon", "pencil", nothing)
			Fab("Fab", "plus", nothing)
		})
	}, 300, 400)
	uitest.Rests(t, tt, "arrival")
	size := map[string]ui.Rect{}
	for _, name := range []string{"Solid", "Text", "Icon", "Fab"} {
		size[name] = box(t, tt, name)
	}
	wide := ui.LightTheme()
	wide.Spacing = 6
	c.SetTheme(wide)
	rest(tt)
	for name, grown := range map[string]ui.Point{"Solid": at(14, 6), "Text": at(4, 4), "Icon": at(20, 20), "Fab": at(28, 28)} {
		was, r := size[name], box(t, tt, name)
		if r.W-was.W != grown.X || r.H-was.H != grown.Y {
			t.Errorf("%s grew by %v x %v, want %v", name, r.W-was.W, r.H-was.H, grown)
		}
	}
}
