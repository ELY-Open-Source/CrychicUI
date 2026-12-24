package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

const uiPath = "github.com/egoist/mygo/ui"

// single names what holds one func each.
var single = map[string]bool{"OnClick": true, "OnHover": true, "OnPress": true, "OnPointerMove": true, "ObserveInput": true,
	"Draw": true, "DrawOver": true}

// makers return a new element, none of single set.
var makers = map[string][]string{
	uiPath: strings.Fields("Box Row Column ZStack Spacer ScrollView Button PrimaryButton ButtonBase Text Textf RichText Spans " +
		"Badge Form Fieldset RadioGroup Themed"),
	module + "/kit": strings.Fields("Card CardHead Chip Muted Numeric Slide"),
}

// passers return the element they are given first.
var passers = map[string][]string{module + "/kit": strings.Fields("Arrive Lift OnChange OnClick Press")}

// swept tells the directories whose code only uses components.
func swept(dir string) bool {
	top, _, _ := strings.Cut(dir, "/")
	return slices.Contains([]string{".", "cmd", "docs", "gallery"}, top)
}

// checkChains wants single set only where a maker's chain shows.
func checkChains(fset *token.FileSet, dir string, code []source) (bad []finding, calls int) {
	if !swept(dir) {
		return nil, 0
	}
	groups := map[string][]source{}
	for _, s := range code {
		groups[s.ast.Name.Name] = append(groups[s.ast.Name.Name], s)
	}
	for _, name := range sortedKeys(groups) {
		c := newChains(fset, dir, groups[name])
		for _, s := range groups[name] {
			called, fields := map[ast.Expr]*ast.CallExpr{}, map[ast.Expr]bool{}
			ast.Inspect(s.ast, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ImportSpec:
					// kit.OnClick would go by its bare name.
					if n.Name != nil && n.Name.Name == "." && n.Path.Value == strconv.Quote(module+"/kit") {
						text := fmt.Sprintf("line %d: dot import of kit", fset.Position(n.Pos()).Line)
						bad = append(bad, finding{ruleChain, s.file, text})
					}
				case *ast.AssignStmt:
					for _, to := range n.Lhs {
						fields[ast.Unparen(to)] = true
					}
				case *ast.CallExpr:
					called[callee(n)] = n
				case *ast.SelectorExpr:
					if isCategory(strings.TrimPrefix(c.packageOf(n.X), module+"/")) {
						calls++
					}
					if single[n.Sel.Name] && !fields[n] && !c.allows(n, called[n]) {
						text := fmt.Sprintf("line %d: %s set on what no listed constructor made", fset.Position(n.Sel.Pos()).Line, n.Sel.Name)
						bad = append(bad, finding{ruleChain, s.file, text})
					}
				}
				return true
			})
		}
	}
	return bad, calls
}

// chains knows a package's names and its local variables' values.
type chains struct {
	pkg   *types.Package
	info  types.Info
	given map[types.Object][]ast.Expr
}

func newChains(fset *token.FileSet, dir string, code []source) *chains {
	c := &chains{given: map[types.Object][]ast.Expr{},
		info: types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}}
	files := make([]*ast.File, len(code))
	for i, s := range code {
		files[i] = s.ast
	}
	// Imports are not loaded, so type errors are expected.
	conf := types.Config{Error: func(error) {}}
	c.pkg, _ = conf.Check(dir, fset, files, &c.info)
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, to := range n.Lhs {
					c.give(to, n.Rhs, i)
				}
			case *ast.ValueSpec:
				for i, to := range n.Names {
					if n.Values != nil {
						c.give(to, n.Values, i)
					}
				}
			case *ast.RangeStmt:
				c.give(n.Key, nil, 0)
				c.give(n.Value, nil, 0)
			case *ast.UnaryExpr:
				// An element takes no operator but &.
				c.give(n.X, nil, 0)
			}
			return true
		})
	}
	return c
}

// give notes that to takes the ith value, if known.
func (c *chains) give(to ast.Expr, values []ast.Expr, i int) {
	id, _ := ast.Unparen(to).(*ast.Ident)
	if id == nil {
		return
	}
	if v, ok := c.object(id).(*types.Var); ok && v.Kind() == types.LocalVar {
		var value ast.Expr
		if i < len(values) {
			value = values[i]
		}
		c.given[v] = append(c.given[v], value)
	}
}

// allows judges one of single; call is nil without one.
func (c *chains) allows(sel *ast.SelectorExpr, call *ast.CallExpr) bool {
	from, on := c.packageOf(sel.X), sel.X
	switch {
	case from != "" && !slices.Contains(passers[from], sel.Sel.Name):
		// Only other modules have such funcs, as image/draw's Draw.
		return !strings.HasPrefix(from, module+"/")
	case call == nil || c.isType(sel.X):
		return false
	case from != "" && len(call.Args) > 0:
		on = call.Args[0]
	case len(call.Args) != 1:
		return sel.Sel.Name == "Draw" // a chart's axis takes two
	}
	maker := c.maker(on)
	return maker != nil && slices.Contains(makers[c.packageOf(maker.X)], maker.Sel.Name)
}

// maker is the package's func that began e's chain.
func (c *chains) maker(e ast.Expr) *ast.SelectorExpr {
	e = c.root(e)
	if id, ok := e.(*ast.Ident); ok {
		if values := c.given[c.object(id)]; len(values) == 1 {
			e = c.root(values[0])
		}
	}
	if call, ok := e.(*ast.CallExpr); ok {
		sel, _ := callee(call).(*ast.SelectorExpr)
		return sel
	}
	return nil
}

// root drops a chain's methods and the passers around it.
func (c *chains) root(e ast.Expr) ast.Expr {
	for {
		e = ast.Unparen(e)
		call, ok := e.(*ast.CallExpr)
		if !ok {
			return e
		}
		sel, ok := callee(call).(*ast.SelectorExpr)
		if !ok {
			return e
		}
		from := c.packageOf(sel.X)
		switch {
		case from == "":
			e = sel.X
		case slices.Contains(passers[from], sel.Sel.Name) && len(call.Args) > 0:
			e = call.Args[0]
		default:
			return e
		}
	}
}

// isType tells the type in ui.Element.OnClick(e, fn).
func (c *chains) isType(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.InterfaceType, *ast.StructType:
		return true
	case *ast.StarExpr:
		return c.isType(e.X)
	case *ast.IndexExpr:
		return c.isType(e.X)
	case *ast.IndexListExpr:
		return c.isType(e.X)
	case *ast.SelectorExpr:
		return c.packageOf(e.X) == uiPath
	case *ast.Ident:
		o := c.object(e)
		_, ok := o.(*types.TypeName)
		return ok || o == nil && e.IsExported() // under a dot import
	}
	return false
}

// object is what id names, nil if nothing declares it.
func (c *chains) object(id *ast.Ident) types.Object {
	o := c.info.ObjectOf(id)
	if o == nil {
		// go/types may leave the variable of a range unresolved.
		_, o = c.pkg.Scope().Innermost(id.Pos()).LookupParent(id.Name, id.Pos())
	}
	return o
}

// packageOf is the import path that e names, or "".
func (c *chains) packageOf(e ast.Expr) string {
	id, ok := e.(*ast.Ident)
	if !ok {
		return ""
	}
	switch o := c.object(id).(type) {
	case *types.PkgName:
		return o.Imported().Path()
	case nil: // a document's block may leave its imports out
		if _, known := tiers[id.Name]; known {
			return module + "/" + id.Name
		}
		if id.Name == "ui" {
			return uiPath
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
