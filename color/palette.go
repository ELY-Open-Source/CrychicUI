package color

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaletteOptions tune a Palette.
type PaletteOptions struct {
	// Steps counts shades from light to dark; 9 when zero.
	Steps int
}

// Palette shows shades of base's hue; they grow in.
func Palette[C s.ColorValue](base C, o PaletteOptions) ui.Element {
	if o.Steps == 0 {
		o.Steps = 9
	}
	if o.Steps < 2 || o.Steps > 20 {
		panic(fmt.Sprintf("color: Palette needs 2 to 20 steps, not %d", o.Steps))
	}
	col := follow(base)
	if col == nil {
		panic("color: Palette requires non-nil base")
	}
	root := ui.Row().BaseStyle(row, s.Gap(4)).Style(start).Role(ui.RoleList).Label(func() string { return hexOf(col.Get()) })
	return root.Children(func() {
		for i := range o.Steps {
			l := 0.95 - 0.7*float64(i)/float64(o.Steps-1)
			shade := swatch(func() s.Color {
				_, ch, h := oklch(col.Get())
				return s.Oklch(float32(l), float32(ch), float32(h)).SRGB()
			}, s.Size(36, 48))
			kit.Arrive(shade, kit.From{Scale: 0.6, Fade: 1}, time.Duration(i)*40*time.Millisecond)
		}
	})
}
