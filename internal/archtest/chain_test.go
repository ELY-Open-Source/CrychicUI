package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// single names the events that hold one func each.
var single = map[string]bool{"OnClick": true, "OnHover": true, "OnPress": true}

// checkChains finds single events set on library elements.
func checkChains(fset *token.FileSet, dir string, code []source) (bad []finding, calls int) {
	groups := map[string][]source{}
	for _, s := range code {
		groups[s.ast.Name.Name] = append(groups[s.ast.Name.Name], s)
	}
	for _, name := range sortedKeys(groups) {
		c := newChains(fset, dir, groups[name])
		for _, s := range groups[name] {
			ast.Inspect(s.ast, func(n ast.Node) bool {
				var event string
				switch n := n.(type) {
				case *ast.SelectorExpr:
					if single[n.Sel.Name] && c.library(n.X) {
						event = n.Sel.Name
					}
				case *ast.CallExpr:
					if c.component(callee(n)) {
						calls++
					}
					if sel, ok := callee(n).(*ast.SelectorExpr); ok && single[sel.Sel.Name] && c.isKit(sel.X) &&
						len(n.Args) > 0 && c.library(n.Args[0]) {
						event = "kit." + sel.Sel.Name
					}
				}
				if event != "" {
					at := fmt.Sprintf("line %d: ", fset.Position(n.Pos()).Line)
					bad = append(bad, finding{ruleChain, s.file, at + event + " replaces a component's own; pass it a func"})
				}
				return true
			})
		}
	}
	return bad, calls
}

// chains knows which names of a package hold library elements.
type chains struct {
	dir  string
	info types.Info
	held map[types.Object]bool
}

func newChains(fset *token.FileSet, dir string, code []source) *chains {
	c := &chains{dir: dir, held: map[types.Object]bool{},
		info: types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}}
	files := make([]*ast.File, len(code))
	for i, s := range code {
		files[i] = s.ast
	}
	// Imports are not loaded, so type errors are expected.
	conf := types.Config{Error: func(error) {}}
	conf.Check(dir, fset, files, &c.info)
	for before := -1; before != len(c.held); {
		before = len(c.held)
		for _, f := range files {
			ast.Inspect(f, c.follow)
		}
	}
	return c
}

// follow marks variables and functions that hold library elements.
func (c *chains) follow(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		c.assign(n.Lhs, n.Rhs)
	case *ast.ValueSpec:
		names := make([]ast.Expr, len(n.Names))
		for i, id := range n.Names {
			names[i] = id
		}
		c.assign(names, n.Values)
	case *ast.RangeStmt:
		if id, ok := n.Value.(*ast.Ident); ok && c.library(n.X) {
			c.hold(id)
		}
	case *ast.FuncDecl:
		if n.Body != nil && c.returns(n.Type, n.Body) {
			c.hold(n.Name)
		}
	}
	return true
}

func (c *chains) assign(names, values []ast.Expr) {
	for i, name := range names {
		if len(values) == 1 {
			i = 0
		}
		if id, ok := name.(*ast.Ident); ok && i < len(values) && c.library(values[i]) {
			c.hold(id)
		}
	}
}

func (c *chains) hold(id *ast.Ident) {
	if o := c.info.ObjectOf(id); o != nil {
		c.held[o] = true
	}
}

func (c *chains) returns(t *ast.FuncType, body *ast.BlockStmt) bool {
	if t.Results != nil {
		for _, r := range t.Results.List {
			for _, id := range r.Names {
				if c.library(id) {
					return true
				}
			}
		}
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			for _, r := range n.Results {
				found = found || c.library(r)
			}
		}
		return true
	})
	return found
}

// library reports whether e is, makes or lists library elements.
func (c *chains) library(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return c.library(e.X)
	case *ast.Ident:
		o := c.info.ObjectOf(e)
		return o != nil && c.held[o]
	case *ast.FuncLit:
		return c.returns(e.Type, e.Body)
	case *ast.IndexExpr:
		return c.library(e.X)
	case *ast.CompositeLit:
		_, list := e.Type.(*ast.ArrayType)
		return list && slices.ContainsFunc(e.Elts, c.library)
	case *ast.CallExpr:
		fn := callee(e)
		if c.component(fn) {
			return true
		}
		sel, ok := fn.(*ast.SelectorExpr)
		if !ok {
			return c.library(fn)
		}
		// kit's helpers return the element they are given.
		if c.isKit(sel.X) {
			return len(e.Args) > 0 && c.library(e.Args[0])
		}
		return c.library(sel.X)
	}
	return false
}

// component reports whether fn names a category's exported function.
func (c *chains) component(fn ast.Expr) bool {
	switch fn := fn.(type) {
	case *ast.SelectorExpr:
		return isCategory(c.imported(fn.X))
	case *ast.Ident:
		o, ok := c.info.ObjectOf(fn).(*types.Func)
		return ok && fn.IsExported() && isCategory(c.dir) && o.Signature().Recv() == nil
	}
	return false
}

func (c *chains) isKit(e ast.Expr) bool { return c.imported(e) == "kit" }

// imported is the module directory that e names, or "".
func (c *chains) imported(e ast.Expr) string {
	id, ok := e.(*ast.Ident)
	if !ok {
		return ""
	}
	switch o := c.info.ObjectOf(id).(type) {
	case nil: // a document's block may leave its imports out
		return id.Name
	case *types.PkgName:
		if rel, ok := strings.CutPrefix(o.Imported().Path(), module+"/"); ok {
			return rel
		}
	}
	return ""
}

// callee drops parentheses and type arguments.
func callee(call *ast.CallExpr) ast.Expr {
	fn := ast.Unparen(call.Fun)
	switch t := fn.(type) {
	case *ast.IndexExpr:
		return ast.Unparen(t.X)
	case *ast.IndexListExpr:
		return ast.Unparen(t.X)
	}
	return fn
}

// goBlocks parses the Go code blocks of a Markdown document.
func goBlocks(fset *token.FileSet, file string, src []byte) (blocks []source, bad []finding) {
	var block []string
	start := 0
	for i, line := range strings.Split(string(src), "\n") {
		text := strings.TrimSpace(line)
		switch {
		case start == 0 && text == "```go":
			start, block = i+1, nil
		case start > 0 && text == "```":
			f, err := parseBlock(fset, file, start, strings.Join(block, "\n"))
			if err != nil {
				bad = append(bad, finding{ruleParse, file, fmt.Sprintf("Go block at line %d: %v", start, err)})
			} else {
				// One package each: blocks may repeat names.
				f.Name.Name = fmt.Sprintf("%s:%d", file, start)
				blocks = append(blocks, source{file, f})
			}
			start = 0
		case start > 0:
			block = append(block, line)
		}
	}
	if start > 0 {
		bad = append(bad, finding{ruleParse, file, fmt.Sprintf("Go block at line %d never ends", start)})
	}
	return blocks, bad
}

// parseBlock takes a file, declarations or statements after line start.
func parseBlock(fset *token.FileSet, file string, start int, src string) (*ast.File, error) {
	parse := func(head, tail string) (*ast.File, error) {
		// Blank lines keep the document's line numbers.
		text := strings.Repeat("\n", start-1) + head + "\n" + src + tail
		return parser.ParseFile(fset, file, text, parser.ParseComments|parser.SkipObjectResolution)
	}
	if strings.HasPrefix(strings.TrimSpace(src), "package ") {
		return parse("", "")
	}
	if f, err := parse("package doc", ""); err == nil {
		return f, nil
	}
	return parse("package doc; func _() {", "\n}")
}
