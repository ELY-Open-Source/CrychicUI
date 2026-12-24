package code

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SymbolKind is what a symbol is.
type SymbolKind uint8

// Symbol kinds.
const (
	SymFunc SymbolKind = iota
	SymType
	SymVar
	SymConst
	symbolKindCount
)

// Symbol is one symbol of a file.
type Symbol struct {
	ID   string
	Kind SymbolKind
	Name string
	Line int
}

func symbolID(sym Symbol) string { return sym.ID }

// OutlineOptions name the kind sections and word lines.
type OutlineOptions struct {
	Funcs, Types, Vars, Consts string
	// Line words a line, "%d" taking the number.
	Line string
}

var (
	outlineBase = s.Of(down, s.Gap(4))
	outlineHead = s.Of(flush, s.Gap(8), s.Padding(6, 8, 2, 8))
	outlineRow  = s.Of(down, s.Padding(4, 8))
)

// Outline lists a file's symbols in sections by kind.
func Outline[V ui.ListValue[Symbol]](label string, symbols V, selected *ui.Signal[string], o OutlineOptions) ui.Element {
	bad := fmt.Sprintf("code: Outline %q needs a label, symbols and a choice or -1", label)
	read := kit.List[Symbol](symbols)
	if label == "" || read == nil || selected == nil {
		panic(bad)
	}
	items := func() []Symbol {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		for _, sym := range now {
			if sym.Kind >= symbolKindCount || sym.Name == "" || sym.Line < 1 {
				panic(fmt.Sprintf("code: Outline %q needs a kind, a name and a line", label))
			}
		}
		kit.Unique(now, symbolID, fmt.Sprintf("code: Outline %q", label))
		return now
	}
	oneOf(bad, items, symbolID, selected, true)
	def(&o.Funcs, "Functions")
	def(&o.Types, "Types")
	def(&o.Vars, "Variables")
	def(&o.Consts, "Constants")
	def(&o.Line, ":%d")
	names := [symbolKindCount]string{o.Funcs, o.Types, o.Vars, o.Consts}
	of := func(kind SymbolKind) []Symbol {
		var out []Symbol
		for _, sym := range items() {
			if sym.Kind == kind {
				out = append(out, sym)
			}
		}
		return out
	}
	kinds := func() []SymbolKind {
		var out []SymbolKind
		for _, kind := range []SymbolKind{SymType, SymFunc, SymVar, SymConst} {
			if len(of(kind)) > 0 {
				out = append(out, kind)
			}
		}
		return out
	}
	root := ui.Column().BaseStyle(outlineBase).Style(fill).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		arrive := kit.Stagger()
		ui.For(kinds, func(k SymbolKind) SymbolKind { return k }, func(kind SymbolKind) {
			ui.Column().BaseStyle(down).Style(fill).Children(func() {
				ui.Row().BaseStyle(outlineHead).Style(fill).Children(func() {
					kit.Muted(names[kind]).Style(bold, grows, single, font(0.7))
					kit.Numeric(func() string { return strconv.Itoa(len(of(kind))) }).Style(muted, font(0.7))
				})
				ui.For(func() []Symbol { return of(kind) }, symbolID, func(sym Symbol) {
					b, on := option(sym.Name, selected, sym.ID, outlineRow, s.Palette.Accent.Alpha(0.12), func() {
						choose(root, "Outline", "selected", selected, sym.ID, sound.Select, items, symbolID)
					})
					arrive(b).Children(func() {
						ui.Row().BaseStyle(rowFace).Style(fill).Children(func() {
							kindBadge(sym.Kind)
							ui.Text(sym.Name).Style(mono, grows, single, font(0.8), s.When(on, bold))
							kit.Muted(fmt.Sprintf(o.Line, sym.Line)).Style(hintMono, font(0.75))
						})
					})
				})
			})
		})
	})
}
