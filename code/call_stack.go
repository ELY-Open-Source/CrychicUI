package code

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var stackHead = s.Of(across, s.Gap(8), s.Padding(6, 8))

// CallStack shows frames with the current one marked.
func CallStack[V ui.ListValue[StackFrame]](label string, list V, current *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("code: CallStack %q requires non-empty frames and a current frame", label)
	read := kit.List[StackFrame](list)
	if label == "" || read == nil || current == nil {
		panic(bad)
	}
	items := func() []StackFrame {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		frames("CallStack", now)
		kit.Unique(now, frameID, fmt.Sprintf("code: CallStack %q", label))
		return now
	}
	oneOf(bad, items, frameID, current, false)
	root := kit.Card().Style(fill, s.Padding(kit.Space(1))).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		titleRow("layers", label, func() string { return fmt.Sprint(len(items())) }, stackHead)
		ui.Column().BaseStyle(down).Style(fill).FocusGroup(ui.Vertical).Children(func() {
			arrive := kit.Stagger()
			ui.For(items, frameID, func(f StackFrame) {
				b, on := option(f.Func, current, f.ID, rowPad, s.Palette.Warning.Alpha(0.14), func() {
					choose(root, "CallStack", "selected", current, f.ID, sound.Select, items, frameID)
				})
				arrive(b).Children(func() {
					ui.Row().BaseStyle(rowFace).Style(fill).Children(func() {
						ui.Icon(svg("play")).Style(square(12), snappy, s.TextColor(s.Palette.Warning), s.Opacity(0), s.When(on, s.Opacity(1)))
						frameText(f, on)
					})
				})
			})
		})
	})
}

// titleRow is a panel's glyph, title and count.
func titleRow(glyph, title string, count func() string, base s.Attr) ui.Element {
	return ui.Row().BaseStyle(base).Style(fill).Children(func() {
		ui.Icon(svg(glyph)).Style(square(14), muted)
		ui.Text(title).Style(bold, grows, single, font(0.8))
		kit.Numeric(count).Style(muted, font(0.75))
	})
}

// frameText shows a frame's package, name, file and line.
func frameText(f StackFrame, on func() bool) {
	pkg, name := splitFunc(f.Func)
	ui.Row().BaseStyle(flush).Style(grows).Children(func() {
		kit.Muted(pkg).Style(mono, fixed, font(0.8))
		fn := ui.Text(name).Style(mono, grows, single, font(0.8))
		if f.App {
			fn.Style(bold)
		} else {
			fn.Style(muted, s.When(on, bold, s.TextColor(s.Palette.Text)))
		}
	})
	kit.Muted(fmt.Sprintf("%s:%d", f.File, f.Line)).Style(hintMono, font(0.75))
}
