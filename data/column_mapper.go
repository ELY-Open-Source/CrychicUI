package data

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColumnMapperOptions tune a ColumnMapper.
type ColumnMapperOptions struct {
	// Skip names leaving a column unmapped.
	Skip string
	// Map names a column's menu; it takes the column.
	Map string
}

// ColumnMapper maps source columns to fields; "" skips one.
func ColumnMapper(label string, sources, fields []string, mapping *ui.Signal[[]string], o ColumnMapperOptions) ui.Element {
	name := who("ColumnMapper", label)
	bad := name + " needs sources, fields and a mapping per source"
	if label == "" || len(sources) == 0 || len(fields) == 0 || mapping == nil {
		panic(bad)
	}
	needs(bad, func() bool { return len(mapping.Get()) == len(sources) })
	unique("ColumnMapper", label, sources, same)
	unique("ColumnMapper", label, fields, same)
	def(&o.Skip, "Skip")
	def(&o.Map, "Map %s")
	if slices.Contains(fields, o.Skip) {
		panic(fmt.Sprintf("%s fields cannot include %q", name, o.Skip))
	}
	check := func() {
		for _, m := range mapping.Get() {
			if m != "" && !slices.Contains(fields, m) {
				panic(fmt.Sprintf("%s maps to %q, not a field", name, m))
			}
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
	options := append([]string{o.Skip}, fields...)
	root := ruledFrame(label)
	return root.Children(func() {
		for i, src := range sources {
			field := func() string {
				if now := mapping.Get(); i < len(now) {
					return now[i]
				}
				return ""
			}
			pick := mirror(func() string {
				if to := field(); to != "" {
					return to
				}
				return o.Skip
			})
			ui.Row().BaseStyle(rowBase, s.Padding(8, 12)).Style(filled).Children(func() {
				ui.Text(src).Style(restLine)
				glyph("arrow-right").Style(muted, snappy, s.When(func() bool { return field() != "" }, s.TextColor(s.Palette.Accent)))
				tip := fmt.Sprintf(o.Map, src)
				choice.Dropdown(tip, options, pick).Style(s.Width(kit.Space(44))).OnChange(func() {
					to := pick.Peek()
					if to == o.Skip {
						to = ""
					}
					next := slices.Clone(mapping.Peek())
					next[i] = to
					mapping.Set(next)
					root.SetChanged()
					n := 0
					for _, m := range next {
						if m != "" {
							n++
						}
					}
					kit.Log("ColumnMapper", "mapped", "index", i, "mapped", n)
				})
			})
		}
	})
}
