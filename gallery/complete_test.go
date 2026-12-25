package gallery

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const components = 1502

// waiting lists categories whose demos carry a build tag.
func waiting(demos fs.FS) (map[string]bool, error) {
	out := map[string]bool{}
	for _, k := range Categories {
		src, err := fs.ReadFile(demos, "demos_"+k.Key+".go")
		if err != nil {
			return nil, err
		}
		if bytes.HasPrefix(src, []byte("//go:build demos_"+k.Key)) {
			out[k.Key] = true
		}
	}
	return out, nil
}

// packages finds repo's components and the names tests use.
func packages(repo fs.FS, cats []Category) (built, tested map[string]bool, err error) {
	built, tested = map[string]bool{}, map[string]bool{}
	for _, k := range cats {
		files, err := fs.Glob(repo, k.Key+"/*.go")
		if err != nil {
			return nil, nil, err
		}
		for _, name := range files {
			b, err := fs.ReadFile(repo, name)
			if err != nil {
				return nil, nil, err
			}
			src, err := parser.ParseFile(token.NewFileSet(), name, b, parser.SkipObjectResolution)
			if err != nil {
				return nil, nil, err
			}
			if strings.HasSuffix(name, "_test.go") {
				ast.Inspect(src, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok {
						tested[k.Key+"/"+id.Name] = true
					}
					return true
				})
				continue
			}
			for _, d := range src.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
					built[k.Key+"/"+fn.Name.Name] = true
				}
			}
		}
	}
	return built, tested, nil
}

// catalogFaults skips waiting categories that have no entries.
func catalogFaults(repo fs.FS, cats []Category, es []Entry, waits map[string]bool, want int) ([]string, error) {
	built, tested, err := packages(repo, cats)
	if err != nil {
		return nil, err
	}
	var faults []string
	fault := func(format string, args ...any) { faults = append(faults, fmt.Sprintf(format, args...)) }
	shown, open := map[string]int{}, map[string]bool{}
	for i, e := range es {
		shown[e.Category+"/"+e.Name]++
		open[e.Category] = true
		if e.ID < 1 || e.ID > want || i > 0 && e.ID <= es[i-1].ID {
			fault("%s: ID %d out of order", e.Name, e.ID)
		}
	}
	all := true
	for _, k := range cats {
		if !waits[k.Key] {
			open[k.Key] = true
		}
		all = all && open[k.Key]
	}
	for name := range built {
		cat, _, _ := strings.Cut(name, "/")
		if open[cat] && shown[name] != 1 {
			fault("%s has %d gallery entries, want 1", name, shown[name])
		}
		if !tested[name] {
			fault("%s is never named in its package's tests", name)
		}
	}
	for name := range shown {
		if !built[name] {
			fault("entry %s names no exported component", name)
		}
	}
	if len(built) != want {
		fault("exported components = %d, want %d", len(built), want)
	}
	if all && len(es) != want {
		fault("entries = %d, want %d", len(es), want)
	}
	slices.Sort(faults)
	return faults, nil
}

func TestCatalogComplete(t *testing.T) {
	waits, err := waiting(demoFiles)
	if err != nil {
		t.Fatal(err)
	}
	faults, err := catalogFaults(os.DirFS(".."), Categories, Entries(), waits, components)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range faults {
		t.Error(f)
	}
	t.Logf("%d entries; %d of %d categories behind a build tag", len(Entries()), len(waits), len(Categories))
}

