package choice

import (
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	transferHead = s.Of(across, s.Gap(8), s.Padding(6, 10))
	transferLook = s.Of(s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
	transferHint = s.Of(small, quickly, s.TextColor(s.Palette.TextMuted), s.Opacity(0), s.GroupHover(s.Opacity(1)))
)

// TransferOptions tune a Transfer; empty titles read Available, Chosen.
type TransferOptions struct {
	// LeftTitle and RightTitle head the lists.
	LeftTitle, RightTitle string
}

type transferMatch struct {
	of   *int
	item string
}

// Transfer is two lists whose items fly across when clicked.
func Transfer(left, right *ui.Signal[[]string], o TransferOptions) ui.Element {
	if left == nil || right == nil {
		panic("choice: Transfer needs both lists")
	}
	all := func() []string { return append(slices.Clone(left.Get()), right.Get()...) }
	distinct("Transfer", ui.Untrack(all))
	ui.Effect(func() { distinct("Transfer", all()) })
	if o.LeftTitle == "" {
		o.LeftTitle = "Available"
	}
	if o.RightTitle == "" {
		o.RightTitle = "Chosen"
	}
	of := new(int)
	root := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12)).Style(s.Width(s.Fill))
	list := func(title string, from, to *ui.Signal[[]string], arrow string) {
		kit.Card().BaseStyle(s.Padding(4), s.Gap(2)).Style(s.Grow(1), s.Basis(0)).Children(func() {
			ui.Row().BaseStyle(transferHead).Children(func() {
				ui.Text(title).Style(bold, s.Grow(1))
				kit.Numeric(func() string { return strconv.Itoa(len(from.Get())) }).Style(s.TextColor(s.Palette.TextMuted))
			})
			ui.For(from, same, func(item string) {
				row := ui.ButtonBase().Label(item).Group().BaseStyle(entryBase).Style(transferLook, s.Radius(kit.Radius(1)),
					ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: transferMatch{of, item}}))
				kit.OnClick(row, sound.Drop, func() {
					from.Set(slices.DeleteFunc(slices.Clone(from.Peek()), func(it string) bool { return it == item }))
					to.Set(append(slices.Clone(to.Peek()), item))
					root.SetChanged()
					kit.Log("Transfer", "moved", "left", len(left.Peek()), "right", len(right.Peek()))
				}).Children(func() {
					ui.Text(item).Style(single, s.Grow(1))
					ui.Icon(icon.Must(arrow)).Style(transferHint)
				})
			})
		})
	}
	return root.Children(func() {
		list(o.LeftTitle, left, right, "arrow-right")
		list(o.RightTitle, right, left, "arrow-left")
	})
}
