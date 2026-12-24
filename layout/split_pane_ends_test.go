package layout

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	tick   = "tick"
	silent = "silent"
	// Accepted: MyGo 1.0 tells no moves of a press.
	lost = "silent, v0.8.3 ticked"
	// Accepted: MyGo 1.0 tells no cancel outside.
	extra = "tick, v0.8.3 was silent"
)

// ends states how each press on the divider ends.
var ends = []struct {
	move, end string
	// size is what a drag that changes it leaves.
	size          float32
	changed, held string
}{
	{"none", "inside", 130, tick, tick},
	{"none", "outside", 40, tick, tick},
	{"none", "press point", 100, silent, silent},
	{"none", "cancel", 100, silent, silent},
	{"inside", "inside", 130, tick, tick},
	{"inside", "outside", 40, tick, tick},
	{"inside", "press point", 100, tick, lost},
	{"inside", "cancel", 130, silent, silent},
	{"outside", "inside", 130, tick, tick},
	{"outside", "outside", 40, tick, tick},
	{"outside", "press point", 100, tick, tick},
	{"outside", "cancel", 40, extra, extra},
	{"out and back", "inside", 130, tick, tick},
	{"out and back", "outside", 40, tick, tick},
	{"out and back", "press point", 100, tick, tick},
	{"out and back", "cancel", 120, silent, silent},
}

// drags go to another size or to none.
var drags = []struct {
	name                  string
	size                  float32
	changes               bool
	inside, outside, back ui.Point
}{
	{"to another size", 100, true, at(134, 100), at(-50, 100), at(124, 100)},
	{"at its limit", 40, false, at(20, 100), at(-50, 100), at(30, 100)},
	{"along the divider", 100, false, at(104, 140), at(104, 280), at(104, 150)},
}

