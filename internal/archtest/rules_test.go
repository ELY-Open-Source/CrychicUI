// Package archtest checks the project's import, file and component rules.
package archtest

import (
	"bytes"
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const module = "github.com/ELY-Open-Source/CrychicUI"

// uitest holds test helpers, open to every test.
const uitest = "internal/uitest"

const (
	ruleParse    = "parse"
	ruleEmpty    = "empty"
	ruleLength   = "length"
	ruleComment  = "comment"
	ruleTodo     = "todo"
	ruleTier     = "tier"
	ruleAudio    = "audio"
	ruleOneEach  = "one per file"
	ruleFileName = "file name"
	ruleContext  = "context"
	rulePointer  = "pointer"
	ruleOptions  = "options"
	ruleResult   = "result"
	ruleChain    = "chain"
)

// rules lists every rule; each needs a failing case.
var rules = []string{ruleParse, ruleEmpty, ruleLength, ruleComment, ruleTodo, ruleTier, ruleAudio, ruleOneEach,
	ruleFileName, ruleContext, rulePointer, ruleOptions, ruleResult, ruleChain}

const (
	leftover = "TODO(mygo 1.0)"
	maxLines = 500
	maxWords = 10
)

// finding is a broken rule; no file means the directory.
type finding struct{ rule, file, text string }

// A test may import uitest from any tier.
var tiers = map[string]int{"sound": 0, "icon": 0, "kit": 1, uitest: 1, "gallery": 6, "cmd/gallery": 7}

func init() {
	for t, pkgs := range map[int]string{
		2: "layout typography button display",
		3: "input choice feedback motion fx",
		4: "form datetime color navigation overlay data chart media diagram",
		5: "chat agent code files shop finance dashboard schedule project mail social account devtools game " +
			"learn health home marketing content desktop geo",
	} {
		for _, p := range strings.Fields(pkgs) {
			tiers[p] = t
		}
	}
}

func isCategory(dir string) bool { t := tiers[dir]; return t >= 2 && t <= 5 }

func isTest(file string) bool { return strings.HasSuffix(file, "_test.go") }

// source is a parsed Go file, or a document's block.
type source struct {
	file string
	ast  *ast.File
}

// checkDir runs every rule on one directory's files.
func checkDir(dir string, files map[string][]byte) []finding {
	var bad []finding
	var code, docs []source
	fset, comments := token.NewFileSet(), 0
	for _, file := range sortedKeys(files) {
		src := files[file]
		bad = append(bad, checkLength(file, src)...)
		switch path.Ext(file) {
		case ".go":
			f, err := parser.ParseFile(fset, file, src, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				bad = append(bad, finding{ruleParse, file, err.Error()})
				continue
			}
			comments += len(f.Comments)
			code = append(code, source{file, f})
			bad = append(bad, checkComments(fset, file, f)...)
		case ".md":
			blocks, errs := goBlocks(fset, file, src)
			docs, bad = append(docs, blocks...), append(bad, errs...)
		}
	}
	_, tiered := tiers[dir]
	if (tiered || len(code) > 0) && comments == 0 {
		bad = append(bad, finding{ruleEmpty, "", "no comment read"})
	}
	if dir != "internal/archtest" {
		for _, s := range code {
			bad = append(bad, checkImports(dir, s)...)
		}
	}
	if isCategory(dir) {
		bad = append(bad, checkComponents(code)...)
	}
	chained, calls := checkChains(fset, dir, slices.Concat(code, docs))
	bad = append(bad, chained...)
	if calls == 0 && (dir == "gallery" || dir == ".") {
		bad = append(bad, finding{ruleEmpty, "", "no call of a component read"})
	}
	return bad
}

func sortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// checkLength keeps text files short; lock files are exempt.
func checkLength(file string, src []byte) []finding {
	if base := path.Base(file); base == "go.sum" || base == "package-lock.json" {
		return nil
	}
	if !utf8.Valid(src) || bytes.IndexByte(src, 0) >= 0 {
		return nil
	}
	n := bytes.Count(src, []byte("\n"))
	if len(src) > 0 && src[len(src)-1] != '\n' {
		n++
	}
	if n < maxLines {
		return nil
	}
	return []finding{{ruleLength, file, fmt.Sprintf("%d lines, want under %d", n, maxLines)}}
}

// checkImports enforces downward imports between module packages.
func checkImports(dir string, s source) []finding {
	from, ok := tiers[dir]
	if !ok {
		return []finding{{ruleTier, s.file, dir + " is in no tier"}}
	}
	var bad []finding
	for _, im := range s.ast.Imports {
		p := importPath(im)
		if p == "github.com/egoist/mygo/audio" && dir != "sound" {
			bad = append(bad, finding{ruleAudio, s.file, "imports audio; play through sound"})
		}
		rel, ok := strings.CutPrefix(p, module+"/")
		if !ok {
			continue
		}
		if rel == uitest {
			if !isTest(s.file) {
				bad = append(bad, finding{ruleTier, s.file, "imports " + uitest + " outside a test"})
			}
			continue
		}
		if to, known := tiers[rel]; !known || to >= from {
			bad = append(bad, finding{ruleTier, s.file, fmt.Sprintf("%s (tier %d) imports %s", dir, from, rel)})
		}
	}
	return bad
}

func importPath(im *ast.ImportSpec) string {
	p, err := strconv.Unquote(im.Path.Value)
	if err != nil {
		panic(fmt.Sprintf("archtest: import %s: %v", im.Path.Value, err))
	}
	return p
}

// checkComments allows one line of ten words, no leftovers.
func checkComments(fset *token.FileSet, file string, f *ast.File) []finding {
	var bad []finding
	add := func(rule string, c *ast.Comment, text string) {
		bad = append(bad, finding{rule, file, fmt.Sprintf("line %d: %s", fset.Position(c.Pos()).Line, text)})
	}
	for _, g := range f.Comments {
		lines := 0
		for _, c := range g.List {
			if strings.HasPrefix(c.Text, "//go:") {
				continue
			}
			lines++
			body := strings.TrimPrefix(strings.TrimPrefix(c.Text, "//"), "/*")
			if strings.Contains(c.Text, leftover) {
				add(ruleTodo, c, leftover+" remains")
			}
			if lines == 2 || strings.Contains(c.Text, "\n") {
				add(ruleComment, c, "comment spans lines")
			}
			if n := len(strings.Fields(strings.TrimSuffix(body, "*/"))); n > maxWords {
				add(ruleComment, c, fmt.Sprintf("comment has %d words", n))
			}
		}
	}
	return bad
}
