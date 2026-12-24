package gallery

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCounter(t *testing.T) {
	var logs []string
	var n *ui.Signal[int]
	tt := uitest.Open(t, func() { n = counter("rows", 1, func(l string) { logs = append(logs, l) }) }, 300, 100)
	uitest.Click(t, tt, "Add")
	uitest.Click(t, tt, "Remove")
	uitest.Click(t, tt, "Remove")
	uitest.Click(t, tt, "Remove") // disabled at zero
	if want := []string{"rows: 2", "rows: 1", "rows: 0"}; !slices.Equal(logs, want) || n.Peek() != 0 {
		t.Errorf("logs %q, count %d, want %q", logs, n.Peek(), want)
	}
	n.Set(1)
	tt.Frame()
	uitest.Click(t, tt, "Remove")
	if n.Peek() != 0 {
		t.Error("Remove stayed off after the count grew")
	}
}

func TestTrigger(t *testing.T) {
	var logs []string
	tt := uitest.Open(t, func() {
		trigger(func(l string) { logs = append(logs, l) }, "Ring", func(run *ui.Signal[uint64]) { ui.Textf("rang %d", run) })
	}, 300, 100)
	uitest.Click(t, tt, "Ring")
	uitest.Click(t, tt, "Ring")
	if want := []string{"run 1", "run 2"}; !slices.Equal(logs, want) || !tt.HasText("rang 2") {
		t.Errorf("logs %q, texts %q", logs, tt.Texts())
	}
}

func TestHover(t *testing.T) {
	var logs []string
	hovered := 0
	tt := uitest.Open(t, func() {
		hover(func(l string) { logs = append(logs, l) }, "in", "out", func() {
			// The content's own OnHover must keep working.
			ui.Box().Style(s.Size(50, 50)).OnHover(func(bool) { hovered++ })
		}).Style(s.Width(50))
	}, 300, 100)
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.MoveTo(ui.Point{X: 30, Y: 30})
	tt.MoveTo(ui.Point{X: 200, Y: 80})
	if want := []string{"in", "out"}; !slices.Equal(logs, want) || hovered != 2 {
		t.Errorf("logs %q, the content heard %d", logs, hovered)
	}
}

func TestTile(t *testing.T) {
	name := ui.NewSignal("Files")
	tt := uitest.Open(t, func() { ui.Column().Style(s.Width(100)).Children(func() { tile(name, 60) }) }, 300, 100)
	name.Set("Editor")
	tt.Frame()
	if r := uitest.Find(t, tt, "Editor"); r.X != 8 || r.Y != 8 {
		t.Errorf("label at %v, want 8 DIP in", r)
	}
	want := ui.LightTheme().Surface
	if p := tt.Image().RGBAAt(50, 58); p.R != want.R || p.G != want.G || p.B != want.B {
		t.Errorf("tile is %v near its foot, want %v", p, want)
	}
	if p := tt.Image().RGBAAt(50, 62); p.R == want.R && p.G == want.G && p.B == want.B {
		t.Error("tile is higher than 60")
	}
}

func TestPhotos(t *testing.T) {
	if n := len(photos()); n != 3 {
		t.Errorf("%d photos, want 3", n)
	}
	if n := len(productShots()); n != 8 {
		t.Errorf("%d product shots, want 8", n)
	}
}
