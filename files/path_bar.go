package files

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	crumbsBase = s.Of(across, s.Wrap(true), s.Gap(2))
	crumbBase  = s.Of(line, s.Gap(6))
	crumbLook  = s.Of(s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Checked(s.Background(s.Palette.Background), s.TextColor(s.Palette.Text)))
)

// crumb is a folder keyed by its path.
type crumb struct {
	key, name string
	depth     int
}

// crumbs follows a path and a place on it.
func crumbs[V ui.ListValue[string]](component, label string, parts V, at *ui.Signal[int]) *ui.Memo[[]crumb] {
	bad := fmt.Sprintf("files: %s %q needs a path and a position", component, label)
	read := kit.List[string](parts)
	if label == "" || read == nil || at == nil {
		panic(bad)
	}
	path := ui.NewMemoFunc(func() []crumb {
		now := read()
		out := make([]crumb, len(now))
		for i, part := range now {
			if part == "" {
				panic(fmt.Sprintf("files: %s %q parts must not be empty", component, label))
			}
			out[i] = crumb{fmt.Sprintf("%q", now[:i+1]), part, i}
		}
		return out
	}, nil)
	needs(func() bool { return at.Get() >= 0 && at.Get() < len(path.Get()) }, bad)
	return path
}

// chevron stands before every folder but the first.
func chevron(depth int) {
	if depth > 0 {
		mark("chevron-right", 14, s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
	}
}

// PathBar shows the folders of a path; cue Tap.
func PathBar[V ui.ListValue[string]](label string, parts V, at *ui.Signal[int]) ui.Element {
	path := crumbs("PathBar", label, parts, at)
	root, stagger := ui.Box().BaseStyle(crumbsBase, s.Padding(4, 6)).Style(filled, edged, s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface)).
		FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label), kit.Stagger()
	return root.Children(func() {
		ui.For(path, func(c crumb) string { return c.key }, func(c crumb) {
			ui.Box().BaseStyle(line, s.Gap(2)).Children(func() {
				chevron(c.depth)
				on := is(at, c.depth)
				b := ui.ButtonBase().Label(c.name).Tooltip(c.name).Checked(on).BaseStyle(crumbBase, s.Padding(3, 6)).Style(crumbLook, s.Radius(kit.Radius(1)))
				pick(root, b, at, c.depth, sound.Tap, func() { kit.Log("PathBar", "opened", "depth", c.depth) })
				stagger(kit.Press(b)).Children(func() {
					glyph := "folder"
					if c.depth == 0 {
						glyph = "house"
					}
					mark(glyph, 14)
					text(c.name, 0.85, whole, single, s.When(on, bold)).BaseStyle(s.MaxWidth(160))
				})
			})
		})
	})
}
