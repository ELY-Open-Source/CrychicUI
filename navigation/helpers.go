// Package navigation holds bars, tabs, menus and paths.
package navigation

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// BaseStyle replaces a base's own row, so it is restated.
	line   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true))
	center = s.Of(line, s.Justify(s.Center))
	across = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	upward = s.Of(s.Direction(s.Vertical), s.Align(s.Stretch))

	single = s.SingleLine(true)
	bold   = s.FontWeight(s.Bold)
	small  = s.Of(s.Size(16, 16), s.NoShrink(true))
	round  = s.Radius(999)
	fill   = s.Width(s.Fill)
	start  = s.AlignSelf(s.Start)
	cover  = s.Of(s.Position(s.Absolute), s.Insets(0))
	muted  = s.TextColor(s.Palette.TextMuted)
	accent = s.TextColor(s.Palette.Accent)
	framed = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))

	snappy = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	tint   = s.Background(s.Palette.Accent.Alpha(0.12))
	clear  = s.Background(s.Palette.SurfaceHover.Alpha(0))
	lit    = s.Background(s.Palette.SurfaceHover)
	hovers = s.Of(clear, s.Hover(lit))

	rowPad  = s.Of(across, s.Padding(6, 12))
	iconBox = s.Of(center, s.Size(32, 32))
)

// markOf matches one component's sliding indicator across items.
type markOf struct{ of *int }

// slides moves one component's indicator between its items.
func slides() s.Attr {
	return ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: markOf{new(int)}})
}

func who(component, label string) string { return fmt.Sprintf("navigation: %s %q", component, label) }

func same(item string) string { return item }

func glyph(name string) ui.Element { return ui.Icon(icon.Must(name)).Style(small) }

func rule() { ui.Box().Style(fill, s.Height(1), s.Background(s.Palette.Border)) }

// rowBase is a full-width button tinted while hovered.
func rowBase(label string) ui.Element {
	return kit.Press(ui.ButtonBase().Label(label).BaseStyle(rowPad).Style(fill, hovers, s.Radius(kit.Radius(1))))
}

// row is a rowBase showing label.
func row(label string, onClick func()) ui.Element {
	return kit.OnClick(rowBase(label), sound.Tap, onClick).Children(func() { ui.Text(label).Style(single, fill) })
}

// valid reports whether i indexes n items.
func valid(i, n int) bool { return i >= 0 && i < n }

// needs panics with text now or once ok fails.
func needs(ok func() bool, text string) {
	ui.Effect(func() {
		if !ok() {
			panic(text)
		}
	})
}

// oneOf panics with text unless at holds one of ids.
func oneOf(text string, ids []string, at *ui.Signal[string]) {
	needs(func() bool { return slices.Contains(ids, at.Get()) }, text)
}

// oneOrNone is oneOf where empty means none.
func oneOrNone(text string, ids []string, at *ui.Signal[string]) {
	needs(func() bool { return at.Get() == "" || slices.Contains(ids, at.Get()) }, text)
}

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// follow animates to 1 while on holds.
func follow(on func() bool, a ui.Animation) *ui.Animated {
	return ui.AnimateTo(func() float32 { return unit(on()) }, a)
}

// share is k held between 0 and 1.
func share(k *ui.Animated) float32 { return min(max(k.Get(), 0), 1) }

// pip is a page dot that widens while on.
func pip(on func() bool) {
	k, dot, more := follow(on, ui.Snappy), kit.Space(2), kit.Space(4)
	ui.Box().Style(snappy, round, s.NoShrink(true), s.Height(dot), s.Width(func() float32 { return max(0, dot()+k.Get()*more()) }),
		s.Background(s.Palette.Border), s.When(on, s.Background(s.Palette.Accent)))
}

// arrowButton is a small icon button playing cue.
func arrowButton(name string, face func() string, off func() bool, cue sound.Cue, onClick func()) {
	b := ui.ButtonBase().Label(name).Tooltip(name).BaseStyle(iconBox).Style(hovers, s.Radius(kit.Radius(1))).Disabled(off)
	kit.OnClick(kit.Press(b), cue, onClick).Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(face()) }).Style(small)
	})
}

// always is a glyph name that never changes.
func always(name string) func() string { return func() string { return name } }

// mirrored is a glyph, or its twin right to left.
func mirrored(name, twin string) func() string {
	c := ui.Current()
	return func() string {
		if c.Direction() == ui.RightToLeft {
			return twin
		}
		return name
	}
}

// nudged shifts an element by n spacing units while on.
func nudged(on func() bool, n float32, a ui.Animation) s.Attr {
	c, k, by := ui.Current(), follow(on, a), kit.Space(n)
	return ui.LivePose(func() s.Transform {
		x := by() * k.Get()
		if c.Direction() == ui.RightToLeft {
			x = -x
		}
		return s.Transform{X: x}
	})
}
