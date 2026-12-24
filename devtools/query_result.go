package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QueryResultOptions word the grid; Row and Rows take a count.
type QueryResultOptions struct {
	Title, Row, Rows, Empty, Null string
	Height                        float32
}

// result is a query's rows and its numeric columns.
type result struct {
	columns []string
	rows    []resultRow
	numeric []bool
	elapsed time.Duration
}

// resultRow is a row at its place in the result.
type resultRow struct {
	at    int
	cells []string
}

// QueryResult is a result grid with count and time.
func QueryResult[C ui.ListValue[string], V ui.ListValue[[]string]](columns C, rows V, elapsed func() time.Duration, o QueryResultOptions) ui.Element {
	def(&o.Title, "Result")
	null := o.Null
	def(&null, "NULL")
	heads, read, spent := listed[string](columns), listed[[]string](rows), orBad(elapsed)
	now := checked(func() result {
		v := result{columns: heads(), elapsed: spent()}
		if len(v.columns) == 0 || v.elapsed < 0 || !(o.Height >= 0) {
			panic(fmt.Sprintf("devtools: QueryResult %q needs columns and a non-negative time", o.Title))
		}
		for i, r := range read() {
			if len(r) != len(v.columns) {
				panic(fmt.Sprintf("devtools: QueryResult %q row %d has %d cells for %d columns", o.Title, i, len(r), len(v.columns)))
			}
			v.rows = append(v.rows, resultRow{i, r})
		}
		// A column is numeric when every non-null cell parses.
		v.numeric = make([]bool, len(v.columns))
		for j := range v.numeric {
			v.numeric[j] = len(v.rows) > 0
			for _, r := range v.rows {
				if _, err := strconv.ParseFloat(r.cells[j], 64); err != nil && r.cells[j] != null {
					v.numeric[j] = false
				}
			}
		}
		return v
	})
	def(&o.Row, "%s row")
	def(&o.Rows, "%s rows")
	def(&o.Empty, "No rows")
	number, high := numbers(), kit.Space(68)
	if o.Height > 0 {
		head := kit.Space(8)
		high = func() float32 { return o.Height + head() }
	}
	return card(ui.RoleGroup).Children(func() {
		kit.CardHead("table", o.Title, func() {
			ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
				glyph("timer", 12).Style(muted)
				kit.Muted(func() string { return took(now.Get().elapsed) }).Style(mono, rem(0.7), kept)
			})
			kit.Chip(func() string {
				n := len(now.Get().rows)
				if n == 1 {
					return fmt.Sprintf(o.Row, number(1))
				}
				return fmt.Sprintf(o.Rows, number(int64(n)))
			}, s.Palette.Accent)
		})
		// Table columns are fixed; new ones need another table.
		ui.DynamicOn(func() string { return fmt.Sprintf("%q %v", now.Get().columns, now.Get().numeric) }, func(string) {
			resultTable(now, null, high, o)
		})
		ui.Show(func() bool { return len(now.Get().rows) == 0 }, func() { empty("table", o.Empty) })
	})
}

// resultTable is the grid for the columns there are now.
func resultTable(now *ui.Memo[result], null string, high func() float32, o QueryResultOptions) {
	v := now.Peek()
	columns := make([]ui.TableColumn, len(v.columns))
	for j, name := range v.columns {
		columns[j] = ui.TableColumn{Title: name, ID: strconv.Itoa(j), MinWidth: 80, Fixed: true}
		if v.numeric[j] {
			columns[j].Align = s.End
		}
	}
	ui.Table(func() []resultRow { return now.Get().rows }, func(r resultRow) int { return r.at }, columns, func(r resultRow, j int) {
		text := ui.Text(r.cells[j]).Style(mono, rem(0.72), thin)
		switch {
		case r.cells[j] == null:
			text.Style(s.TextColor(s.Palette.TextMuted.Alpha(0.7)))
		case v.numeric[j]:
			text.Style(s.TextColor(s.Palette.Accent))
		}
	}).Label(o.Title).CellsStyle(ui.CellsStyle{Stripe: s.Palette.SurfaceHover.Alpha(0.35)}).
		Style(filled, s.MaxHeight(high))
}
