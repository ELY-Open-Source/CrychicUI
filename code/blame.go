package code

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	blameBase = s.Of(across, s.Gap(8), s.Padding(0, 12, 0, 0))
	blameWho  = s.Of(across, fixed, s.Width(144), s.Gap(6), s.Padding(3, 0))
)

// BlameLine is one line of blame.
type BlameLine struct {
	Author, Text string
	At           time.Time
}

// BlameOptions tune a Blame.
type BlameOptions struct {
	// Lang highlights the code; empty leaves it plain.
	Lang      string
	FormatAge func(age time.Duration) string
}

// Blame shows code beside who changed each line and when.
func Blame(label string, lines []BlameLine, o BlameOptions) ui.Element {
	if label == "" || len(lines) == 0 {
		panic(fmt.Sprintf("code: Blame %q needs a label and lines", label))
	}
	oldest, newest := lines[0].At, lines[0].At
	texts := make([]string, len(lines))
	for i, l := range lines {
		if l.Author == "" || l.At.IsZero() {
			panic(fmt.Sprintf("code: Blame %q needs an author and time in every line", label))
		}
		if l.At.Before(oldest) {
			oldest = l.At
		}
		if l.At.After(newest) {
			newest = l.At
		}
		texts[i] = l.Text
	}
	if o.FormatAge == nil {
		o.FormatAge = age
	}
	c := ui.Current()
	span := newest.Sub(oldest)
	toks := tokenize(o.Lang, texts)
	width := s.Width(kit.Space(2 * float32(len(strconv.Itoa(len(lines))))))
	root := ui.Column().Style(surface, rounded()).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		arrive := kit.Stagger()
		for i, l := range lines {
			first := i == 0 || lines[i-1].Author != l.Author || !lines[i-1].At.Equal(l.At)
			heat := float32(1)
			if span > 0 {
				heat = float32(l.At.Sub(oldest)) / float32(span)
			}
			row := ui.Row().BaseStyle(blameBase).Style(fill)
			if first && i > 0 {
				row.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
			}
			arrive(row).Children(func() {
				ui.Box().Style(s.Width(3), s.AlignSelf(s.Stretch), fixed, s.Background(s.Palette.Accent.Alpha(0.15+0.85*heat)))
				ui.Row().BaseStyle(blameWho).Children(func() {
					if !first {
						return
					}
					display.Avatar(l.Author, nil).Style(square(20), font(0.55))
					ui.Text(l.Author).Style(grows, single, font(0.75))
					kit.Muted(o.FormatAge(c.Now().Sub(l.At))).Style(fixed, font(0.7))
				})
				kit.Numeric(strconv.Itoa(i+1)).Style(numText, font(0.75), width)
				codeLine(toks[i]).Style(single)
			})
		}
	})
}
