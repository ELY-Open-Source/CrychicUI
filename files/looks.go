package files

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle replaces a row's own, so it is restated.
var (
	across = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	line   = s.Of(across, s.NoShrink(true))
	center = s.Of(line, s.Justify(s.Center))
	middle = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center))

	filled = s.Width(s.Fill)
	grown  = s.Of(s.Grow(1), s.MinWidth(0))
	bold   = s.FontWeight(s.Bold)
	single = s.SingleLine(true)
	whole  = s.NoShrink(true)
	round  = s.Radius(999)
	mono   = s.Font("monospace")

	smooth = ui.Animate(&ui.Transition{Animation: ui.Smooth})
	snappy = ui.Animate(&ui.Transition{Animation: ui.Snappy})

	under = s.Of(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	above = s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	edged = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))

	rowLook = s.Of(filled, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.Background(s.Palette.Accent.Alpha(0.12))))
	// boxLook is a bordered choice in the accent.
	boxLook = s.Of(edged, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.1))))
	solidLook = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)))
	plainLook = s.Of(edged, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))

	// rowExit fades a row out; kit.Stagger brings rows in.
	rowExit = s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}}), s.Exit(s.Opacity(0)))
)

func card() ui.Element { return kit.Card().Style(filled) }

// text is ui.Text at n rems.
func text[V ui.StringValue](v V, n float32, look ...s.Attr) ui.Element {
	return ui.Text(v).Style(s.FontSize(kit.Rem(n))).Style(look...)
}

// muted is secondary text at n rems.
func muted[V ui.StringValue](v V, n float32, look ...s.Attr) ui.Element {
	return kit.Muted(v).Style(s.FontSize(kit.Rem(n))).Style(look...)
}

// between is the dot between details.
func between(n float32) { muted("·", n) }

// mark is an icon side DIP wide.
func mark(name string, side float32, look ...s.Attr) ui.Element {
	return ui.Icon(icon.Must(name)).Style(s.Size(side), whole).Style(look...)
}

// swap is a mark that cross-fades to a new icon.
func swap(name func() string, side float32, look ...s.Attr) ui.Element {
	return ui.Icon(func() *ui.SVG { return icon.Must(name()) }).ContentTransition(ui.ContentTransition{}).
		Style(s.Size(side), whole).Style(look...)
}

// fileTile is a tinted square holding a file's icon.
func fileTile(item func() FileItem, side func() float32) ui.Element {
	ink := func() s.Color { return kindInk(item()) }
	tile := ui.Box().BaseStyle(center).Style(s.Size(side), s.Radius(kit.Radius(1)), s.TextColor(ink),
		s.Background(func() s.Color { return ink().Alpha(0.14) }))
	return tile.Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(itemGlyph(item())) }).ContentTransition(ui.ContentTransition{}).
			Style(s.Size(func() float32 { return side() / 2 }))
	})
}

// sizeText is a muted byte size at n rems.
func sizeText(size func() int64, n float32, look ...s.Attr) ui.Element {
	return typography.Bytes(size).Style(s.FontSize(kit.Rem(n)), s.TextColor(s.Palette.TextMuted)).Style(look...)
}

// progressBar fills to value in ink, easing.
func progressBar(name func() string, value func() float64, ink func() s.Color) ui.Element {
	share := ui.NewMemo(func() float64 {
		v := value()
		if !(v >= 0 && v <= 1) {
			panic("files: progress must be in [0,1]")
		}
		return v
	})
	color := ui.NewMemo(ink)
	w := ui.AnimateTo(func() float32 { return float32(share.Get()) }, ui.Smooth)
	bar := ui.Box().BaseStyle(s.Height(4)).Style(filled, round, s.Background(s.Palette.SurfaceHover)).
		Role(ui.RoleProgress).Label(name).Range(0, 1, share)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w.Peek(), H: r.H}, color.Peek(), 999)
	}))
	ui.Effect(func() {
		w.Get()
		color.Get()
		bar.Repaint()
	})
	return bar
}

// nothing is the empty state of a list.
func nothing(glyph, words string, look s.Attr) {
	ui.Column().BaseStyle(s.Align(s.Center), s.Gap(6), look).Style(filled, kit.Enter).Children(func() {
		mark(glyph, 20, s.TextColor(s.Palette.TextMuted))
		muted(words, 0.85)
	})
}

// press is a small labeled button, padded by base.
func press(label string, base, look s.Attr, run func()) ui.Element {
	return kit.Press(ui.ButtonBase().Label(label).BaseStyle(center, base).Style(look, s.Radius(kit.Radius(1)))).OnClick(run)
}

// solid is an accent button with a bold label.
func solid(label string, run func()) ui.Element {
	return press(label, s.Padding(6, 12), solidLook, run).Children(func() { ui.Text(label).Style(bold, whole) })
}
