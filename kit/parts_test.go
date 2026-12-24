package kit

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCardHeadAndChip(t *testing.T) {
	name := ui.NewSignal("Invoices")
	tt := uitest.Open(t, func() {
		Card().Style(s.Width(300)).Children(func() {
			CardHead("file", name, func() { Chip("3 new", s.Palette.Accent) })
			CardHead("file", "Receipts", nil)
		})
	}, 400, 200)
	title, chip := uitest.Find(t, tt, "Invoices"), uitest.Find(t, tt, "3 new")
	if chip.X <= title.X || chip.Y > title.Y+title.H {
		t.Errorf("chip not trailing the title: %v %v", title, chip)
	}
	uitest.Find(t, tt, "Receipts")
	name.Set("Bills")
	tt.Frame()
	uitest.Find(t, tt, "Bills")
}

func TestChipFollowsItsTextAndInk(t *testing.T) {
	th, text, ink := ui.LightTheme(), ui.NewSignal("Low"), ui.NewSignal(s.Palette.Success)
	var chips [4]ui.Element
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Gap(10), s.Align(s.Start), s.Padding(10)).Children(func() {
			chips = [4]ui.Element{Chip("Low", s.Palette.Success), Chip(text, ink), Chip(text.Get, ink.Get),
				Chip(text, ui.NewMemo(ink.Get))}
		})
	}, 200, 200)
	face := func(e ui.Element) s.Color {
		r := e.Bounds()
		p := tt.Image().RGBAAt(int(r.X+5), int(r.Y+r.H/2))
		return s.RGB(p.R, p.G, p.B)
	}
	low := face(chips[0])
	if near(tt.Image(), int(chips[0].Bounds().X+5), int(chips[0].Bounds().Center().Y), th.Background) {
		t.Fatal("chip has no tint")
	}
	for i, e := range chips {
		if face(e) != low {
			t.Errorf("chip %d is %v, want %v", i, face(e), low)
		}
	}
	text.Set("High")
	ink.Set(s.Palette.Danger)
	tt.Frame()
	uitest.Settles(t, tt, "new chip text")
	want := face(chips[1])
	if want == low || face(chips[0]) != low {
		t.Errorf("tints %v and %v after the ink changed from %v", face(chips[0]), want, low)
	}
	for i, e := range chips[2:] {
		if face(e) != want {
			t.Errorf("chip %d is %v, want %v", i+2, face(e), want)
		}
	}
	if !tt.HasExactText("High") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestStaggerDelaysOnlyYoungLists(t *testing.T) {
	rows := ui.NewSignalFunc([]int{0, 1, 2}, nil)
	tt := uitest.Open(t, func() {
		arrive := Stagger()
		ui.Column().Style(s.Padding(10)).Children(func() {
			ui.For(rows, func(i int) int { return i }, func(int) {
				arrive(ui.Box().Style(s.Size(100, 20), s.Background(s.Palette.Accent)))
			})
		})
	}, 200, 200)
	tt.Advance(40 * time.Millisecond)
	first, third := tt.Image().RGBAAt(60, 20), tt.Image().RGBAAt(60, 60)
	if first == third {
		t.Error("rows arrive together while the list is young")
	}
	tt.Advance(2 * time.Second)
	// The first row of a build never waits: add several.
	rows.Set([]int{0, 1, 2, 3, 4, 5, 6})
	tt.Frame()
	if !tt.Animating() {
		t.Error("a late row does not arrive")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Error("a late row waits for a stagger delay")
	}
}

// below is how far e still is under its place.
func below(e ui.Element) float32 { return e.Bounds().Y - e.LayoutBounds().Y }

// staggered lists 10 DIP boxes, one for each key.
func staggered(keys *ui.Signal[[]int], rows map[int]ui.Element) func() {
	return func() {
		arrive := Stagger()
		ui.Column().Children(func() {
			ui.For(keys, func(k int) int { return k }, func(k int) { rows[k] = arrive(ui.Box().Style(s.Size(100, 10))) })
		})
	}
}

