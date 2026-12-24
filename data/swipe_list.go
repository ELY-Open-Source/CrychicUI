package data

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	swipeSide = s.Of(across, s.Padding(0, 16))
	swipeRow  = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy}), s.Overflow(s.Clip), s.Exit(s.Collapse(true)))
)

// SwipeList rows swipe right to archive, left to delete.
func SwipeList(label string, items, archived *ui.Signal[[]string]) ui.Element {
	bad := who("SwipeList", label) + " needs items and an archive"
	if label == "" || items == nil || archived == nil {
		panic(bad)
	}
	f := texts("SwipeList", label, bad, items)
	root := ui.Column().BaseStyle(s.Gap(4)).Style(filled).Role(ui.RoleList).Label(label)
	drop := func(it string, keep bool) {
		items.Set(without(items.Peek(), same, it))
		if keep {
			archived.Set(append(slices.Clone(archived.Peek()), it))
			sound.Play(sound.Swipe)
		} else {
			sound.Play(sound.Delete)
		}
		root.SetChanged()
		kit.Log("SwipeList", "removed", "archived", keep)
	}
	// Rows fill the list, so its width is theirs.
	wide := func() float32 { return root.LayoutBounds().W }
	return root.Children(func() {
		f.rows(func(it string) {
			ui.Box().Style(filled, swipeRow, rounded(1)).Role(ui.RoleListItem).Children(func() {
				ui.Box().BaseStyle(s.Direction(s.Horizontal)).Style(s.Position(s.Absolute), s.Insets(0)).Children(func() {
					ui.Box().BaseStyle(swipeSide).Style(rest, s.Background(s.Palette.Success)).Children(func() {
						glyph("archive").Style(s.TextColor(s.Palette.AccentText))
					})
					ui.Box().BaseStyle(swipeSide, s.Justify(s.End)).Style(rest, s.Background(s.Palette.Danger)).Children(func() {
						glyph("trash-2").Style(s.TextColor(s.Palette.AccentText))
					})
				})
				front := ui.Row().BaseStyle(across, s.Padding(12)).Style(filled, edge, rounded(1), s.Background(s.Palette.Background)).
					Focusable().Label(it)
				front.Draggable(nil, ui.DraggableOptions{Axis: s.Horizontal, Animation: ui.Snappy,
					Snap: func(p ui.Point) ui.Point {
						switch w := wide(); {
						case w > 0 && p.X > w/2:
							return ui.Point{X: w}
						case w > 0 && p.X < -w/2:
							return ui.Point{X: -w}
						}
						return ui.Point{}
					},
					OnSettle: func(at ui.Point) {
						if w := wide(); w > 0 && (at.X >= w || at.X <= -w) {
							drop(it, at.X > 0)
						}
					}})
				front.OnShortcut(ui.Shift, ui.KeyDelete, func() { drop(it, true) }).
					OnShortcut(0, ui.KeyDelete, func() { drop(it, false) }).
					OnShortcut(0, ui.KeyBackspace, func() { drop(it, false) }).
					Children(func() { ui.Text(it).Style(single) })
			})
		})
	})
}
