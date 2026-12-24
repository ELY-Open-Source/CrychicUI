package code

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestCodeEditorStateCallbacks(t *testing.T) {
	a := &editor.State{Buffer: editor.NewBuffer("a")}
	b := &editor.State{Buffer: editor.NewBuffer("b")}
	aCalls, bCalls := 0, 0
	a.OnInput = func(editor.InputEvent) bool { aCalls++; return false }
	b.OnInput = func(editor.InputEvent) bool { bCalls++; return false }
	first := ui.NewSignal(true)
	tt := open(t, 500, 400, func() {
		ui.DynamicOn(first.Get, func(isA bool) {
			if isA {
				CodeEditor(a, CodeEditorOptions{})
			} else {
				CodeEditor(b, CodeEditorOptions{})
			}
		})
	})
	first.Set(false)
	tt.Frame()
	first.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Type("x")
	tt.Frame()
	if aCalls == 0 || bCalls != 0 {
		t.Errorf("callbacks A %d B %d", aCalls, bCalls)
	}
}

func TestCodeEditorNativeInput(t *testing.T) {
	calls := 0
	st := &editor.State{Buffer: editor.NewBuffer("abc")}
	st.OnInput = func(editor.InputEvent) bool { calls++; return false }
	tt := open(t, 500, 400, func() { CodeEditor(st, CodeEditorOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if calls == 0 {
		t.Error("native input broken: no calls")
	}
	uitest.Find(t, tt, "Ln 1, Col 2")
}

func TestErrorOverlayContentKeysAreItsOwn(t *testing.T) {
	tt := open(t, 500, 400, func() {
		ErrorOverlay("Build failed", "x", ui.NewSignal(true), ErrorOverlayOptions{}, func() {
			ui.Text("a").Key("panel")
			ui.Text("b").Key("scrim")
		})
	})
	shows(t, tt, "Build failed", "a", "b")
}

func TestCodeEditorUnusedMenuStaysSilent(t *testing.T) {
	st := &editor.State{Buffer: editor.NewBuffer("abc")}
	changed := 0
	tt := open(t, 500, 400, func() { CodeEditor(st, CodeEditorOptions{}).OnChange(func() { changed++ }) })
	tt.Key(0, ui.KeyTab)
	if err := tt.RightClick("Code editor"); err != nil {
		t.Fatal(err)
	}
	tt.CloseMenu()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	outside(t, tt, &changed, func() { st.Buffer.Edit(editor.Edit{Start: 0, End: 0, Text: "y"}) })
}
