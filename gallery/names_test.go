package gallery

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// clashes finds names declared twice, whatever build tags say.
func clashes(files fs.FS) ([]string, error) {
	names, err := fs.Glob(files, "*.go")
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, errors.New("no Go files")
	}
	fset := token.NewFileSet()
	var parsed []*ast.File
	for _, name := range names {
		b, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(fset, name, b, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, f)
	}
	var found []string
	// Imports stay unresolved, so other errors are expected.
	conf := types.Config{IgnoreFuncBodies: true, Error: func(err error) {
		if s := err.Error(); strings.Contains(s, " redeclared in this block") || strings.Contains(s, " already declared through ") {
			found = append(found, s)
		}
	}}
	conf.Check("gallery", fset, parsed, nil)
	slices.Sort(found)
	// Each importing file reports its clash again.
	return slices.Compact(found), nil
}

// Units add one tag's demos; the core must leave room.
func TestNamesFitEveryTag(t *testing.T) {
	found, err := clashes(os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range found {
		t.Error(f)
	}
}

func TestClashes(t *testing.T) {
	file := func(src string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(src)} }
	core := file("package gallery\nfunc code() {}\nfunc init() {}\n")
	for _, tc := range []struct {
		name, demo string
		want       []string
	}{
		{"apart", "import \"x.org/lib/media\"\nfunc init() { media.Play() }\nfunc play() { code := 1; _ = code }\n", nil},
		{"function twice", "func code() {}\n", []string{"code redeclared in this block"}},
		{"import against function", "import \"x.org/lib/code\"\nvar _ = code.Block\n", []string{"code already declared through import"}},
	} {
		got, err := clashes(fstest.MapFS{"a.go": core, "b.go": file("//go:build demos_b\n\npackage gallery\n" + tc.demo)})
		if err != nil || !slices.EqualFunc(got, tc.want, strings.Contains) {
			t.Errorf("%s: clashes %q, %v, want %q", tc.name, got, err, tc.want)
		}
	}
	if _, err := clashes(fstest.MapFS{}); err == nil {
		t.Error("no files gave no error")
	}
}
