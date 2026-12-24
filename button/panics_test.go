package button

import (
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func isNil(name, what string) string {
	return "button: " + name + " \"Go\" requires non-nil " + what
}

func TestPanics(t *testing.T) {
	on, n, id := ui.NewSignal(false), ui.NewSignal(0), ui.NewSignal("")
	one, twins := items("A"), []Item{{ID: "x", Label: "A"}, {ID: "x", Label: "B"}}
	idle := func() SubmitState { return SubmitIdle }
	const (
		group    = "button: ButtonGroup needs items and a valid selection"
		dropdown = "button: DropdownButton needs a label, items and state"
		more     = "button: MoreButton needs a label, targets and selection"
		share    = "button: ShareButton needs targets and valid selection"
		split    = "button: SplitButton needs targets and valid selection"
		speed    = "button: SpeedDial needs state and actions"
		like     = "button: LikeButton needs state and a non-negative count"
		counter  = "button: CounterButton needs a non-negative count"
		fraction = "button: progress must be between zero and one"
		keys     = "button: ShortcutButton needs a label and keys"
	)
	for _, tc := range []struct {
		want string
		view func()
	}{
		{"button: CloseButton needs a label", func() { CloseButton("", nothing) }},
		{"button: IconButton needs a label", func() { IconButton("", "pencil", nothing) }},
		{"button: ToggleButton needs state", func() { ToggleButton("Go", nil) }},
		{"button: ChipButton needs state", func() { ChipButton("Go", nil) }},
		{"button: StarButton needs state", func() { StarButton(nil, StarButtonOptions{}) }},
		{"button: FollowButton needs state", func() { FollowButton(nil, FollowButtonOptions{}) }},
		{"button: PlayButton needs state", func() { PlayButton(nil, PlayButtonOptions{}) }},
		{"button: VoiceButton needs state", func() { VoiceButton(nil, VoiceButtonOptions{}) }},
		{"button: ThemeToggle needs state", func() { ThemeToggle(nil, ThemeToggleOptions{}) }},
		{"button: ExpandButton needs state", func() { ExpandButton(nil, ExpandButtonOptions{}) }},
		{like, func() { LikeButton(nil, n, LikeButtonOptions{}) }},
		{like, func() { LikeButton(on, nil, LikeButtonOptions{}) }},
		{like, func() { LikeButton(on, ui.NewSignal(-1), LikeButtonOptions{}) }},
		{counter, func() { CounterButton("Go", nil) }},
		{counter, func() { CounterButton("Go", ui.NewSignal(-1)) }},
		{"button: SortButton needs a valid direction", func() { SortButton("Go", nil) }},
		{"button: SortButton needs a valid direction", func() { SortButton("Go", ui.NewSignal(SortDirection(9))) }},
		{group, func() { ButtonGroup(nil, id) }},
		{group, func() { ButtonGroup(one, nil) }},
		{group, func() { ButtonGroup(one, id) }},
		{dropdown, func() { DropdownButton("", one, on, id) }},
		{dropdown, func() { DropdownButton("Go", nil, on, id) }},
		{dropdown, func() { DropdownButton("Go", one, nil, id) }},
		{dropdown, func() { DropdownButton("Go", one, on, nil) }},
		{dropdown, func() { DropdownButton("Go", one, on, ui.NewSignal("gone")) }},
		{more, func() { MoreButton("", one, id) }},
		{more, func() { MoreButton("Go", nil, id) }},
		{more, func() { MoreButton("Go", one, nil) }},
		{more, func() { MoreButton("Go", one, ui.NewSignal("gone")) }},
		{share, func() { ShareButton("Go", nil, id) }},
		{share, func() { ShareButton("Go", one, nil) }},
		{share, func() { ShareButton("Go", one, ui.NewSignal("gone")) }},
		{split, func() { SplitButton("Go", nil, id, nothing) }},
		{split, func() { SplitButton("Go", one, nil, nothing) }},
		{split, func() { SplitButton("Go", one, ui.NewSignal("gone"), nothing) }},
		{speed, func() { SpeedDial(nil, dial(), id, SpeedDialOptions{}) }},
		{speed, func() { SpeedDial(on, nil, id, SpeedDialOptions{}) }},
		{speed, func() { SpeedDial(on, dial(), nil, SpeedDialOptions{}) }},
		{speed, func() { SpeedDial(on, dial(), ui.NewSignal("gone"), SpeedDialOptions{}) }},
		{fraction, func() { DownloadButton("Go", math.NaN(), nothing) }},
		{fraction, func() { DownloadButton("Go", 1.5, nothing) }},
		{fraction, func() { UploadButton("Go", id, -0.1, nothing) }},
		{"button: UploadButton needs a path", func() { UploadButton("Go", nil, 0.0, nothing) }},
		{"button: SubmitButton state out of range", func() { SubmitButton("Go", func() SubmitState { return 9 }, nothing) }},
		{"button: HoldButton duration must be positive", func() { HoldButton("Go", nothing, HoldButtonOptions{Duration: -1}) }},
		{"button: UndoButton duration must be positive", func() { UndoButton("Go", nothing, UndoButtonOptions{Duration: -1}) }},
		{"button: SlideConfirm width is too small", func() { SlideConfirm("Go", nothing, SlideConfirmOptions{Width: 40}) }},
		{keys, func() { ShortcutButton("", 0, ui.KeyK, []string{"K"}, nothing) }},
		{keys, func() { ShortcutButton("Go", 0, ui.KeyK, nil, nothing) }},
		{"button: Solid requires non-nil label", func() { Solid((*ui.Signal[string])(nil), nothing) }},
		{isNil("Solid", "onClick"), func() { Solid("Go", nil) }},
		{isNil("SplitButton", "onClick"), func() { SplitButton("Go", one, id, nil) }},
		{isNil("ShortcutButton", "onClick"), func() { ShortcutButton("Go", 0, ui.KeyK, []string{"K"}, nil) }},
		{isNil("LoadingButton", "busy"), func() { LoadingButton("Go", (*ui.Signal[bool])(nil), nothing) }},
		{isNil("LoadingButton", "onClick"), func() { LoadingButton("Go", on, nil) }},
		{isNil("RefreshButton", "refreshing"), func() { RefreshButton("Go", (func() bool)(nil), nothing) }},
		{isNil("RefreshButton", "onClick"), func() { RefreshButton("Go", on, nil) }},
		{isNil("SubmitButton", "state"), func() { SubmitButton("Go", nil, nothing) }},
		{isNil("SubmitButton", "onClick"), func() { SubmitButton("Go", idle, nil) }},
		{isNil("DownloadButton", "progress"), func() { DownloadButton("Go", (*ui.Signal[float64])(nil), nothing) }},
		{isNil("DownloadButton", "onClick"), func() { DownloadButton("Go", 0.0, nil) }},
		{isNil("UploadButton", "onClick"), func() { UploadButton("Go", id, 0.0, nil) }},
		{isNil("ConfirmButton", "onConfirm"), func() { ConfirmButton("Go", nil, ConfirmButtonOptions{}) }},
		{isNil("HoldButton", "onComplete"), func() { HoldButton("Go", nil, HoldButtonOptions{}) }},
		{isNil("CopyButton", "text"), func() { CopyButton("Go", (*ui.Signal[string])(nil), CopyButtonOptions{}) }},
		{isNil("UndoButton", "onUndo"), func() { UndoButton("Go", nil, UndoButtonOptions{}) }},
		{isNil("SlideConfirm", "onConfirm"), func() { SlideConfirm("Go", nil, SlideConfirmOptions{}) }},
	} {
		uitest.Panics(t, tc.want, open(tc.view))
	}
	for name, view := range map[string]func(){
		"button: ButtonGroup":           func() { ButtonGroup(twins, ui.NewSignal("x")) },
		"button: DropdownButton \"Go\"": func() { DropdownButton("Go", twins, on, id) },
		"button: MoreButton \"Go\"":     func() { MoreButton("Go", twins, id) },
		"button: ShareButton \"Go\"":    func() { ShareButton("Go", twins, id) },
		"button: SplitButton \"Go\"":    func() { SplitButton("Go", twins, id, nothing) },
		"button: SpeedDial \"Go\"": func() {
			SpeedDial(on, []SpeedDialAction{{"x", "A", "plus"}, {"x", "B", "plus"}}, id, SpeedDialOptions{Label: "Go"})
		},
	} {
		uitest.Panics(t, name+" duplicate key x (keys must be unique)", open(view))
	}
	unnamed := []Item{{Label: "A"}}
	for name, view := range map[string]func(){
		"DropdownButton": func() { DropdownButton("Go", unnamed, on, id) },
		"MoreButton":     func() { MoreButton("Go", unnamed, id) },
		"ShareButton":    func() { ShareButton("Go", unnamed, id) },
		"SplitButton":    func() { SplitButton("Go", unnamed, id, nothing) },
		"SpeedDial": func() {
			SpeedDial(on, []SpeedDialAction{{Label: "A", Icon: "plus"}}, id, SpeedDialOptions{Label: "Go"})
		},
	} {
		uitest.Panics(t, "button: "+name+" \"Go\" requires non-empty item ID", open(view))
	}
}

// TestLaterBadValues breaks each followed range after the build.
func TestLaterBadValues(t *testing.T) {
	for want, build := range map[string]func() (view, spoil func()){
		"button: progress must be between zero and one": func() (view, spoil func()) {
			v := ui.NewSignal(0.0)
			return func() { DownloadButton("Go", v, nothing) }, func() { v.Set(math.Inf(1)) }
		},
		"button: SubmitButton state out of range": func() (view, spoil func()) {
			v := ui.NewSignal(SubmitIdle)
			return func() { SubmitButton("Go", v.Get, nothing) }, func() { v.Set(-1) }
		},
		"button: SortButton needs a valid direction": func() (view, spoil func()) {
			v := ui.NewSignal(SortNone)
			return func() { SortButton("Go", v) }, func() { v.Set(3) }
		},
		"button: CounterButton needs a non-negative count": func() (view, spoil func()) {
			v := ui.NewSignal(0)
			return func() { CounterButton("Go", v) }, func() { v.Set(-1) }
		},
		"button: LikeButton needs state and a non-negative count": func() (view, spoil func()) {
			v := ui.NewSignal(0)
			return func() { LikeButton(ui.NewSignal(false), v, LikeButtonOptions{}) }, func() { v.Set(-1) }
		},
		"button: ButtonGroup needs items and a valid selection": func() (view, spoil func()) {
			v := ui.NewSignal("id-A")
			return func() { ButtonGroup(items("A"), v) }, func() { v.Set("") }
		},
		"button: ShareButton needs targets and valid selection": func() (view, spoil func()) {
			v := ui.NewSignal("")
			return func() { ShareButton("Go", items("A"), v) }, func() { v.Set("gone") }
		},
	} {
		view, spoil := build()
		tt := ui.NewTester(view, 300, 200)
		uitest.Panics(t, want, func() {
			spoil()
			tt.Frame()
		})
	}
}
