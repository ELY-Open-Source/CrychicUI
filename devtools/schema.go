package devtools

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Column is one table column; Default and Ref are optional.
type Column struct {
	Name, Type, Default, Ref string
	Nullable, Primary        bool
}

// SchemaOptions word the card; Count takes the column count.
type SchemaOptions struct{ Count, Null, Default string }

// Schema shows a table's columns and types.
func Schema[V ui.ListValue[Column]](table string, columns V, o SchemaOptions) ui.Element {
	read, name := listed[Column](columns), func(col Column) string { return col.Name }
	now := checked(func() []Column {
		all := read()
		if strings.TrimSpace(table) == "" || len(all) == 0 {
			panic(fmt.Sprintf("devtools: Schema %q needs a table name and columns", table))
		}
		for _, col := range all {
			if strings.TrimSpace(col.Type) == "" {
				panic(fmt.Sprintf("devtools: Schema %q column %q needs a type", table, col.Name))
			}
		}
		unique("Schema", column(all, name))
		return all
	})
	def(&o.Count, "%d columns")
	def(&o.Null, "NULL")
	def(&o.Default, "default %s")
	return card(ui.RoleList).Children(func() {
		kit.CardHead("table-2", table, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Count, len(now.Get())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Padding(6)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, name, func(k string, col func() Column) {
				arrive(hoverRow(across, s.Gap(10), s.Padding(8))).Children(func() { schemaRow(k, col, o) })
			})
		})
	})
}

// schemaRow is a column's key mark, name and type.
func schemaRow(name string, col func() Column, o SchemaOptions) {
	ref := func() string { return col().Ref }
	ui.Box().Style(s.Size(16), kept).Children(func() {
		ui.Show(func() bool { return col().Primary }, func() {
			glyph("key-round", 16).Style(s.TextColor(s.Palette.Warning))
		}, func() {
			given(ref, func() { glyph("link", 16).Style(s.TextColor(s.Palette.Accent)) })
		})
	})
	ui.Column().BaseStyle(wordBase).Style(flexible).Children(func() {
		ui.Text(name).Style(mono, rem(0.8), bold, fullLine)
		preset := func() string { return col().Default }
		given(func() string { return ref() + preset() }, func() {
			ui.Box().BaseStyle(metaBase).Style(filled).Children(func() {
				given(ref, func() {
					glyph("arrow-right", 12).Style(s.TextColor(s.Palette.Accent))
					ui.Text(ref).Style(mono, rem(0.7), thin, s.TextColor(s.Palette.Accent))
				})
				given(preset, func() {
					kit.Muted(func() string { return fmt.Sprintf(o.Default, preset()) }).Style(mono, rem(0.7), thin)
				})
			})
		})
	})
	ui.Show(func() bool { return col().Nullable }, func() {
		ui.Box().BaseStyle(s.Padding(1, 5)).Style(kept, s.Radius(kit.Radius(0.6)), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
			Children(func() { kit.Muted(o.Null).Style(mono, rem(0.62), kept) })
	})
	tag(func() string { return col().Type }, always(s.Palette.Accent), 0.1, 0.7, 120)
}
