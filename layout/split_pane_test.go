package layout

import (
	"bytes"
	"fmt"
	"image"
	"log/slog"
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const badSize = "layout: SplitPane needs a finite, non-negative size"

func area(label string) func() { return func() { ui.Box().Label(label).Style(filled) } }

// open shows two areas split and counts the edits.
func open(t *testing.T, size *ui.Signal[float32], w, h float32) (*ui.Tester, *int) {
	t.Helper()
	changes := 0
	return uitest.Open(t, func() {
		SplitPane(size, area("Left"), area("Right")).OnChange(func() { changes++ })
	}, w, h), &changes
}

func at(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

// resized is the log of one drag's end.
func resized(size float32) string {
	return "level=DEBUG msg=\"crychic: sound\" cue=tick played=false\n" +
		fmt.Sprintf("level=DEBUG msg=\"crychic: SplitPane resized\" size=%v\n", size)
}

// logs collects the log without its times.
func logs(t *testing.T) *bytes.Buffer {
	var out bytes.Buffer
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug, ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}})))
	return &out
}

func TestSplitPaneDrags(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt, changes := open(t, size, 400, 200)
	uitest.Rests(t, tt, "SplitPane")
	tt.Press(at(104, 100), 0)
	tt.MoveTo(at(130, 100))
	tt.MoveTo(at(154, 100))
	uitest.Cues(t, before)
	tt.Release(at(154, 100))
	tt.Frame()
	if size.Peek() != 150 || *changes != 2 {
		t.Errorf("size %v, changes %d, want 150 and one for each move", size.Peek(), *changes)
	}
	tt.MoveTo(at(300, 100))
	tt.SetDark(true)
	tt.MoveTo(at(154, 100))
	uitest.Cues(t, before, sound.Tick)
	if l, r := uitest.Find(t, tt, "Left"), uitest.Find(t, tt, "Right"); l.W != 150 || r.X != 158 {
		t.Errorf("panes %v, %v, want 150 wide and at 158", l, r)
	}
	tt.Drag(at(154, 100), at(-50, 100))
	if size.Peek() != 40 {
		t.Errorf("size %v, want clamp to 40", size.Peek())
	}
	tt.Drag(at(44, 100), at(600, 100))
	if want := float32(400 - 8 - 40); size.Peek() != want {
		t.Errorf("size %v, want clamp to %v", size.Peek(), want)
	}
	tt.Frame()
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	uitest.Rests(t, tt, "SplitPane")
}

func TestSplitPaneZeroClosesTheFirst(t *testing.T) {
	size, border := ui.NewSignal[float32](100), ui.LightTheme().Border
	tt, changes := open(t, size, 400, 200)
	for range 2 {
		size.Set(0)
		tt.Frame()
		if l, ok := tt.Find("Left"); ok {
			t.Errorf("first pane still at %v", l)
		}
		if tt.Focus("Divider") == nil {
			t.Error("closed: divider still takes the focus")
		}
		if r := uitest.Find(t, tt, "Right"); r.X != 0 || r.W != 400 {
			t.Errorf("second pane %v, want all 400", r)
		}
		if x := lineAt(t, tt.Image(), border, 0, 400); x != -1 {
			t.Errorf("line stays at %d", x)
		}
		size.Set(100)
		tt.Frame()
		if l, r := uitest.Find(t, tt, "Left"), uitest.Find(t, tt, "Right"); l.W != 100 || r.X != 108 {
			t.Errorf("open again: panes %v, %v, want 100 wide and at 108", l, r)
		}
		if err := tt.Focus("Divider"); err != nil {
			t.Errorf("open again: %v", err)
		}
		if x := lineAt(t, tt.Image(), border, 0, 400); x != 104 {
			t.Errorf("open again: line at %d, want 104", x)
		}
	}
	if *changes != 0 {
		t.Errorf("%d changes without an edit", *changes)
	}
}