func TestCatalogFaults(t *testing.T) {
	file := func(src string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(src)} }
	repo := fstest.MapFS{
		"box/a.go":      file("package box\nfunc Lid() {}\nfunc Base() {}\nfunc hinge() {}\n"),
		"box/a_test.go": file("package box\nvar _, _ = Lid, Base\n"),
		"jar/a.go":      file("package jar\nfunc Cap() {}\n"),
		"jar/a_test.go": file("package jar\nvar _ = Cap\n"),
	}
	untested := fstest.MapFS{"box/a.go": repo["box/a.go"], "box/a_test.go": repo["box/a_test.go"], "jar/a.go": repo["jar/a.go"]}
	cats := []Category{{Key: "box"}, {Key: "jar"}}
	lid, base, lip := Entry{ID: 1, Name: "Lid", Category: "box"}, Entry{ID: 2, Name: "Base", Category: "box"}, Entry{ID: 3, Name: "Cap", Category: "jar"}
	at := func(e Entry, id int) Entry { e.ID = id; return e }
	both, jar := map[string]bool{"box": true, "jar": true}, map[string]bool{"jar": true}
	for _, tc := range []struct {
		name  string
		repo  fs.FS
		es    []Entry
		waits map[string]bool
		size  int
		want  []string
	}{
		{"complete", repo, []Entry{lid, base, lip}, nil, 3, nil},
		{"all wait", repo, nil, both, 3, nil},
		{"one waits", repo, []Entry{lid, base}, jar, 3, nil},
		{"built with its tag", repo, []Entry{lip}, both, 3, nil},
		{"none registered", repo, nil, nil, 3, []string{"box/Base has 0 gallery entries, want 1",
			"box/Lid has 0 gallery entries, want 1", "entries = 0, want 3", "jar/Cap has 0 gallery entries, want 1"}},
		{"half a waiting category", repo, []Entry{lid}, both, 3, []string{"box/Base has 0 gallery entries, want 1"}},
		{"untagged without entries", repo, []Entry{lip}, jar, 3, []string{"box/Base has 0 gallery entries, want 1",
			"box/Lid has 0 gallery entries, want 1", "entries = 1, want 3"}},
		{"twice", repo, []Entry{lid, base, at(lid, 3)}, jar, 3, []string{"box/Lid has 2 gallery entries, want 1"}},
		{"no component", repo, []Entry{lid, base, {ID: 3, Name: "Cork", Category: "jar"}}, nil, 3,
			[]string{"entry jar/Cork names no exported component", "jar/Cap has 0 gallery entries, want 1"}},
		{"same ID", repo, []Entry{lid, at(base, 1)}, jar, 3, []string{"Base: ID 1 out of order"}},
		{"ID past the end", repo, []Entry{lid, base, at(lip, 4)}, nil, 3, []string{"Cap: ID 4 out of order"}},
		{"component missing", repo, []Entry{lid, base, lip}, nil, 4, []string{"entries = 3, want 4", "exported components = 3, want 4"}},
		{"untested while waiting", untested, nil, both, 3, []string{"jar/Cap is never named in its package's tests"}},
		{"empty repo", fstest.MapFS{}, nil, both, 3, []string{"exported components = 0, want 3"}},
	} {
		got, err := catalogFaults(tc.repo, cats, tc.es, tc.waits, tc.size)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: faults %q, %v, want %q", tc.name, got, err, tc.want)
		}
	}
}

// Files behind a build tag reach the code panel too.
func TestDemoFilesEmbedded(t *testing.T) {
	files, err := fs.Glob(os.DirFS("."), "demos*.go")
	if err != nil {
		t.Fatal(err)
	}
	waits, err := waiting(demoFiles)
	if err != nil {
		t.Fatal(err)
	}
	demos, tagged := 0, 0
	for _, name := range files {
		disk, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := fs.ReadFile(demoFiles, name); err != nil || !bytes.Equal(got, disk) {
			t.Errorf("%s is not embedded as it is: %v", name, err)
		}
		src, err := parser.ParseFile(token.NewFileSet(), name, disk, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range src.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || !strings.HasPrefix(fn.Name.Name, "demo") {
				continue
			}
			demos++
			if bytes.HasPrefix(disk, []byte("//go:build ")) {
				tagged++
			}
			if !strings.HasPrefix(codes[fn.Name.Name], "func "+fn.Name.Name+"(") {
				t.Errorf("%s: no source for %s", name, fn.Name.Name)
			}
		}
	}
	if demos < components || len(waits) > 0 && tagged == 0 {
		t.Errorf("saw %d demos, %d behind tags, want %d demos", demos, tagged, components)
	}
	t.Logf("%d demos in %d files, %d of them behind a build tag", demos, len(files), tagged)
}
