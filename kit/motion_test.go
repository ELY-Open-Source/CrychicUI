package kit

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// faint reports whether the pixel is nearer Background than Accent.
func faint(tt *ui.Tester, x, y int) bool {
	th, p := ui.LightTheme(), tt.Image().RGBAAt(x, y)
	return 2*lum(p.R, p.G, p.B) > lum(th.Background.R, th.Background.G, th.Background.B)+lum(th.Accent.R, th.Accent.G, th.Accent.B)
}

// posed poses an accent box at (50,50).
func posed(pose func(ui.Element) ui.Element) func() {
	return func() {
		ui.Box().Style(s.Size(200, 200), s.Padding(50), s.Background(s.Palette.Background)).Children(func() {
			pose(ui.Box().Style(s.Size(100, 100), s.Background(s.Palette.Accent)))
		})
	}
}

func TestPressShrinks(t *testing.T) {
	bg, fill := ui.LightTheme().Background, ui.LightTheme().Accent
	tt := uitest.Open(t, posed(func(e ui.Element) ui.Element { return Press(e).OnClick(func() {}) }), 200, 200)
	if !near(tt.Image(), 50, 50, fill) {
		t.Fatal("corner not filled at rest")
	}
	tt.Press(ui.Point{X: 100, Y: 100}, 0)
	uitest.Settles(t, tt, "press")
	if !near(tt.Image(), 50, 50, bg) {
		t.Error("corner still filled while pressed")
	}
	tt.Release(ui.Point{X: 100, Y: 100})
	uitest.Settles(t, tt, "release")
	if !near(tt.Image(), 50, 50, fill) {
		t.Error("corner not refilled after release")
	}
}

func TestLiftRaises(t *testing.T) {
	bg, fill := ui.LightTheme().Background, ui.LightTheme().Accent
	for name, pose := range map[string]func(ui.Element) ui.Element{
		"Lift": Lift, "Press of Lift": func(e ui.Element) ui.Element { return Press(Lift(e)) }} {
		tt := uitest.Open(t, posed(pose), 200, 200)
		if !near(tt.Image(), 100, 149, fill) || !near(tt.Image(), 100, 48, bg) {
			t.Fatalf("%s: box not at rest", name)
		}
		tt.MoveTo(ui.Point{X: 100, Y: 100})
		uitest.Settles(t, tt, name)
		if !near(tt.Image(), 100, 149, bg) || !near(tt.Image(), 100, 48, fill) {
			t.Errorf("%s: box not lifted 2 DIP on hover", name)
		}
	}
}

