package datetime

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CronFieldOptions tune a CronField.
type CronFieldOptions struct {
	// Names label the five fields, minute first.
	Names [5]string
	// Every summarizes all stars; Invalid formats a bad field.
	Every, Invalid string
}

// cronRange bounds each cron field.
var cronRange = [5][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 6}}

// CronField edits five cron fields and summarizes them.
func CronField(label string, fields *ui.Signal[[5]string], o CronFieldOptions) ui.Element {
	if label == "" || fields == nil {
		panic("datetime: CronField needs a label and fields")
	}
	if o.Names == ([5]string{}) {
		o.Names = [5]string{"Minute", "Hour", "Day", "Month", "Weekday"}
	}
	def(&o.Every, "Every minute")
	def(&o.Invalid, "Check the %s field")
	bad := func() int {
		for i, f := range fields.Get() {
			if !cronValid(f, cronRange[i][0], cronRange[i][1]) {
				return i
			}
		}
		return -1
	}
	root := ui.Column().BaseStyle(s.Gap(8)).Style(start).Label(label)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		ui.Row().BaseStyle(side, s.Gap(8)).Children(func() {
			for i, name := range o.Names {
				ui.Column().BaseStyle(s.Gap(4)).Children(func() {
					kit.Muted(name).Style(s.FontSize(kit.Rem(0.75)))
					part, sync := mirror(func() string { return fields.Get()[i] })
					in := ui.TextInput(part).Label(name).Style(s.Width(kit.Space(16)))
					kit.OnChange(in, sound.Tick).OnChange(func() {
						next := fields.Peek()
						next[i] = part.Peek()
						fields.Set(next)
						root.SetChanged()
						sync()
						kit.Log("CronField", "edited", "field", i)
					})
				})
			}
		})
		fades(ui.Text(func() string {
			if i := bad(); i >= 0 {
				return fmt.Sprintf(o.Invalid, o.Names[i])
			}
			var parts []string
			for i, f := range fields.Get() {
				if f != "*" {
					parts = append(parts, o.Names[i]+" "+f)
				}
			}
			if len(parts) == 0 {
				return o.Every
			}
			return strings.Join(parts, ", ")
		})).Style(snappy, s.FontSize(kit.Rem(0.85)), s.TextColor(s.Palette.TextMuted),
			s.When(func() bool { return bad() >= 0 }, s.TextColor(s.Palette.Danger)))
	})
}

// cronValid reports whether f is a cron field in range.
func cronValid(f string, lo, hi int) bool {
	for _, part := range strings.Split(f, ",") {
		base, step, stepped := strings.Cut(part, "/")
		if n, err := strconv.Atoi(step); stepped && (err != nil || n < 1) {
			return false
		}
		if base == "*" {
			continue
		}
		a, b, ranged := strings.Cut(base, "-")
		x, err := strconv.Atoi(a)
		y := x
		if err == nil && ranged {
			y, err = strconv.Atoi(b)
		}
		if err != nil || x < lo || y > hi || x > y {
			return false
		}
	}
	return true
}
