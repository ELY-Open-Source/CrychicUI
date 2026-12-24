package media

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pad is one drum; an empty Name takes its piece.
type Pad struct {
	ID, Name string
	Piece    sound.Piece
}

// DrumPadOptions tune a DrumPad.
type DrumPadOptions struct {
	// Columns per row; zero gives 3.
	Columns int
}

// DrumPad pads play drums and flash; hit is the last.
func DrumPad(label string, pads []Pad, hit *ui.Signal[string], o DrumPadOptions) ui.Element {
	unnamed := func(p Pad) bool { return p.Name == "" }
	some := slices.ContainsFunc(pads, unnamed)
	if label == "" || len(pads) == 0 || some && !allOf(pads, unnamed) || o.Columns < 0 {
		panic(fmt.Sprintf("media: DrumPad %q needs a label, pads, a name each or none and columns not negative", label))
	}
	for _, p := range pads {
		if int(p.Piece) >= len(sound.Pieces()) {
			panic(fmt.Sprintf("media: DrumPad %q has unknown %v", label, p.Piece))
		}
	}
	id := func(p Pad) string { return p.ID }
	all := listed("DrumPad", label, func() []Pad { return pads }, id, func([]Pad) {})
	chosen("DrumPad", label, all, id, hit, true)
	if o.Columns == 0 {
		o.Columns = 3
	}
	tones := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := columns(label, o.Columns)
	return root.Children(func() {
		for i, p := range pads {
			name, tint := p.Name, tones[i%len(tones)]
			if name == "" {
				piece := p.Piece.String()
				name = strings.ToUpper(piece[:1]) + piece[1:]
			}
			b := kit.Press(ui.ButtonBase().BaseStyle(center).Label(name)).Style(s.AspectRatio(1.4), s.Radius(kit.Radius(1.5)))
			lit := strike(b, func() {
				hit.Set(p.ID)
				root.SetChanged()
				sound.PlayDrum(p.Piece)
				kit.Log("DrumPad", "hit", "pad", i)
			})
			b.Style(s.BorderWidth(1), s.Background(func() s.Color { return tint.Alpha(0.14 + 0.6*lit.Get()) }),
				s.BorderColor(func() s.Color { return tint.Alpha(0.4 + 0.4*lit.Get()) })).
				Children(func() { ui.Text(name).Style(single, bold) })
		}
	})
}

func allOf[T any](items []T, ok func(T) bool) bool {
	return !slices.ContainsFunc(items, func(it T) bool { return !ok(it) })
}
