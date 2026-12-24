package kit

import (
	"bytes"
	"image"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func near(img *image.RGBA, x, y int, want s.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) bool { return a-b < 4 || b-a < 4 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}

func lum(r, g, b uint8) int { return int(r)*2126 + int(g)*7152 + int(b)*722 }

func TestOnClickPlaysOnce(t *testing.T) {
	n := 0
	before := uitest.Baseline()
	tt := uitest.Open(t, func() { OnClick(ui.Button("Go"), sound.Tap, func() { n++ }) }, 200, 100)
	uitest.Cues(t, before)
	uitest.Click(t, tt, "Go")
	if n != 1 {
		t.Errorf("clicks %d, want 1", n)
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestOnChangePlaysOnce(t *testing.T) {
	n, on := 0, ui.NewSignal(false)
	before := uitest.Baseline()
	tt := uitest.Open(t, func() {
		OnChange(ui.Checkbox(on, "Box"), sound.Toggle).OnChange(func() { n++ })
	}, 200, 100)
	uitest.Click(t, tt, "Box")
	if !on.Peek() || n != 1 {
		t.Errorf("on %v, changes %d", on.Peek(), n)
	}
	on.Set(false)
	tt.Frame()
	uitest.Cues(t, before, sound.Toggle)
}

func TestCardSurface(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Size(140, 140), s.Padding(20), s.Background(s.Palette.Background)).Children(func() {
			Card().Style(s.Size(100, 100))
		})
	}, 140, 140)
	th, img := ui.LightTheme(), tt.Image()
	if !near(img, 70, 70, th.Background) {
		t.Error("card face is not Background")
	}
	if !near(img, 20, 70, th.Border) {
		t.Error("card edge is not Border")
	}
	p, q := img.RGBAAt(70, 120), img.RGBAAt(70, 135)
	if lum(p.R, p.G, p.B) >= lum(q.R, q.G, q.B) {
		t.Error("card casts no shadow")
	}
}

func TestMutedColor(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Grow(1), s.Background(s.Palette.Background)).Children(func() { Muted("Note") })
	}, 200, 100)
	th := ui.LightTheme()
	r, img := uitest.Find(t, tt, "Note"), tt.Image()
	floor, inked := lum(th.TextMuted.R, th.TextMuted.G, th.TextMuted.B), false
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			if l := lum(p.R, p.G, p.B); l < floor-40000 {
				t.Fatalf("pixel at %d,%d darker than TextMuted", x, y)
			}
			inked = inked || !near(img, x, y, th.Background)
		}
	}
	if !inked {
		t.Error("Note drew nothing")
	}
}

func TestNumeric(t *testing.T) {
	text := ui.NewSignal("12")
	tt := uitest.Open(t, func() { Numeric(text) }, 200, 100)
	text.Set("13")
	tt.Frame()
	uitest.Settles(t, tt, "digit change")
	if !tt.HasExactText("13") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestLog(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })
	Log("button", "click", "count", 2)
	if text := buf.String(); !strings.Contains(text, `msg="crychic: button click" count=2`) {
		t.Errorf("log = %q", text)
	}
}

func TestShade(t *testing.T) {
	if c := Shade(0.5); c.R != 0 || c.G != 0 || c.B != 0 || c.A != 128 {
		t.Errorf("Shade(0.5) = %+v", c)
	}
}

func TestInsideClipsToRoundedBox(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Margin(20, 0, 0, 20), s.Size(100, 60)).Draw(Inside(12, func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X - 20, Y: r.Y - 20, W: r.W + 40, H: r.H + 40}, p.Theme().Danger, 0)
		}))
	}, 200, 120)
	th, img := ui.LightTheme(), tt.Image()
	is := func(x, y int, k s.Color) bool { p := img.RGBAAt(x, y); return p.R == k.R && p.G == k.G && p.B == k.B }
	if !is(70, 50, th.Danger) || !is(10, 50, th.Background) || !is(20, 20, th.Background) || !is(150, 50, th.Background) {
		t.Errorf("center %v, left %v, corner %v, right %v", img.RGBAAt(70, 50), img.RGBAAt(10, 50), img.RGBAAt(20, 20), img.RGBAAt(150, 50))
	}
}

func TestMetricsFollowAnotherSpacing(t *testing.T) {
	var c *ui.Context
	var inset, big, card, chip, page ui.Element
	var corner func() float32
	key := ui.NewSignal(1)
	tt := uitest.Open(t, func() {
		c = ui.Current()
		card = Card().Style(s.Width(300)).Children(func() {
			CardHead("file", "Invoices", func() { chip = Chip("3 new", s.Palette.Accent) })
			big = ui.Text("Body").Style(s.FontSize(Rem(2)))
		})
		Slide(key.Get, func(int) { page = ui.Text("Page") })
		corner = Radius(1.5)
		inset = ui.Box().Style(s.Position(s.Absolute), s.Left(Space(3)), s.Top(200), s.Size(60, 60),
			s.Radius(Radius(1)), s.Background(s.Palette.Accent))
	}, 400, 300)
	accent := ui.LightTheme().Accent
	for _, k := range []struct {
		spacing, font, radius            float32
		inset, title, chip, slide, below float32
		square                           bool
	}{{4, 14, 0, 12, 1 + 12 + 14 + 8, 8, 32, 0, true}, {6, 28, 30, 18, 1 + 18 + 14 + 12, 12, 48, 32, false}} {
		th := *ui.LightTheme()
		th.Spacing, th.FontSize, th.Radius = k.spacing, k.font, k.radius
		c.SetTheme(&th)
		tt.Advance(time.Second)
		if x := inset.Bounds().X; x != k.inset {
			t.Errorf("spacing %v: Space(3) is %v, want %v", k.spacing, x, k.inset)
		}
		if square := near(tt.Image(), int(k.inset)+1, 201, accent); square != k.square {
			t.Errorf("radius %v: corner filled %v", k.radius, square)
		}
		if r := ui.Untrack(corner); r != 1.5*k.radius {
			t.Errorf("radius %v: Radius(1.5) is %v", k.radius, r)
		}
		if square := !near(tt.Image(), 0, 0, ui.LightTheme().Background); square != k.square {
			t.Errorf("radius %v: card corner filled %v", k.radius, square)
		}
		if h := big.Bounds().H; h < 2*k.font || h > 4*k.font {
			t.Errorf("font size %v: Rem(2) text is %v high", k.font, h)
		}
		if x := uitest.Find(t, tt, "Invoices").X - card.Bounds().X; x != k.title {
			t.Errorf("spacing %v: title at %v, want %v", k.spacing, x, k.title)
		}
		if x := uitest.Find(t, tt, "3 new").X - chip.Bounds().X; x != k.chip {
			t.Errorf("spacing %v: chip text at %v, want %v", k.spacing, x, k.chip)
		}
		key.Set(key.Peek() + 1)
		tt.Frame()
		if x := page.Bounds().X; x <= k.below || x > k.slide {
			t.Errorf("spacing %v: page enters from %v, want just under %v", k.spacing, x, k.slide)
		}
		uitest.Settles(t, tt, "slide")
	}
}