func TestStaggerCountsTheRowsOfOneBuild(t *testing.T) {
	keys, rows := ui.NewSignalFunc([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, nil), map[int]ui.Element{}
	var c *ui.Context
	view := staggered(keys, rows)
	tt := uitest.Open(t, func() { c = ui.Current(); view() }, 200, 300)
	const ms = time.Millisecond
	// leaves checks when each row of a build sets off.
	leaves := func(when string, from int, age time.Duration, delays ...time.Duration) {
		t.Helper()
		for at := 32 * ms; at < 400*ms; at += 40 * ms {
			tt.Advance(at - age - 16*ms) // and a frame of 16
			age = at
			for i, d := range delays {
				if left := below(rows[from+i]) < 4; left != (at > d) {
					t.Errorf("%s: row %d left %v by %v, its delay is %v", when, i, left, at, d)
				}
			}
			if at > delays[len(delays)-1] {
				return
			}
		}
	}
	// The tester's first frame comes 16 ms after the build.
	leaves("first build", 0, 16*ms, 0, 40*ms, 80*ms, 120*ms, 160*ms, 200*ms, 240*ms, 280*ms, 320*ms, 320*ms)
	keys.Set([]int{10, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	leaves("first row replaced", 10, 0, 0)
	keys.Set([]int{20, 21, 22, 3, 4, 5, 6, 7, 8, 9})
	leaves("three rows replaced", 20, 0, 0, 40*ms, 80*ms)
	for _, next := range [][]int{{30, 21, 22}, {30, 31, 22}, {30, 31, 32}} {
		c.Post(func() { keys.Set(append(next, 3, 4, 5, 6, 7, 8, 9)) })
	}
	leaves("builds posted together", 30, 0, 0, 40*ms, 80*ms)
	keys.Set([]int{40, 31, 32, 3, 4, 5, 6, 7, 8, 9})
	leaves("a build after them", 40, 0, 0)
	uitest.Settles(t, tt, "arrivals")
}

func TestStaggerRisesOneSpace(t *testing.T) {
	var c *ui.Context
	keys, rows := ui.NewSignalFunc([]int{0, 1}, nil), map[int]ui.Element{}
	view := staggered(keys, rows)
	tt := uitest.Open(t, func() { c = ui.Current(); view() }, 200, 100)
	// The first frame finds the first row on its way.
	if y := below(rows[1]); y != 4 {
		t.Errorf("starts %v below at spacing 4", y)
	}
	uitest.Settles(t, tt, "first rows")
	th := *ui.LightTheme()
	th.Spacing = 6
	c.SetTheme(&th)
	keys.Set([]int{0, 1, 2})
	if y := below(rows[2]); y != 6 {
		t.Errorf("starts %v below at spacing 6", y)
	}
	uitest.Settles(t, tt, "late row")
	if below(rows[1]) != 0 || below(rows[2]) != 0 {
		t.Errorf("rest %v and %v below", below(rows[1]), below(rows[2]))
	}
}

func TestMarkedFindsAndColorsTheMatch(t *testing.T) {
	for _, k := range []struct {
		text, q string
		lo, hi  int
	}{{"Straße", "SSE", -1, -1}, {"Élan vital", "éL", 0, 3}, {"README.md", "me", 4, 6}, {"README.md", "", 0, 0}} {
		if lo, hi := IndexFold(k.text, k.q); lo != k.lo || hi != k.hi {
			t.Errorf("IndexFold(%q, %q) = %d, %d, want %d, %d", k.text, k.q, lo, hi, k.lo, k.hi)
		}
	}
	inks := func(lo, hi int) int {
		tt := uitest.Open(t, func() { ui.Spans(Marked("README.md", lo, hi)) }, 200, 60)
		if !tt.HasExactText("README.md") {
			t.Errorf("texts %q", tt.Texts())
		}
		n, img := 0, tt.Image()
		for y := range 60 {
			for x := range 200 {
				if near(img, x, y, ui.LightTheme().Accent) {
					n++
				}
			}
		}
		return n
	}
	if some, none := inks(4, 6), inks(-1, -1); some == 0 || none != 0 {
		t.Errorf("%d accent pixels with a match, %d without", some, none)
	}
}
