package archtest

import (
	"slices"
	"strings"
	"testing"
)

const (
	uiImport = "import \"github.com/egoist/mygo/ui\"\n"
	doc      = "// Package x is.\n"
)

// pkg is a file that imports module packages and ui.
func pkg(name, body string, imports ...string) string {
	src := doc + "package " + name + "\n" + uiImport
	for _, im := range imports {
		src += "import \"" + module + "/" + im + "\"\n"
	}
	return src + body
}

type ruleCase struct {
	name, dir string
	files     map[string]string
	want      []string // rules broken, in order
}

func one(file, src string) map[string]string { return map[string]string{file: src} }

// component is a button file that declares src.
func component(file, src string) map[string]string { return one("button/"+file, pkg("button", src)) }

// demo is a gallery function that uses button and kit.
func demo(body string) map[string]string {
	return one("gallery/demos_button.go", pkg("gallery", "func demoSolid(log func(string)) {\n"+body+"\n}\n", "button", "kit"))
}

const solid = "func Solid(label string, onClick func()) ui.Element { return ui.Box() }\n"

var fileCases = []ruleCase{
	{"parse", "kit", map[string]string{"kit/a.go": doc + "package kit\n", "kit/b.go": "package\n"}, []string{ruleParse}},
	{"no file", "kit", nil, []string{ruleEmpty}},
	{"no comment", "kit", one("kit/a.go", "package kit\n"), []string{ruleEmpty}},
	{"no component", "button", component("helpers.go", "func a() {}\n"), []string{ruleEmpty}},
	{"component in test only", "button", component("solid_test.go", solid), []string{ruleEmpty}},
	{"gallery without calls", "gallery", demo("ui.Text(\"a\")"), []string{ruleEmpty}},
	{"no documents", ".", one("go.mod", "module x\n"), []string{ruleEmpty}},
	{"500 lines", "web", one("web/a.js", strings.Repeat("\n", 500)), []string{ruleLength}},
	{"500 lines, no end", "web", one("web/a.js", strings.Repeat("\n", 499)+"a"), []string{ruleLength}},
	{"499 lines", "web", one("web/a.js", strings.Repeat("\n", 499)), nil},
	{"lock file", "web", one("web/package-lock.json", strings.Repeat("\n", 900)), nil},
	{"binary", "web", one("web/a.png", strings.Repeat("\n\x00", 900)), nil},
	{"long comment", "kit", one("kit/a.go", "package kit\n// one two three four five six seven eight nine ten eleven\n"),
		[]string{ruleComment}},
	{"ten words", "kit", one("kit/a.go", "package kit\n// one two three four five six seven eight nine ten\n"), nil},
	{"two lines", "kit", one("kit/a.go", "package kit\n// one\n// two\n"), []string{ruleComment}},
	{"block", "kit", one("kit/a.go", "package kit\n/* one\ntwo */\n"), []string{ruleComment}},
	{"directive", "kit", one("kit/a.go", "package kit\n// Files.\n//go:generate echo\n"), nil},
	{"leftover", "kit", one("kit/a.go", "package kit\n// "+leftover+": poll\n"), []string{ruleTodo}},
	{"leftover in test", "kit", one("kit/a_test.go", "package kit\nvar a = 1 // "+leftover+"\n"), []string{ruleTodo}},
	{"leftover in string", "kit", one("kit/a.go", doc+"package kit\nconst a = \""+leftover+"\"\n"), nil},
}

var importCases = []ruleCase{
	{"same tier", "button", one("button/a.go", pkg("button", "func A() ui.Element\n", "display")), []string{ruleTier}},
	{"upward", "kit", tierFile("kit/a.go", "form"), []string{ruleTier}},
	{"unknown target", "kit", tierFile("kit/a.go", "nowhere"), []string{ruleTier}},
	{"unknown package", "x", one("x/a.go", doc+"package x\n"), []string{ruleTier}},
	{"downward", "kit", tierFile("kit/a.go", "sound"), nil},
	{"uitest in test", "icon", tierFile("icon/a_test.go", uitest), nil},
	{"uitest outside test", "gallery", map[string]string{"gallery/app.go": pkg("gallery", "var _ = button.Solid(nil)\n", "button"),
		"gallery/a.go": pkg("gallery", "", uitest)}, []string{ruleTier}},
	{"uitest imports sound", uitest, tierFile(uitest+"/a.go", "sound"), nil},
	{"uitest imports kit", uitest, tierFile(uitest+"/a.go", "kit"), []string{ruleTier}},
	{"audio outside sound", "kit", one("kit/a.go", doc+"package kit\nimport _ \"github.com/egoist/mygo/audio\"\n"),
		[]string{ruleAudio}},
	{"audio in sound", "sound", one("sound/a.go", doc+"package sound\nimport _ \"github.com/egoist/mygo/audio\"\n"), nil},
}

