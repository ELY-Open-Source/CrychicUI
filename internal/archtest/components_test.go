package archtest

import (
	"fmt"
	"go/ast"
	"path"
	"strings"
	"unicode"
)

// handles are types a component may take by pointer.
var handles = map[string]bool{
	"ui.Signal": true, "ui.Memo": true, "ui.Store": true, "ui.Set": true, "ui.Bitmap": true,
	"ui.ScrollState": true, "ui.Router": true, "ui.Route": true, "editor.State": true, "editor.DiffState": true, "richtext.Document": true,
	"time.Location": true,
}

// rootless are ui's calls that return no element.
var rootless = map[string]bool{"ui.Dialog": true, "ui.DialogBase": true, "ui.DialogFor": true, "ui.AlertDialog": true,
	"ui.ToastViewportBase": true}

// checkComponents enforces one component per file and its API.
func checkComponents(code []source) []finding {
	var bad []finding
	noRoot, components := rootlessFuncs(code), 0
	for _, s := range code {
		if isTest(s.file) {
			continue
		}
		var names []string
		for _, d := range s.ast.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil || !d.Name.IsExported() {
					continue
				}
				names = append(names, d.Name.Name)
				bad = append(bad, checkSignature(s.file, d, noRoot)...)
			case *ast.GenDecl:
				bad = append(bad, checkFields(s.file, d)...)
			}
		}
		components += len(names)
		if len(names) > 1 {
			bad = append(bad, finding{ruleOneEach, s.file, fmt.Sprintf("%d components %v", len(names), names)})
		} else if len(names) == 1 && path.Base(s.file) != snake(names[0])+".go" {
			bad = append(bad, finding{ruleFileName, s.file, fmt.Sprintf("holds %s, want %s.go", names[0], snake(names[0]))})
		}
	}
	if components == 0 {
		bad = append(bad, finding{ruleEmpty, "", "no component read"})
	}
	return bad
}

func checkSignature(file string, fn *ast.FuncDecl, dialogs map[string]bool) []finding {
	var bad []finding
	name, ps := fn.Name.Name, fn.Type.Params.List
	add := func(rule, text string) { bad = append(bad, finding{rule, file, name + " " + text}) }
	for i, p := range ps {
		bad = append(bad, checkType(file, name, p.Type)...)
		if _, ok := p.Type.(*ast.Ellipsis); ok {
			add(ruleOptions, "must not be variadic")
			continue
		}
		ts := typeString(p.Type)
		if !strings.HasSuffix(base(ts), "Options") {
			continue
		}
		last := ps[len(ps)-1]
		beforeContent := i == len(ps)-2 && typeString(last.Type) == "func()" && len(last.Names) == 1
		if base(ts) != name+"Options" || len(p.Names) > 1 || i != len(ps)-1 && !beforeContent {
			add(ruleOptions, "must end in one "+name+"Options, before any content func()")
		}
	}
	rs := fn.Type.Results
	if rs.NumFields() == 0 {
		if !dialogs[name] {
			add(ruleResult, "must return ui.Element, as its root is no dialog")
		}
		return bad
	}
	for _, r := range rs.List {
		if ts := typeString(r.Type); ts != "ui.Element" {
			add(ruleResult, "must return only ui.Element, not "+ts)
			return bad
		}
	}
	if rs.NumFields() > 1 && (len(rs.List[0].Names) == 0 || rs.List[0].Names[0].Name != "root") {
		add(ruleResult, "must name its results, root first")
	}
	return bad
}

// checkFields applies the parameter rules to exported fields.
func checkFields(file string, d *ast.GenDecl) []finding {
	var bad []finding
	for _, spec := range d.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok || !ts.Name.IsExported() {
			continue
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			continue
		}
		for _, f := range st.Fields.List {
			// A tree type may point to itself.
			if star, ok := f.Type.(*ast.StarExpr); ok && typeString(star.X) == ts.Name.Name {
				continue
			}
			for _, n := range f.Names {
				if n.IsExported() {
					bad = append(bad, checkType(file, ts.Name.Name+"."+n.Name, f.Type)...)
				}
			}
		}
	}
	return bad
}

// checkType finds contexts and value pointers anywhere in e.
func checkType(file, owner string, e ast.Expr) []finding {
	var bad []finding
	ast.Inspect(e, func(n ast.Node) bool {
		star, ok := n.(*ast.StarExpr)
		if !ok {
			return true
		}
		ts := typeString(star.X)
		switch {
		case ts == "ui.Context":
			bad = append(bad, finding{ruleContext, file, owner + " takes *ui.Context; call ui.Current() inside"})
		case !handles[base(ts)]:
			bad = append(bad, finding{rulePointer, file, fmt.Sprintf("%s takes *%s, want *ui.Signal[%s]", owner, ts, ts)})
		}
		return true
	})
	return bad
}

// rootlessFuncs names the functions whose root returns nothing.
func rootlessFuncs(code []source) map[string]bool {
	found := map[string]bool{}
	for again := true; again; {
		again = false
		for _, s := range code {
			for _, d := range s.ast.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if ok && fn.Recv == nil && fn.Body != nil && !found[fn.Name.Name] && lacksRoot(fn.Body, found) {
					found[fn.Name.Name], again = true, true
				}
			}
		}
	}
	return found
}

// lacksRoot skips nested funcs: a dialog there is no root.
func lacksRoot(body *ast.BlockStmt, found map[string]bool) bool {
	lacks := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			name := base(typeString(n.Fun))
			lacks = lacks || rootless[name] || found[name]
		}
		return true
	})
	return lacks
}

// base drops type arguments: AOptions[K] is AOptions.
func base(ts string) string { name, _, _ := strings.Cut(ts, "["); return name }

func typeString(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.ParenExpr:
		return typeString(t.X)
	case *ast.StarExpr:
		return "*" + typeString(t.X)
	case *ast.SelectorExpr:
		return typeString(t.X) + "." + t.Sel.Name
	case *ast.IndexExpr:
		return typeString(t.X) + "[" + typeString(t.Index) + "]"
	case *ast.IndexListExpr:
		args := make([]string, len(t.Indices))
		for i, x := range t.Indices {
			args[i] = typeString(x)
		}
		return typeString(t.X) + "[" + strings.Join(args, ", ") + "]"
	case *ast.ArrayType:
		if t.Len == nil {
			return "[]" + typeString(t.Elt)
		}
		return "[" + typeString(t.Len) + "]" + typeString(t.Elt)
	case *ast.BasicLit:
		return t.Value
	case *ast.MapType:
		return "map[" + typeString(t.Key) + "]" + typeString(t.Value)
	case *ast.Ellipsis:
		return "..." + typeString(t.Elt)
	case *ast.FuncType:
		if t.Params.NumFields() == 0 && t.Results.NumFields() == 0 {
			return "func()"
		}
	}
	return fmt.Sprintf("%T", e)
}

// snake turns KPIGrid into kpi_grid.
func snake(s string) string {
	r := []rune(s)
	var b strings.Builder
	for i, c := range r {
		if i > 0 && unicode.IsUpper(c) {
			prev := r[i-1]
			endsAcronym := unicode.IsUpper(prev) && i+1 < len(r) && unicode.IsLower(r[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || endsAcronym {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(c))
	}
	return b.String()
}
