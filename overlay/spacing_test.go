package overlay

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestAnotherSpacing(t *testing.T) {
	bounds := func(space float32, view func()) ui.Rect {
		var c *ui.Context
		tt := uitest.Open(t, func() {
			c = ui.Current()
			view()
		}, 900, 700)
		theme := ui.LightTheme()
		theme.Spacing = space
		c.SetTheme(theme)
		uitest.Rests(t, tt, "view")
		return uitest.Find(t, tt, "probe")
	}
	on := func() *ui.Signal[bool] { return ui.NewSignal(true) }
	for name, view := range map[string]func(){
		"Modal":  func() { Modal("probe", on(), ModalOptions{}, func() { ui.Text("Body") }) },
		"Drawer": func() { Drawer("probe", on(), DrawerOptions{}, func() { ui.Text("Body") }) },
		"Popover": func() {
			QuickView(block("Row", 100, 32), "probe", on(), QuickViewOptions{}, func() { ui.Text("Body") })
		},
		"PiPBox": func() { PiPBox("probe", ui.NewSignal(3), PiPBoxOptions{}, func() { ui.Text("Body") }) },
	} {
		if small, big := bounds(4, view), bounds(5, view); big.W < small.W*1.2 {
			t.Errorf("%s: %v wide at spacing 4, %v at 5", name, small.W, big.W)
		}
	}
}

func TestDraggablesFollowTheSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		PiPBox("Call", ui.NewSignal(3), PiPBoxOptions{Height: 400}, func() {})
	}, 600, 400)
	theme := ui.LightTheme()
	theme.Spacing = 5
	c.SetTheme(theme)
	uitest.Rests(t, tt, "box")
	r := uitest.Find(t, tt, "Call")
	if x, y := 600-r.X-r.W, 400-r.Y-r.H; x < 14 || x > 17 || y < 14 || y > 17 {
		t.Errorf("box %+v is %v, %v off its corner, want 15", r, x, y)
	}
}