func tierFile(file, target string) map[string]string {
	return one(file, doc+"package a\nimport _ \""+module+"/"+target+"\"\n")
}

var componentCases = []ruleCase{
	{"good", "button", component("icon_button.go",
		"func IconButton(name string, o IconButtonOptions) ui.Element\ntype IconButtonOptions struct{}\n"), nil},
	{"no parameters", "button", component("a.go", "func A() ui.Element\n"), nil},
	{"signals", "button", component("a.go", "func A(on *ui.Signal[bool], at *ui.Set[int], b []*ui.Bitmap) ui.Element\n"), nil},
	{"type parameters", "button", component("a.go",
		"func A[K comparable, V ui.StringValue](v V, at *ui.Signal[K], o AOptions[K]) ui.Element\n"), nil},
	{"two", "button", component("a.go", "func A() ui.Element\nfunc B() ui.Element\n"), []string{ruleOneEach}},
	{"method", "button", component("a.go", "func A() ui.Element\nfunc (T) B() int\n"), nil},
	{"file name", "button", component("b.go", "func KPIGrid() ui.Element\n"), []string{ruleFileName}},
	{"context", "button", component("a.go", "func A(c *ui.Context) ui.Element\n"), []string{ruleContext}},
	{"context by another name", "button", component("a.go", "func A(n int, ctx *ui.Context) ui.Element\n"), []string{ruleContext}},
	{"context in a func", "button", component("a.go", "func A(row func(c *ui.Context)) ui.Element\n"), []string{ruleContext}},
	{"context in options", "button", component("a.go",
		"func A(o AOptions) ui.Element\ntype AOptions struct{ Row func(*ui.Context) }\n"), []string{ruleContext}},
	{"bool pointer", "button", component("a.go", "func A(on *bool) ui.Element\n"), []string{rulePointer}},
	{"slice pointer", "button", component("a.go", "func A(at *[]string) ui.Element\n"), []string{rulePointer}},
	{"own type pointer", "button", component("a.go", "func A(v *Value) ui.Element\n"), []string{rulePointer}},
	{"time pointer", "button", component("a.go", "func A(v *time.Time) ui.Element\n"), []string{rulePointer}},
	{"generic pointer", "button", component("a.go", "func A[T any](v *Box[T]) ui.Element\n"), []string{rulePointer}},
	{"pointer in a func", "button", component("a.go", "func A[T any](row func(i int, v *T)) ui.Element\n"), []string{rulePointer}},
	{"pointer in a signal", "button", component("a.go", "func A(v *ui.Signal[*Value]) ui.Element\n"), []string{rulePointer}},
	{"pointer in options", "button", component("a.go", "func A(o AOptions) ui.Element\ntype AOptions struct{ Turns *int }\n"),
		[]string{rulePointer}},
	{"private pointer field", "button", component("a.go", "func A(v T) ui.Element\ntype T struct{ next *int }\n"), nil},
	{"variadic options", "button", component("a.go", "func A(o ...AOptions) ui.Element\n"), []string{ruleOptions}},
	{"variadic", "button", component("a.go", "func A(names ...string) ui.Element\n"), []string{ruleOptions}},
	{"options not last", "button", component("a.go", "func A(o AOptions, n int) ui.Element\n"), []string{ruleOptions}},
	{"generic options not last", "button", component("a.go", "func A[K any](o AOptions[K], n int) ui.Element\n"),
		[]string{ruleOptions}},
	{"two type arguments not last", "button", component("a.go", "func A[K, V any](o AOptions[K, V], n int) ui.Element\n"),
		[]string{ruleOptions}},
	{"another's options", "button", component("a.go", "func A(o BOptions) ui.Element\n"), []string{ruleOptions}},
	{"grouped options", "button", component("a.go", "func A(x, y AOptions) ui.Element\n"), []string{ruleOptions}},
	{"content after options", "button", component("a.go", "func A(o AOptions, content func()) ui.Element\n"), nil},
	{"two after options", "button", component("a.go", "func A(o AOptions, a, b func()) ui.Element\n"), []string{ruleOptions}},
	{"parts", "button", component("split.go", "func Split() (root, menu ui.Element)\n"), nil},
	{"struct result", "button", component("split.go", "func Split() SplitResult\n"), []string{ruleResult}},
	{"polled result", "button", component("split.go", "func Split() (root ui.Element, clicked bool)\n"), []string{ruleResult}},
	{"unnamed parts", "button", component("split.go", "func Split() (ui.Element, ui.Element)\n"), []string{ruleResult}},
	{"root not first", "button", component("split.go", "func Split() (menu, root ui.Element)\n"), []string{ruleResult}},
	{"no result", "button", component("a.go", "func A() { ui.Box() }\n"), []string{ruleResult}},
	{"dialog", "overlay", one("overlay/a.go", pkg("overlay", "func A() { ui.DialogFor[int](nil, nil) }\n")), nil},
	{"toasts", "feedback", one("feedback/a.go", pkg("feedback", "func A() { ui.ToastViewportBase(nil, nil) }\n")), nil},
	{"dialog by helpers", "overlay", map[string]string{"overlay/a.go": pkg("overlay", "func A() { alert() }\n"),
		"overlay/helpers.go": pkg("overlay", "func alert() { dialog() }\nfunc dialog() { ui.DialogBase(nil, nil) }\n")}, nil},
	{"dialog inside a root", "overlay", one("overlay/a.go",
		pkg("overlay", "func A() { ui.Row().Children(func() { ui.Dialog(nil, nil) }) }\n")), []string{ruleResult}},
}