func TestSplitPaneStillPressIsNoChange(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt, changes := open(t, size, 400, 200)
	for range 3 {
		tt.Press(at(104, 100), 0)
		tt.Frame()
		tt.Release(at(104, 100))
	}
	tt.Frame()
	if size.Peek() != 100 || *changes != 0 {
		t.Errorf("still presses: size %v, %d changes", size.Peek(), *changes)
	}
	uitest.Cues(t, before)
}

func TestSplitPaneNarrowKeepsMinimum(t *testing.T) {
	size := ui.NewSignal[float32](40)
	tt, changes := open(t, size, 60, 100)
	tt.Drag(at(44, 50), at(50, 50))
	if size.Peek() != 40 || *changes != 0 {
		t.Errorf("size %v, %d changes, want 40 and none", size.Peek(), *changes)
	}
}

func TestSplitPaneKeys(t *testing.T) {
	size, before := ui.NewSignal[float32](50), uitest.Baseline()
	tt, changes := open(t, size, 400, 200)
	if err := tt.Focus("Divider"); err != nil || !tt.Focused("Divider") {
		t.Fatalf("divider takes no focus: %v", err)
	}
	for i, step := range []struct {
		key           ui.Key
		size          float32
		changes, cues int
	}{{ui.KeyRight, 60, 1, 1}, {ui.KeyLeft, 50, 2, 2}, {ui.KeyLeft, 40, 3, 3}, {ui.KeyLeft, 40, 3, 3}, {ui.KeyDown, 40, 3, 3}} {
		tt.Key(0, step.key)
		tt.Frame()
		if size.Peek() != step.size || *changes != step.changes {
			t.Errorf("key %d: size %v, changes %d, want %v, %d", i, size.Peek(), *changes, step.size, step.changes)
		}
		uitest.Cues(t, before, []sound.Cue{sound.Tick, sound.Tick, sound.Tick}[:step.cues]...)
	}
	uitest.Rests(t, tt, "SplitPane")
}

