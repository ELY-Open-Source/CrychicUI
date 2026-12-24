package code

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// CodeEditorOptions tune a CodeEditor.
type CodeEditorOptions struct {
	// Height of the editor; zero gives the default.
	Height float32
	// Name is the file shown above; empty hides the bar.
	Name func() string
	// Format words the caret; Lines counts; Edited names the dot.
	Format, Lines, Edited string
}

var (
	statusBar  = s.Of(across, s.Gap(12), s.Padding(4, 12))
	editedBase = s.Of(square(8), s.Margin(0, 8))
	editorCard = s.Of(fill, clip, framed)
)

// CodeEditor is MyGo's code editor between file and status bars.
func CodeEditor(st *editor.State, o CodeEditorOptions) ui.Element {
	if st == nil {
		panic("code: CodeEditor needs a state")
	}
	height := size("CodeEditor", o.Height, 80)
	if o.Name == nil {
		o.Name = always("")
	}
	def(&o.Format, "Ln %d, Col %d")
	def(&o.Lines, "%d lines")
	def(&o.Edited, "Edited")
	root := ui.Column().Style(editorCard, rounded(), s.Height(height)).Role(ui.RoleGroup).Label(o.Name)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		ui.DynamicOn(o.Name, func(name string) {
			if name == "" {
				return
			}
			codeHeader(name, "", func() {
				dirty := func() bool { st.Version(); return st.Buffer.Modified() }
				ui.Box().BaseStyle(editedBase).Style(pill, bouncy, s.Background(s.Palette.Accent), s.Scale(0), s.Opacity(0),
					s.When(dirty, s.Scale(1), s.Opacity(1))).Label(o.Edited)
			})
		})
		editor.View(st).Style(fill, s.Grow(1), s.MinHeight(0))
		watchEditor(root, st, "CodeEditor")
		ui.Row().BaseStyle(statusBar).Style(fill, fixed, s.Background(s.Palette.Surface), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			langChip(func() string {
				st.Version()
				if l := st.Buffer.Language(); l != nil && l.Name != "" {
					return l.Name
				}
				return "Plain text"
			})
			kit.Numeric(func() string { st.Version(); return fmt.Sprintf(o.Lines, st.Buffer.LineCount()) }).Style(muted, font(0.75))
			ui.Box().Style(s.Grow(1))
			kit.Numeric(func() string {
				pos := st.CursorPos()
				return fmt.Sprintf(o.Format, pos.Line+1, pos.Col+1)
			}).Style(muted, font(0.75))
		})
	})
}

// watchEditor reports the user's edits, never the app's own.
func watchEditor(root ui.Element, st *editor.State, component string) {
	c := ui.Current()
	told, menu := st.Buffer.Version(), false
	tell := func() {
		told = st.Buffer.Version()
		edited(root, component)
	}
	root.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
			menu = ev.Kind == ui.InputPointerDown && ev.Button == 1
		}
		was := st.Buffer.Version()
		c.Post(func() {
			if now := st.Buffer.Version(); now != was && now != told {
				tell()
			}
		})
	})
	// The context menu edits without an input event here.
	ui.Watch(st.Version, func(now, _ uint64) {
		if menu && now != told {
			menu = false
			tell()
		}
	})
}