var chainCases = []ruleCase{
	{"call", "gallery", demo("button.Solid(\"Save\", nil).OnClick(nil)"), []string{ruleChain}},
	{"hover", "gallery", demo("button.Solid(\"Save\", nil).OnHover(nil)"), []string{ruleChain}},
	{"press", "gallery", demo("button.Solid(\"Save\", nil).OnPress(nil)"), []string{ruleChain}},
	{"after others", "gallery", demo("button.Solid(\"Save\", nil).Label(\"a\").Disabled(on).OnClick(nil)"), []string{ruleChain}},
	{"type arguments", "gallery", demo("button.Solid[string](\"Save\", nil).OnClick(nil)"), []string{ruleChain}},
	{"nested", "gallery", demo("ui.Row().Children(func() { button.Solid(\"Save\", nil).OnClick(nil) })"), []string{ruleChain}},
	{"variable", "gallery", demo("save := button.Solid(\"Save\", nil)\nsave.OnClick(nil)"), []string{ruleChain}},
	{"second result", "gallery", demo("_, menu := button.Split()\nmenu.OnClick(nil)"), []string{ruleChain}},
	{"set in a func", "gallery",
		demo("var save ui.Element\nui.Row().Children(func() { save = button.Solid(\"Save\", nil) })\nsave.OnClick(nil)"),
		[]string{ruleChain}},
	{"range over a list", "gallery",
		demo("save, menu := button.Split()\nfor _, b := range []ui.Element{save, menu} {\n\tb.OnClick(nil)\n}"), []string{ruleChain}},
	{"index of a list", "gallery", demo("all := []ui.Element{button.Solid(\"Save\", nil)}\nall[0].OnClick(nil)"),
		[]string{ruleChain}},
	{"func in options", "gallery", demo("o := button.SplitOptions{Icon: button.Solid(\"Save\", nil)}\no.OnClick = nil"), nil},
	{"method value", "gallery", demo("on := button.Solid(\"Save\", nil).OnClick\non(nil)"), []string{ruleChain}},
	{"through kit", "gallery", demo("kit.Press(button.Solid(\"Save\", nil)).OnClick(nil)"), []string{ruleChain}},
	{"kit's own", "gallery", demo("kit.OnClick(button.Solid(\"Save\", nil), 0, nil)"), []string{ruleChain}},
	{"local func", "gallery", demo("mk := func() ui.Element { return button.Solid(\"Save\", nil) }\nmk().OnClick(nil)"),
		[]string{ruleChain}},
	{"helper in another file", "gallery", map[string]string{
		"gallery/a.go": pkg("gallery", "func a() { launch().OnClick(nil) }\n"),
		"gallery/b.go": pkg("gallery", "func launch() (el ui.Element) {\n\tel = button.Solid(\"Save\", nil)\n\treturn\n}\n", "button"),
	}, []string{ruleChain}},
	{"renamed import", "gallery", one("gallery/a.go", doc+"package gallery\nimport b \""+module+"/button\"\n"+
		"func a() { b.Solid(\"Save\", nil).OnClick(nil) }\n"), []string{ruleChain}},
	{"another category", "form", one("form/a.go", pkg("form",
		"func A() ui.Element {\n\tbutton.Solid(\"Save\", nil).OnClick(nil)\n\treturn ui.Box()\n}\n", "button")), []string{ruleChain}},
	{"own category", "button", map[string]string{"button/solid.go": pkg("button", solid),
		"button/solid_test.go": pkg("button", "func a() { Solid(\"Save\", nil).OnClick(nil) }\n")}, []string{ruleChain}},
	{"OnChange", "gallery", demo("button.Solid(\"Save\", nil).OnChange(nil)"), nil},
	{"ui's own", "gallery", demo("button.Solid(\"Save\", nil)\nui.Button(\"a\").OnClick(nil)\nkit.Press(ui.Box()).OnClick(nil)\n" +
		"kit.OnClick(ui.Box(), 0, nil)"), nil},
	{"around a component", "gallery", demo("ui.Row().Children(func() { button.Solid(\"Save\", nil) }).OnClick(nil)"), nil},
	{"shadowed", "gallery", demo("el := ui.Box()\nui.Row().Children(func() {\n\tel := button.Solid(\"Save\", nil)\n\tel.Focus()\n})\n" +
		"el.OnClick(nil)"), nil},
	{"document", ".", one("README.md", "```go\nbutton.Solid(\"Save\", nil).OnClick(nil)\n```\n"), []string{ruleChain}},
	{"document with imports", ".", one("README.md", "```go\nimport \""+module+"/button\"\n\nfunc view() {\n"+
		"\tbutton.Solid(\"Save\", nil).OnClick(nil)\n}\n```\n"), []string{ruleChain}},
	{"good document", ".", one("README.md", "```sh\nls (\n```\n```go\nbutton.Solid(\"Save\", nil)\n```\n"), nil},
	{"broken block", ".", one("README.md", "```go\nbutton.Solid(\"Save\", nil)\n```\n```go\nbutton.Solid(\n```\n"),
		[]string{ruleParse}},
	{"open block", ".", one("README.md", "```go\nbutton.Solid(\"Save\", nil)\n```\n```go\nx()\n"), []string{ruleParse}},
}

