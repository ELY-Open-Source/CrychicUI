package input

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSignatureStrokeStaysOnPad(t *testing.T) {
	tt, _ := show(t, 400, 300, func() ui.Element { return SignaturePad(SignaturePadOptions{}) })
	pad := ui.LightTheme().Rem(20)
	clean := func(when string) {
		t.Helper()
		img := tt.Image()
		for x := int(pad) + 6; x < int(pad)+70; x++ {
			if !near(img, x, 100, ui.LightTheme().Background) {
				t.Fatalf("%s: stroke ink at %d,100 outside the pad: %v", when, x, img.RGBAAt(x, 100))
			}
		}
	}
	tt.Press(ui.Point{X: pad - 40, Y: 100}, 0)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(ui.Point{X: pad - 40 + float32(i)*15, Y: 100})
	}
	clean("while drawn")
	tt.Release(ui.Point{X: pad + 80, Y: 100})
	tt.Advance(time.Second)
	clean("at rest")
}