func TestSplitPaneKeyInASmallRoom(t *testing.T) {
	size, before := ui.NewSignal[float32](300), uitest.Baseline()
	tt, changes := open(t, size, 200, 200)
	if err := tt.Focus("Divider"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if size.Peek() != 152 || *changes != 1 {
		t.Errorf("size %v, changes %d, want the 152 shown and 1", size.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestSplitPanePressTakesFocus(t *testing.T) {
	tt, _ := open(t, ui.NewSignal[float32](100), 400, 200)
	tt.Drag(at(104, 100), at(124, 100))
	tt.Key(0, ui.KeyRight)
	if l := uitest.Find(t, tt, "Left"); !tt.Focused("Divider") || l.W != 130 {
		t.Errorf("focused %v, width %v, want 130", tt.Focused("Divider"), l.W)
	}
}

func TestSplitPaneFollowsTheSignal(t *testing.T) {
	size, before := ui.NewSignal[float32](100), uitest.Baseline()
	tt, changes := open(t, size, 400, 200)
	size.Set(200)
	tt.Frame()
	if l, r := uitest.Find(t, tt, "Left"), uitest.Find(t, tt, "Right"); l.W != 200 || r.X != 208 || r.W != 192 {
		t.Errorf("panes %v, %v, want 200 wide and 192 at 208", l, r)
	}
	if x := lineAt(t, tt.Image(), ui.LightTheme().Border, 200, 208); x != 204 {
		t.Errorf("line at %d, want 204", x)
	}
	tt.Resize(200, 200)
	if l := uitest.Find(t, tt, "Left"); l.W != 152 || size.Peek() != 200 {
		t.Errorf("width %v in a small room, size %v, want 152 and 200 kept", l.W, size.Peek())
	}
	if *changes != 0 {
		t.Errorf("%d changes without an edit", *changes)
	}
	uitest.Cues(t, before)
	uitest.Rests(t, tt, "SplitPane")
}

func TestSplitPaneDisabledByTheCaller(t *testing.T) {
	size, off, before, changes := ui.NewSignal[float32](100), ui.NewSignal(true), uitest.Baseline(), 0
	tt := uitest.Open(t, func() {
		SplitPane(size, area("Left"), area("Right")).OnChange(func() { changes++ }).Disabled(off)
	}, 400, 200)
	try := func(want float32, edits int) {
		t.Helper()
		tt.Drag(at(104, 100), at(124, 100))
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if size.Peek() != want || changes != edits {
			t.Errorf("size %v, changes %d, want %v, %d", size.Peek(), changes, want, edits)
		}
	}
	try(100, 0)
	uitest.Cues(t, before)
	off.Set(false)
	tt.Frame()
	try(130, 2)
}

func TestSplitPaneAccess(t *testing.T) {
	size := ui.NewSignal[float32](100)
	tt, _ := open(t, size, 400, 200)
	size.Set(120)
	tt.Frame()
	d, ok := tt.AccessByRole(ui.RoleSplitter, "Divider")
	if !ok || d.Value != "120" || d.Min != 40 || d.Max != 352 || !d.Focusable {
		t.Errorf("divider %v: value %q, range %v to %v, focusable %v", ok, d.Value, d.Min, d.Max, d.Focusable)
	}
}

func near(img *image.RGBA, x, y int, want s.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) bool { return a-b < 4 || b-a < 4 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}

// lineAt finds the column of color between lo and hi.
func lineAt(t *testing.T, img *image.RGBA, color s.Color, lo, hi int) int {
	t.Helper()
	found := -1
	for x := lo; x < hi; x++ {
		if near(img, x, 100, color) {
			if found >= 0 {
				t.Errorf("columns %d and %d both match", found, x)
			}
			found = x
		}
	}
	return found
}

func TestSplitPaneLine(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name  string
		theme *ui.Theme
	}{{"light", ui.LightTheme()}, {"dark", ui.DarkTheme()}} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt, _ := open(t, ui.NewSignal[float32](100), 400, 200)
			tt.SetDark(tc.name == "dark")
			if x := lineAt(t, tt.Image(), tc.theme.Resolve(tc.theme.Border), 100, 108); x != 104 {
				t.Errorf("line at %d, want 104", x)
			}
			tt.MoveTo(at(104, 50))
			if x := lineAt(t, tt.Image(), tc.theme.Resolve(tc.theme.Accent), 100, 108); x != 104 {
				t.Errorf("accent line at %d, want 104", x)
			}
			tt.MoveTo(at(300, 50))
			if x := lineAt(t, tt.Image(), tc.theme.Resolve(tc.theme.Accent), 100, 108); x != -1 {
				t.Errorf("accent line stays at %d", x)
			}
			uitest.Rests(t, tt, "SplitPane")
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestSplitPaneLineStaysInsidePadding(t *testing.T) {
	tt := uitest.Open(t, func() {
		SplitPane(ui.NewSignal[float32](100), area("Left"), area("Right")).Style(s.Padding(12))
	}, 400, 200)
	img, border := tt.Image(), ui.LightTheme().Border
	if x := lineAt(t, img, border, 112, 120); x != 116 {
		t.Errorf("line at %d, want 116", x)
	}
	if near(img, 116, 11, border) || !near(img, 116, 12, border) || !near(img, 116, 187, border) || near(img, 116, 188, border) {
		t.Error("line does not span rows 12 to 187")
	}
}

func TestSplitPaneFollowsTheDirection(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name        string
		window, box ui.Direction
		first, line float32
		size        float32
	}{
		{"window", ui.RightToLeft, ui.RightToLeft, 300, 296, 80},
		{"box in a left to right window", ui.LeftToRight, ui.RightToLeft, 300, 296, 80},
		{"left to right box in a right to left window", ui.RightToLeft, ui.LeftToRight, 0, 104, 120},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			size := ui.NewSignal[float32](100)
			tt := uitest.Open(t, func() {
				ui.Box().Direction(tc.box).Style(filled).Children(func() { SplitPane(size, area("Left"), area("Right")) })
			}, 400, 200)
			tt.SetDirection(tc.window)
			if l, r := uitest.Find(t, tt, "Left"), uitest.Find(t, tt, "Right"); l.X != tc.first || r.W != 292 {
				t.Errorf("panes %v, %v, want the first at %v", l, r, tc.first)
			}
			if x := lineAt(t, tt.Image(), ui.LightTheme().Border, 0, 400); float32(x) != tc.line {
				t.Errorf("line at %d, want %v", x, tc.line)
			}
			tt.Drag(at(tc.line, 100), at(tc.line+20, 100))
			if size.Peek() != tc.size {
				t.Errorf("size %v, want %v", size.Peek(), tc.size)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestSplitPaneAtAnotherSpacing(t *testing.T) {
	size, wide := ui.NewSignal[float32](100), ui.LightTheme()
	wide.Spacing = 5
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		SplitPane(size, area("Left"), area("Right"))
	}, 400, 200)
	c.SetTheme(wide)
	tt.Frame()
	if r := uitest.Find(t, tt, "Right"); r.X != 110 {
		t.Errorf("second pane at %v, want 110", r.X)
	}
	if x := lineAt(t, tt.Image(), wide.Border, 100, 110); x != 105 {
		t.Errorf("line at %d, want 105", x)
	}
	tt.Drag(at(105, 100), at(600, 100))
	if size.Peek() != 350 {
		t.Errorf("size %v, want 350", size.Peek())
	}
}

// TestSplitPaneHandleIsItsGap has a gap below MyGo's least handle.
func TestSplitPaneHandleIsItsGap(t *testing.T) {
	size, tight, before := ui.NewSignal[float32](100), ui.LightTheme(), uitest.Baseline()
	tight.Spacing = 2
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		SplitPane(size, area("Left"), area("Right"))
	}, 400, 200)
	c.SetTheme(tight)
	tt.Frame()
	for _, x := range []float32{99.5, 104.5} {
		if tt.Drag(at(x, 100), at(150, 100)); size.Peek() != 100 {
			t.Errorf("a drag from %v left size %v, want 100", x, size.Peek())
		}
	}
	tt.Frame()
	uitest.Cues(t, before)
	tt.Drag(at(102, 100), at(152, 100))
	tt.Frame()
	if size.Peek() != 150 {
		t.Errorf("size %v, want 150", size.Peek())
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestSplitPaneRejects(t *testing.T) {
	none, fine := func() {}, func() *ui.Signal[float32] { return ui.NewSignal[float32](100) }
	bad := []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), -1}
	show := func(size *ui.Signal[float32], first, second func()) func() {
		return func() { ui.NewTester(func() { SplitPane(size, first, second) }, 100, 100).Close() }
	}
	uitest.Panics(t, badSize, show(nil, none, none))
	uitest.Panics(t, "layout: SplitPane requires non-nil first", show(fine(), nil, none))
	uitest.Panics(t, "layout: SplitPane requires non-nil second", show(fine(), none, nil))
	for _, v := range bad {
		uitest.Panics(t, badSize, show(ui.NewSignal(v), none, none))
	}
	size := fine()
	tt, _ := open(t, size, 400, 200)
	for _, v := range bad {
		uitest.Panics(t, badSize, func() { size.Set(v) })
		size.Set(150)
		tt.Frame()
		if l := uitest.Find(t, tt, "Left"); l.W != 150 {
			t.Errorf("after %v: width %v, want 150", v, l.W)
		}
	}
}

func TestSplitPaneLogsTheEnd(t *testing.T) {
	out := logs(t)
	tt, _ := open(t, ui.NewSignal[float32](100), 400, 200)
	tt.Press(at(104, 100), 0)
	tt.MoveTo(at(130, 100))
	tt.MoveTo(at(154, 100))
	tt.Release(at(154, 100))
	tt.Frame()
	if got := out.String(); got != resized(150) {
		t.Errorf("log %q", got)
	}
}
