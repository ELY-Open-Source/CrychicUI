package color

import (
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	red   = s.RGB(255, 0, 0)
	green = s.RGB(0, 255, 0)
	blue  = s.RGB(0, 0, 255)
	black = s.RGB(0, 0, 0)
	white = s.RGB(255, 255, 255)
)

// editor is a shown component, its color and edits heard.
type editor struct {
	*ui.Tester
	value *ui.Signal[s.Color]
	edits int
	// refuse puts the first color back at each edit.
	refuse bool
}

// edit shows view at rest around a color.
func edit(t *testing.T, start s.Color, view func(value *ui.Signal[s.Color]) ui.Element) *editor {
	t.Helper()
	e := &editor{value: ui.NewSignal(start)}
	e.Tester = uitest.Open(t, uitest.Padded(func() {
		view(e.value).OnChange(func() {
			e.edits++
			if e.refuse {
				e.value.Set(start)
			}
		})
	}), 600, 600)
	uitest.Rests(t, e.Tester, "arrival")
	return e
}

// holds checks the color and how many edits were heard.
func (e *editor) holds(t *testing.T, want s.Color, edits int) {
	t.Helper()
	if e.value.Peek() != want || e.edits != edits {
		t.Errorf("value %v after %d edits, want %v after %d", e.value.Peek(), e.edits, want, edits)
	}
}

// put sets the color as the app does, unheard.
func (e *editor) put(t *testing.T, v s.Color) {
	t.Helper()
	was := e.edits
	e.value.Set(v)
	e.Frame()
	uitest.Rests(t, e.Tester, "outside change")
	e.holds(t, v, was)
}

// retype replaces the focused field's text.
func (e *editor) retype(text string) {
	e.Command("selectAll")
	e.Type(text)
	e.Frame()
}

// field is what the input called name holds.
func (e *editor) field(t *testing.T, name string) string {
	t.Helper()
	a, ok := e.AccessByRole(ui.RoleTextField, name)
	if !ok {
		t.Fatalf("no field %q in %q", name, e.Texts())
	}
	return a.Value
}

func keys(tt *ui.Tester, times int, key ui.Key) {
	for range times {
		tt.Key(0, key)
	}
}

// ink is the color painted at x, y.
func ink(tt *ui.Tester, x, y float32) s.Color {
	p := tt.Image().RGBAAt(int(x), int(y))
	return s.RGB(p.R, p.G, p.B)
}

// within is the point at fx, fy of r's size.
func within(r ui.Rect, fx, fy float32) ui.Point { return ui.Point{X: r.X + r.W*fx, Y: r.Y + r.H*fy} }

// painted checks the color in the middle of name.
func painted(t *testing.T, tt *ui.Tester, name string, want s.Color) {
	t.Helper()
	at := uitest.Find(t, tt, name).Center()
	if got := ink(tt, at.X, at.Y); !close(got, want) {
		t.Errorf("%q shows %v, want %v", name, got, want)
	}
}

func tap(tt *ui.Tester, p ui.Point) {
	tt.Press(p, 0)
	tt.Release(p)
}

// close reports channels within one of each other.
func close(a, b s.Color) bool {
	d := func(x, y uint8) bool { return max(x, y)-min(x, y) <= 1 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && a.A == b.A
}

func TestColorMath(t *testing.T) {
	for _, c := range []s.Color{s.RGB(255, 0, 0), s.RGB(18, 52, 86), s.RGB(250, 200, 10), s.RGB(128, 128, 128), s.RGB(0, 0, 0)} {
		if h, sat, v := hsv(c); !close(fromHSV(h, sat, v, 255), c) {
			t.Errorf("hsv round trip of %v: %v", c, fromHSV(h, sat, v, 255))
		}
		if h, sat, l := hsl(c); !close(fromHSL(h, sat, l, 255), c) {
			t.Errorf("hsl round trip of %v: %v", c, fromHSL(h, sat, l, 255))
		}
		if l, ch, h := oklch(c); !inSRGB(l, ch, h) {
			t.Errorf("%v reads outside sRGB", c)
		}
	}
	if h, sat, l := hsl(s.RGB(0, 128, 255)); math.Abs(h-210) > 0.5 || math.Abs(sat-1) > 0.01 || math.Abs(l-0.5) > 0.01 {
		t.Errorf("hsl of #0080FF: %v %v %v", h, sat, l)
	}
	if l, ch, _ := oklch(s.RGB(255, 255, 255)); math.Abs(l-1) > 1e-3 || ch > 1e-3 {
		t.Errorf("oklch of white: %v %v", l, ch)
	}
	if l, ch, h := oklch(s.RGB(255, 0, 0)); math.Abs(l-0.628) > 0.002 || math.Abs(ch-0.2577) > 0.002 || math.Abs(h-29.23) > 0.2 {
		t.Errorf("oklch of red: %v %v %v", l, ch, h)
	}
	if inSRGB(0.7, 0.35, 150) {
		t.Error("oklch(0.7 0.35 150) reads inside sRGB")
	}
	if r := ratio(s.RGB(0, 0, 0), s.RGB(255, 255, 255)); math.Abs(r-21) > 1e-9 {
		t.Errorf("black on white: %v", r)
	}
	if r := ratio(s.RGB(118, 118, 118), s.RGB(255, 255, 255)); math.Abs(r-4.54) > 0.01 {
		t.Errorf("#767676 on white: %v", r)
	}
	if got := hexOf(s.RGBA(18, 52, 86, 0.5)); got != "#12345680" {
		t.Errorf("hexOf: %s", got)
	}
	for text, ok := range map[string]bool{"#123": true, "abcd": true, "#A1B2C3": true, "#a1b2c3d4": true, "#12": false, "#12345": false, "#zzz": false, "": false} {
		if _, got := parseHex(text); got != ok {
			t.Errorf("parseHex(%q) = %v", text, got)
		}
	}
	if g := seen(s.RGB(128, 128, 128), 0); !close(g, s.RGB(128, 128, 128)) {
		t.Errorf("protan gray: %v", g)
	}
	if r, d := seen(s.RGB(255, 0, 0), 0), seen(s.RGB(0, 160, 0), 0); r.R > r.G+40 || d.R < 40 {
		t.Errorf("protan red %v, green %v", r, d)
	}
}
