package code

import (
	"fmt"
	"path"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PathPart is one folder, file or symbol of a path.
type PathPart struct{ ID, Name string }

func partID(p PathPart) string { return p.ID }

// crumb is a part with its glyph and place.
type crumb struct {
	PathPart
	glyph string
	first bool
}

var (
	crumbsBase = s.Of(across, s.Wrap(true), s.Gap(2), s.Padding(4, 6))
	crumbCell  = s.Of(across, fixed, s.Gap(2))
	crumbBase  = s.Of(middle, s.Padding(3, 6))
	crumbOn    = s.Of(s.Background(s.Palette.Background), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.Background)))
)

// Breadcrumb is a folder, file and symbol path; cue Tap.
func Breadcrumb[V ui.ListValue[PathPart]](label string, parts V, at *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("code: Breadcrumb %q needs parts and a position", label)
	read := kit.List[PathPart](parts)
	if label == "" || read == nil || at == nil {
		panic(bad)
	}
	items := func() []PathPart {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		for _, p := range now {
			if p.Name == "" {
				panic(fmt.Sprintf("code: Breadcrumb %q needs text in every part", label))
			}
		}
		kit.Unique(now, partID, fmt.Sprintf("code: Breadcrumb %q", label))
		return now
	}
	oneOf(bad, items, partID, at, false)
	root := ui.Row().BaseStyle(crumbsBase).Style(fill, rounded(), s.Background(s.Palette.Surface), framed).
		FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		arrive := kit.Stagger()
		ui.For(func() []crumb { return crumbs(items()) }, func(k crumb) string { return k.ID }, func(k crumb) {
			on := func() bool { return at.Get() == k.ID }
			ui.Row().BaseStyle(crumbCell).Children(func() {
				if !k.first {
					ui.Icon(iconChevron).Style(square(14), s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
				}
				b := kit.Press(ui.ButtonBase().Label(k.Name).Tooltip(k.Name).Checked(on)).BaseStyle(crumbBase).
					Style(rounded(), muted, s.Hover(hot, s.TextColor(s.Palette.Text)), s.When(on, crumbOn)).
					OnClick(func() { choose(root, "Breadcrumb", "to", at, k.ID, sound.Tap, items, partID) })
				arrive(b).Children(func() {
					ui.Row().BaseStyle(sideFace).Children(func() {
						ui.Icon(svg(k.glyph)).Style(square(14))
						ui.Text(k.Name).Style(fixed, single, s.MaxWidth(kit.Space(40)), font(0.85), s.When(on, bold))
					})
				})
			})
		})
	})
}

// crumbs tells folders, the file and its symbols apart.
func crumbs(parts []PathPart) []crumb {
	file := -1
	for i, p := range parts {
		if path.Ext(p.Name) != "" {
			file = i
		}
	}
	out := make([]crumb, len(parts))
	for i, p := range parts {
		glyph := "folder"
		switch {
		case i == file:
			glyph = glyphFor(p.Name)
		case file >= 0 && i > file:
			glyph = "square-function"
		}
		out[i] = crumb{p, glyph, i == 0}
	}
	return out
}
