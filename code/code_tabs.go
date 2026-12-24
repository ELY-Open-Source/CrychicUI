package code

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CodeFile is one tab of a CodeTabs view.
type CodeFile struct {
	ID, Name, Lang, Code string
}

func fileID(f CodeFile) string { return f.ID }

var (
	stripBase = s.Of(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Align(s.Stretch))
	tabBase   = s.Of(middle, s.Padding(8, 12))
)

// CodeTabs shows files as tabs over numbered code.
func CodeTabs(files []CodeFile, current *ui.Signal[string]) ui.Element {
	const bad = "code: CodeTabs requires non-empty files and a current tab signal"
	if len(files) == 0 || current == nil {
		panic(bad)
	}
	seen := map[string]bool{}
	for _, f := range files {
		if f.Name == "" || f.Code == "" || seen[f.Name] {
			panic(fmt.Sprintf("code: CodeTabs file %q needs a unique name and code", f.Name))
		}
		seen[f.Name] = true
	}
	kit.Unique(files, fileID, "code: CodeTabs")
	items := func() []CodeFile { return files }
	oneOf(bad, items, fileID, current, false)
	root := ui.Column().Style(surface, rounded()).Role(ui.RoleGroup)
	return root.Children(func() {
		// The strip scrolls: tabs keep whole names.
		ui.ScrollView().BaseStyle(stripBase).Style(fill, fixed, hot, under).FocusGroup(ui.Horizontal).Role(ui.RoleTabList).Children(func() {
			for _, f := range files {
				fileTab(f, current, func() { choose(root, "CodeTabs", "selected", current, f.ID, sound.Select, items, fileID) })
			}
		})
		ui.DynamicOn(current.Get, func(id string) {
			i := place(files, fileID, id)
			if i < 0 {
				return
			}
			body := ui.Column().Style(fill)
			kit.Arrive(body, kit.From{Y: 4, Fade: 1}, 0).Children(func() { codeBody(files[i].Lang, files[i].Code, true, nil, nil) })
		})
	})
}

// fileTab is a tab whose underline grows from its middle.
func fileTab(f CodeFile, current *ui.Signal[string], onClick func()) {
	on := func() bool { return current.Get() == f.ID }
	line := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	b := kit.Press(ui.ButtonBase().Label(f.Name).Checked(on).Role(ui.RoleTab)).BaseStyle(tabBase).
		Style(muted, s.Hover(s.TextColor(s.Palette.Text)), s.When(on, s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text))).OnClick(onClick)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if w := r.W * line.Peek(); w > 0 {
			p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H - 2, W: w, H: 2}, s.Palette.Accent, 0)
		}
	})
	ui.Effect(func() {
		line.Get()
		b.Repaint()
	})
	b.Children(func() {
		ui.Row().BaseStyle(sideFace).Children(func() {
			ui.Icon(svg(glyphFor(f.Name))).Style(square(14))
			ui.Text(f.Name).Style(mono, fixed, font(0.8))
		})
	})
}