func TestRulesCatch(t *testing.T) {
	failing, ran := map[string]bool{}, 0
	cases := slices.Concat(fileCases, importCases, componentCases, chainCases)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			files := map[string][]byte{}
			for name, src := range tc.files {
				files[name] = []byte(src)
			}
			found := checkDir(tc.dir, files)
			var got []string
			for _, f := range found {
				got, failing[f.rule] = append(got, f.rule), true
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("rules %q, want %q: %+v", got, tc.want, found)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
	// Only all the cases together cover every rule.
	if ran < len(cases) {
		return
	}
	for _, r := range rules {
		if !failing[r] {
			t.Errorf("rule %q has no failing case", r)
		}
	}
}

func TestDocumentLines(t *testing.T) {
	for _, src := range []string{"button.Solid(nil).OnClick(nil)", "var _ = button.Solid(nil).OnClick(nil)",
		"package a; var _ = button.Solid(nil).OnClick(nil)"} {
		found := checkDir(".", map[string][]byte{"README.md": []byte("# A\n\n```go\n" + src + "\n```\n")})
		if len(found) != 1 || !strings.HasPrefix(found[0].text, "line 4: ") {
			t.Errorf("%s: %+v, want one finding at line 4", src, found)
		}
	}
}

func TestSnake(t *testing.T) {
	for in, want := range map[string]string{"Stack": "stack", "KPIGrid": "kpi_grid", "Base64Tool": "base64_tool",
		"VDivider": "v_divider", "IDCard": "id_card", "PiPBox": "pi_p_box", "KPI": "kpi"} {
		if got := snake(in); got != want {
			t.Errorf("snake(%s) = %s, want %s", in, got, want)
		}
	}
}
