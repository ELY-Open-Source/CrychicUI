package data

import (
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CSVPreviewOptions tune a CSVPreview.
type CSVPreviewOptions struct {
	// Header names the switch; Column takes the number.
	Header, Column, Empty string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// csvText is parsed CSV, or why it did not parse.
type csvText struct {
	recs [][]string
	err  error
}

// CSVPreview tables CSV text; a switch sets the header.
func CSVPreview[T ui.StringValue](label string, text T, header *ui.Signal[bool], o CSVPreviewOptions) ui.Element {
	read := str(text)
	if label == "" || header == nil || read == nil {
		panic("data: CSVPreview needs a label and a header switch")
	}
	checkHeight(o.Height)
	def(&o.Header, "First row is a header")
	def(&o.Column, "Column %d")
	def(&o.Empty, "No rows")
	parsed := ui.NewMemoFunc(func() csvText {
		recs, err := csv.NewReader(strings.NewReader(read())).ReadAll()
		kit.Log("CSVPreview", "parsed", "rows", len(recs), "failed", err != nil)
		return csvText{recs, err}
	}, nil)
	root := ui.Column().BaseStyle(s.Gap(12)).Style(filled).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		choice.Toggle(o.Header, header).OnChange(func() {
			root.SetChanged()
			kit.Log("CSVPreview", "header", "on", header.Peek())
		})
		type shape struct {
			text   string
			header bool
		}
		ui.DynamicOn(func() shape { return shape{read(), header.Get()} }, func(now shape) {
			at := ui.Untrack(parsed.Get)
			switch {
			case at.err != nil:
				ui.Text(at.err.Error()).Style(s.TextColor(s.Palette.Danger))
			case len(at.recs) == 0:
				kit.Muted(o.Empty)
			default:
				csvTable(label, at.recs, now.header, o)
			}
		})
	})
}

// csvRow is a record; its place is its ID.
type csvRow struct {
	at    int
	cells []string
}

func csvTable(label string, recs [][]string, header bool, o CSVPreviewOptions) {
	var cols []Column
	for i, name := range recs[0] {
		if !header || name == "" {
			name = fmt.Sprintf(o.Column, i+1)
		}
		cols = append(cols, Column{Title: name})
	}
	var rows []csvRow
	for i, cells := range recs {
		if i > 0 || !header {
			rows = append(rows, csvRow{i, cells})
		}
	}
	box := table(label).Style(fading)
	box.Children(func() {
		head(slots(cols), nil)
		f := follow(who("CSVPreview", label), "", rows, func(r csvRow) int { return r.at }, nil)
		body(box, label, f, o.Height, func(r csvRow) ui.Element {
			return line(slots(cols), nil, func(col int) { ui.Text(r.cells[col]).Style(single) }).Style(tinting)
		})
	})
}
