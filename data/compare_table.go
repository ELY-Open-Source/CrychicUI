package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature is a name and, per plan, Has.
type Feature struct {
	ID, Name string
	Has      []bool
}

// CompareTableOptions tune a CompareTable.
type CompareTableOptions struct {
	// Yes and No name the marks.
	Yes, No string
}

// CompareTable shows features across plans; checks draw in.
func CompareTable[V ui.ListValue[Feature]](label string, plans []string, features V, o CompareTableOptions) ui.Element {
	name := who("CompareTable", label)
	bad := name + " needs plans and features"
	if label == "" || len(plans) == 0 {
		panic(bad)
	}
	unique("CompareTable", label, plans, same)
	f := some(name, bad, features, func(f Feature) string { return f.ID }, func(all []Feature) {
		for _, f := range all {
			if f.Name == "" || len(f.Has) != len(plans) {
				panic(name + " features need names and a value per plan")
			}
		}
	})
	def(&o.Yes, "Included")
	def(&o.No, "Not included")
	cols := []slot{{Column: Column{Title: label}}}
	for _, p := range plans {
		cols = append(cols, slot{Column{Title: p}, 24})
	}
	return table(label).Children(func() {
		head(cols, nil)
		f.rows(func(it Feature) {
			line(cols, nil, func(col int) {
				switch {
				case col == 0:
					ui.Text(it.Name)
				case it.Has[col-1]:
					tick(o.Yes, time.Duration(max(f.index(it.ID), 0)*len(plans)+col)*40*time.Millisecond)
				default:
					glyph("minus").Style(muted).Label(o.No)
				}
			}).Style(tinting)
		})
	})
}

// tick is a check that draws itself in after delay.
func tick(label string, delay time.Duration) {
	mark, wide := ui.Box().Style(small).Role(ui.RoleImage).Label(label), kit.Space(0.5)
	k := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Delay: delay})
	mark.Draw(func(p *ui.Painter, b ui.Rect) {
		var path ui.Path
		path.MoveTo(b.X+b.W*0.2, b.Y+b.H*0.55).LineTo(b.X+b.W*0.42, b.Y+b.H*0.75).LineTo(b.X+b.W*0.8, b.Y+b.H*0.3)
		p.StrokePath(path.Trim(0, k.Peek()), ui.Untrack(wide), s.Palette.Success)
	})
	ui.Effect(func() {
		k.Get()
		wide()
		mark.Repaint()
	})
}