func TestTransitionsEnterAndExit(t *testing.T) {
	bg, fill, ran := ui.LightTheme().Background, ui.LightTheme().Accent, 0
	for name, look := range map[string]s.Attr{"Enter": Enter, "Pop": Pop} {
		t.Run(name, func(t *testing.T) {
			ran++
			show := ui.NewSignal(false)
			tt := uitest.Open(t, func() {
				ui.Column().Style(s.Size(100, 100), s.Background(s.Palette.Background)).Children(func() {
					ui.Show(show, func() { ui.Box().Style(s.Size(100, 100), s.Background(s.Palette.Accent), look) })
				})
			}, 100, 100)
			show.Set(true)
			tt.Frame()
			if !faint(tt, 2, 2) {
				t.Fatal("entry did not start hidden")
			}
			uitest.Settles(t, tt, "entry")
			if !near(tt.Image(), 2, 2, fill) {
				t.Fatal("entry did not settle")
			}
			show.Set(false)
			tt.Frame()
			uitest.Settles(t, tt, "exit")
			if !near(tt.Image(), 2, 2, bg) {
				t.Error("exit did not settle")
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestTransitionsNeedACase(t *testing.T) {
	for _, tc := range []struct {
		pick, want string
		fails      bool
	}{
		{"^Pop$", "--- PASS: TestTransitionsEnterAndExit/Pop", false},
		{"^no_such_case$", "ran no case", true},
	} {
		out, err := exec.Command(os.Args[0], "-test.v", "-test.run=^TestTransitionsEnterAndExit$/"+tc.pick).CombinedOutput()
		if (err != nil) != tc.fails || !strings.Contains(string(out), tc.want) {
			t.Errorf("-run %s: %v, want %q in:\n%s", tc.pick, err, tc.want, out)
		}
	}
}

func TestEnterGlidesAsItsPlaceChanges(t *testing.T) {
	for name, look := range map[string]s.Attr{"Enter": Enter, "Pop": Pop} {
		above, wide := ui.NewSignal(false), ui.NewSignal(false)
		var e ui.Element
		tt := uitest.Open(t, func() {
			ui.Column().Style(s.Align(s.Start)).Children(func() {
				ui.Show(above, func() { ui.Box().Style(s.Size(10, 40)) })
				e = ui.Box().Style(look, s.Height(10), s.Width(func() float32 {
					if wide.Get() {
						return 90
					}
					return 30
				}))
			})
		}, 100, 100)
		above.Set(true)
		wide.Set(true)
		tt.Advance(60 * time.Millisecond)
		if r := e.Bounds(); r.Y <= 0 || r.Y >= 40 || r.W <= 30 || r.W >= 90 {
			t.Errorf("%s: at %v on the way", name, r)
		}
		uitest.Settles(t, tt, name)
		if r := e.Bounds(); r.Y != 40 || r.W != 90 {
			t.Errorf("%s: rests at %v", name, r)
		}
	}
}

func TestArriveFadesIn(t *testing.T) {
	bg, fill := ui.LightTheme().Background, ui.LightTheme().Accent
	for _, delay := range []time.Duration{0, 200 * time.Millisecond} {
		tt := uitest.Open(t, func() {
			ui.Column().Style(s.Size(100, 100), s.Background(s.Palette.Background)).Children(func() {
				Arrive(ui.Box().Style(s.Size(100, 100), s.Background(s.Palette.Accent)), From{Fade: 1}, delay)
			})
		}, 100, 100)
		if !faint(tt, 50, 50) || delay > 0 && !near(tt.Image(), 50, 50, bg) {
			t.Fatalf("delay %v: box shown before it arrived", delay)
		}
		tt.Advance(delay + 60*time.Millisecond)
		if near(tt.Image(), 50, 50, bg) || near(tt.Image(), 50, 50, fill) {
			t.Errorf("delay %v: box not mid-fade", delay)
		}
		uitest.Settles(t, tt, "arrival")
		if !near(tt.Image(), 50, 50, fill) {
			t.Errorf("delay %v: box did not settle", delay)
		}
	}
}

func TestArriveMovesToRest(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		var e ui.Element
		tt := uitest.Open(t, posed(func(b ui.Element) ui.Element {
			e = Arrive(Press(b), From{X: -20, Y: 10, Scale: 0.5, Fade: 0.5}, 40*time.Millisecond)
			return e
		}), 200, 200)
		if r := e.Bounds(); r != (ui.Rect{X: 55, Y: 85, W: 50, H: 50}) {
			t.Errorf("starts at %v", r)
		}
		tt.SetReduceMotion(reduce)
		tt.Advance(100 * time.Millisecond)
		if r := e.Bounds(); (r == ui.Rect{X: 50, Y: 50, W: 100, H: 100}) != reduce {
			t.Errorf("less motion %v: on the way at %v", reduce, r)
		}
		if near(tt.Image(), 100, 100, ui.LightTheme().Accent) {
			t.Errorf("less motion %v: not mid-fade", reduce)
		}
		uitest.Settles(t, tt, "arrival")
		if r := e.Bounds(); r != (ui.Rect{X: 50, Y: 50, W: 100, H: 100}) {
			t.Errorf("rests at %v", r)
		}
	}
}

// pages holds a box: odd pages high, even low.
func pages(key *ui.Signal[int]) func() {
	return func() {
		Slide(key.Get, func(k int) {
			ui.Box().Style(s.Size(80, 20), s.Margin(float32(1-k%2)*40, 60, float32(k%2)*40, 60), s.Background(s.Palette.Accent))
			ui.Text(fmt.Sprint("page ", k))
		})
	}
}

// edge is where page k's box starts, or -1.
func edge(tt *ui.Tester, k int) int {
	img := tt.Image()
	for x := range img.Bounds().Dx() {
		if !near(img, x, (1-k%2)*40+10, ui.LightTheme().Background) {
			return x
		}
	}
	return -1
}

func TestSlideMovesTowardTheNewKey(t *testing.T) {
	key := ui.NewSignal(1)
	tt := uitest.Open(t, pages(key), 200, 100)
	uitest.Rests(t, tt, "first page")
	if x := edge(tt, 1); x != 60 {
		t.Fatalf("page 1 rests at %d, want 60", x)
	}
	for _, k := range []struct{ from, to, side int }{{1, 2, 1}, {2, 1, -1}, {1, 4, 1}, {4, 3, -1}} {
		key.Set(k.to)
		tt.Advance(40 * time.Millisecond)
		in, out := edge(tt, k.to), edge(tt, k.from)
		if in < 0 || out < 0 || (in-60)*k.side <= 0 || (out-60)*k.side >= 0 {
			t.Errorf("%d to %d: the new page is at %d, the old at %d", k.from, k.to, in, out)
		}
		uitest.Settles(t, tt, "slide")
		if in, out := edge(tt, k.to), edge(tt, k.from); in != 60 || out != -1 || tt.HasText(fmt.Sprint("page ", k.from)) {
			t.Errorf("%d to %d: rests at %d, the old page at %d, texts %q", k.from, k.to, in, out, tt.Texts())
		}
	}
}

func TestSlideMirrorsRightToLeft(t *testing.T) {
	for _, window := range []bool{true, false} {
		key := ui.NewSignal(1)
		tt := uitest.Open(t, func() {
			box := ui.Box().Style(s.Width(200))
			if !window {
				box.Direction(ui.RightToLeft)
			}
			box.Children(pages(key))
		}, 200, 100)
		if window {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.Advance(time.Second)
		key.Set(2)
		tt.Advance(40 * time.Millisecond)
		in, out := edge(tt, 2), edge(tt, 1)
		uitest.Settles(t, tt, "slide")
		if rest := edge(tt, 2); in < 0 || in >= rest || out <= rest {
			t.Errorf("window %v: page 2 enters at %d as page 1 leaves at %d, rest %d", window, in, out, rest)
		}
	}
}

func TestRestingKeepsItsOwnPlace(t *testing.T) {
	var log []bool
	var e ui.Element
	tt := uitest.Open(t, func() {
		e = ui.Box().Style(s.Size(40, 40))
		ui.Watch(Resting(e, nil, ui.DraggableOptions{}).Get, func(on, _ bool) { log = append(log, on) })
	}, 300, 200)
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	for i := 1; i <= 5; i++ {
		tt.MoveTo(ui.Point{X: 20 + float32(i)*10, Y: 20})
	}
	if !slices.Equal(log, []bool{true, false}) {
		t.Errorf("%v while held", log)
	}
	tt.Release(ui.Point{X: 70, Y: 20})
	tt.Advance(2 * time.Second)
	if x := e.Bounds().X; !slices.Equal(log, []bool{true, false, true}) || x < 50 {
		t.Errorf("%v once still, at %v", log, x)
	}
}

func TestRestingAfterRelease(t *testing.T) {
	home := func(ui.Point) ui.Point { return ui.Point{} }
	for _, k := range []struct {
		name   string
		snap   func(ui.Point) ui.Point
		reduce bool
	}{{"back", home, false}, {"where let go", nil, false}, {"less motion", home, true}} {
		var log []bool
		settles, at := 0, ui.NewSignal(ui.Point{})
		tt := uitest.Open(t, func() {
			still := Resting(ui.Box().Style(s.Size(40, 40)), at, ui.DraggableOptions{Snap: k.snap, OnSettle: func(ui.Point) { settles++ }})
			ui.Watch(still.Get, func(on, _ bool) { log = append(log, on) })
		}, 300, 200)
		tt.SetReduceMotion(k.reduce)
		if !slices.Equal(log, []bool{true}) {
			t.Fatalf("%s: %v before any drag, want resting", k.name, log)
		}
		tt.Press(ui.Point{X: 20, Y: 20}, 0)
		for i := 1; i <= 5; i++ {
			tt.MoveTo(ui.Point{X: 20 + float32(i)*10, Y: 20})
		}
		if !slices.Equal(log, []bool{true, false}) {
			t.Errorf("%s: %v while held", k.name, log)
		}
		tt.Release(ui.Point{X: 70, Y: 20})
		if k.snap != nil && !k.reduce && !slices.Equal(log, []bool{true, false}) {
			t.Errorf("%s: %v while springing", k.name, log)
		}
		tt.Advance(2 * time.Second)
		if !slices.Equal(log, []bool{true, false, true}) || settles != 1 {
			t.Errorf("%s: %v once still, settled %d times", k.name, log, settles)
		}
		if k.reduce {
			continue
		}
		at.Set(ui.Point{X: 90})
		tt.Frame()
		if log[len(log)-1] {
			t.Errorf("%s: resting while sent elsewhere", k.name)
		}
		tt.Advance(2 * time.Second)
		if !log[len(log)-1] {
			t.Errorf("%s: not resting where it was sent", k.name)
		}
	}
}