func TestSplitPaneEndOfEachPress(t *testing.T) {
	ran := 0
	for _, press := range []struct {
		name   string
		off    float32
		button int
	}{{"divider", 4, 0}, {"divider, second button", 4, 1}, {"divider, middle button", 4, 2}, {"beside it", 10, 0}, {"beside it, middle button", 10, 2}} {
		for _, d := range drags {
			for _, e := range ends {
				size, cue := d.size, e.held
				if d.changes {
					size, cue = e.size, e.changed
				}
				if press.off != 4 || press.button != 0 {
					size, cue = d.size, silent
				}
				t.Run(press.name+"/"+d.name+"/"+e.move+"/"+e.end, func(t *testing.T) {
					ran++
					from, want := at(d.size+press.off, 100), ""
					if cue == tick || cue == extra {
						want = resized(size)
					}
					out, width := logs(t), ui.NewSignal(d.size)
					tt := uitest.Open(t, func() {
						ui.Box().Style(s.Size(400, 200)).Children(func() { SplitPane(width, area("Left"), func() { ui.Button("Right").Style(filled) }) })
					}, 400, 300)
					// The second press starts from what the first left.
					for i := range 2 {
						width.Set(d.size)
						tt.Frame()
						out.Reset()
						tt.PressButton(from, press.button, 1)
						for _, p := range map[string][]ui.Point{"none": nil, "inside": {d.inside}, "outside": {d.outside}, "out and back": {d.outside, d.back}}[e.move] {
							tt.MoveTo(p)
						}
						if out.Len() != 0 {
							t.Errorf("press %d: logged %q before its end", i, out)
						}
						if e.end == "cancel" {
							tt.CancelPress()
						} else {
							tt.ReleaseButton(map[string]ui.Point{"inside": d.inside, "outside": d.outside, "press point": from}[e.end], press.button)
						}
						tt.Frame()
						if out.String() != want || width.Peek() != size {
							t.Errorf("press %d: size %v, logged %q, want %v, %s: %q", i, width.Peek(), out, size, cue, want)
						}
						// Later paints tell no end again.
						tt.MoveTo(at(300, 100))
						tt.MoveTo(at(300, 280))
						tt.Frame()
						if out.String() != want {
							t.Errorf("press %d: logged %q later, want %q", i, out, want)
						}
					}
				})
			}
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// Accepted: MyGo 1.0 shows these as a release outside.
func TestSplitPaneCoveredOrMovedInAPress(t *testing.T) {
	for _, how := range []string{"button", "dialog", "push"} {
		for _, size := range []float32{40, 100} {
			on, out := ui.NewSignal(false), logs(t)
			tt := uitest.Open(t, func() {
				ui.Box().Style(s.NoShrink(true), s.Height(func() float32 {
					if how == "push" && on.Get() {
						return 150
					}
					return 0
				}))
				ui.Box().Style(s.Size(400, 200), s.NoShrink(true)).Children(func() {
					SplitPane(ui.NewSignal(size), area("Left"), area("Right"))
				})
				switch how {
				case "button":
					ui.Show(on, func() { ui.Button("Cover").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(400, 200)) })
				case "dialog":
					ui.Dialog(on, func(ui.Element) { ui.Text("Cover") })
				}
			}, 400, 500)
			tt.Press(at(size+4, 50), 0)
			on.Set(true)
			tt.Frame()
			if y := uitest.Find(t, tt, "Left").Y; how == "push" && y != 150 {
				t.Errorf("pane at %v, want 150", y)
			} else if how != "push" {
				uitest.Find(t, tt, "Cover")
			}
			if out.Len() != 0 {
				t.Errorf("%s, size %v: logged %q before the end", how, size, out)
			}
			tt.Release(at(size+4, 50))
			for range 3 {
				tt.Frame()
			}
			if want := resized(size); out.String() != want {
				t.Errorf("%s, size %v: logged %q, want %s: %q", how, size, out, extra, want)
			}
		}
	}
}

func TestSplitPaneDragInOneTurn(t *testing.T) {
	for _, tc := range []struct {
		name     string
		size     float32
		from, to ui.Point
		at       float32
		ticks    int
	}{
		{"past its limit", 40, at(44, 100), at(20, 100), 40, 1},
		{"out of the pane", 40, at(44, 100), at(-50, 100), 40, 1},
		{"to another size", 100, at(104, 100), at(134, 100), 130, 1},
		{"no move", 40, at(44, 100), at(44, 100), 40, 0},
		{"beside the divider", 40, at(54, 100), at(20, 100), 40, 0},
	} {
		out, size := logs(t), ui.NewSignal(tc.size)
		tt, _ := open(t, size, 400, 200)
		for i := range 2 {
			size.Set(tc.size)
			tt.Frame()
			tt.Drag(tc.from, tc.to)
			tt.Frame()
			if want := strings.Repeat(resized(tc.at), tc.ticks*(i+1)); out.String() != want {
				t.Errorf("%s: logged %q, want %q", tc.name, out, want)
			}
		}
	}
}

// Accepted: nothing public tells that a popover took a press.
func TestSplitPanePressThatClosesAPopover(t *testing.T) {
	for _, tc := range []struct {
		name string
		drag func(tt *ui.Tester)
		want string
	}{
		{"frames between", func(tt *ui.Tester) {
			tt.Press(at(44, 100), 0)
			tt.MoveTo(at(20, 100))
			tt.Release(at(20, 100))
		}, ""},
		{"one turn", func(tt *ui.Tester) { tt.Drag(at(44, 100), at(20, 100)) }, resized(40)},
	} {
		on, out := ui.NewSignal(true), logs(t)
		tt := uitest.Open(t, func() {
			ui.Box().Style(s.Size(400, 200)).Children(func() { SplitPane(ui.NewSignal[float32](40), area("Left"), area("Right")) })
			ui.Popover(ui.Button("Info"), on, func(ui.Element) { ui.Text("Hello") }, ui.Placement{SwallowOutside: true})
		}, 400, 500)
		uitest.Find(t, tt, "Hello")
		tc.drag(tt)
		tt.Frame()
		if on.Peek() || out.String() != tc.want {
			t.Errorf("%s: open %v, logged %q, want closed and %q", tc.name, on.Peek(), out, tc.want)
		}
	}
}

func TestSplitPaneFingerInOneTurn(t *testing.T) {
	out := logs(t)
	var tt *ui.Tester
	tt = uitest.Open(t, func() {
		ui.Column().Style(filled, s.Overflow(s.Scroll)).Children(func() {
			ui.Box().Style(s.Size(400, 200), s.NoShrink(true)).OnPressInside(func() { tt.FingerUp(at(44, 60)) }).
				Children(func() { SplitPane(ui.NewSignal[float32](40), area("Left"), area("Right")) })
			ui.Box().Style(s.Size(400, 600), s.NoShrink(true))
		})
	}, 400, 200)
	tt.FingerDown(at(44, 100))
	tt.Frame()
	if out.Len() != 0 {
		t.Errorf("logged %q", out)
	}
}

func TestSplitPanePressAfterADrag(t *testing.T) {
	for _, end := range []ui.Point{at(20, 100), at(-50, 100)} {
		for _, next := range []struct {
			from   ui.Point
			button int
		}{{at(50, 100), 0}, {at(44, 100), 2}} {
			out := logs(t)
			tt, _ := open(t, ui.NewSignal[float32](40), 400, 200)
			tt.Press(at(44, 100), 0)
			tt.Release(end)
			tt.Frame()
			tt.PressButton(next.from, next.button, 1)
			tt.ReleaseButton(at(20, 100), next.button)
			tt.Frame()
			if want := resized(40); out.String() != want {
				t.Errorf("released at %v, then button %d at %v: logged %q, want %q", end, next.button, next.from, out, want)
			}
		}
	}
}

func TestSplitPaneShownAfterItsPress(t *testing.T) {
	size, hidden, out := ui.NewSignal[float32](40), ui.NewSignal(false), logs(t)
	tt := uitest.Open(t, func() { SplitPane(size, area("Left"), area("Right")).Hidden(hidden) }, 400, 200)
	tt.Press(at(44, 100), 0)
	hidden.Set(true)
	tt.Frame()
	tt.Release(at(-50, 100))
	tt.Frame()
	if out.Len() != 0 {
		t.Errorf("hidden: logged %q", out)
	}
	hidden.Set(false)
	tt.Frame()
	for range 3 {
		tt.Frame()
		if want := resized(40); out.String() != want {
			t.Errorf("shown again: logged %q, want %q once", out, want)
		}
	}
}

func TestSplitPaneLeavesInAPress(t *testing.T) {
	for _, to := range []ui.Point{at(44, 100), at(74, 100)} {
		shown, out := ui.NewSignal(true), logs(t)
		tt := uitest.Open(t, func() {
			ui.Show(shown, func() {
				ui.Box().Style(filled, s.Exit(s.Opacity(0)), ui.Animate(&ui.Transition{Animation: ui.Smooth, Opacity: true})).
					Children(func() { SplitPane(ui.NewSignal[float32](40), area("Left"), area("Right")) })
			})
		}, 400, 200)
		tt.Press(at(44, 100), 0)
		tt.MoveTo(to)
		shown.Set(false)
		tt.Frame()
		if !tt.Animating() {
			t.Error("leaves without its exit")
		}
		tt.Release(to)
		tt.Advance(time.Second)
		if out.Len() != 0 {
			t.Errorf("to %v: logged %q", to, out)
		}
	}
}

// v0.8.3 agrees but for the last row, silent there.
func TestSplitPaneSecondButtonInADrag(t *testing.T) {
	for _, tc := range []struct {
		name  string
		size  float32
		to    ui.Point
		at    float32
		ticks int
	}{{"no move", 40, at(44, 100), 40, 0}, {"past its limit", 40, at(20, 100), 40, 1}, {"to another size", 100, at(134, 100), 130, 1}} {
		out, want := logs(t), strings.Repeat(resized(tc.at), tc.ticks)
		tt, _ := open(t, ui.NewSignal(tc.size), 400, 200)
		tt.Press(at(tc.size+4, 100), 0)
		tt.MoveTo(tc.to)
		tt.PressButton(tc.to, 2, 1)
		tt.ReleaseButton(tc.to, 2)
		tt.Release(tc.to)
		tt.Frame()
		if out.String() != want {
			t.Errorf("%s: logged %q, want %q", tc.name, out, want)
		}
	}
}

func TestSplitPaneFingerEndsOutside(t *testing.T) {
	for _, tc := range []struct {
		name  string
		moves []ui.Point
		want  string
	}{
		{"moved out", []ui.Point{at(20, 100), at(-50, 100)}, resized(40)},
		// A scroll that takes the finger looks the same.
		{"no move before", nil, ""},
	} {
		out := logs(t)
		tt, _ := open(t, ui.NewSignal[float32](40), 400, 200)
		tt.FingerDown(at(44, 100))
		tt.Advance(200 * time.Millisecond)
		for _, p := range tc.moves {
			tt.FingerMove(p)
		}
		tt.FingerUp(at(-50, 100))
		tt.Frame()
		if out.String() != tc.want {
			t.Errorf("%s: logged %q, want %q", tc.name, out, tc.want)
		}
	}
}

func TestSplitPaneArrowAtTheLimitInADrag(t *testing.T) {
	out := logs(t)
	tt, _ := open(t, ui.NewSignal[float32](40), 400, 200)
	tt.Press(at(44, 100), 0)
	tt.KeyPress(0, ui.KeyLeft)
	tt.MoveTo(at(64, 100))
	tt.MoveTo(at(84, 100))
	if out.Len() != 0 {
		t.Errorf("logged %q before the end", out)
	}
	tt.Release(at(84, 100))
	tt.Frame()
	if want := resized(80); out.String() != want {
		t.Errorf("logged %q, want %q", out, want)
	}
}
