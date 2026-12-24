package data

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Query joins rules and groups by all, or Any.
type Query struct {
	ID     string
	Any    bool
	Rules  []Rule
	Groups []Query
}

func queryID(q Query) string { return q.ID }

// QueryBuilderOptions tune a QueryBuilder.
type QueryBuilderOptions struct {
	All, Any, AddRule, AddGroup, RemoveGroup string
	// Rule part names; each takes the rule number.
	Field, Op, Value, Remove string
}

// queryGroup edits one group; the root's gone is nil.
type queryGroup struct {
	depth int
	now   func() Query
	edit  func(func(*Query))
	gone  func()
}

// QueryBuilder edits nested AND and OR groups.
func QueryBuilder(label string, fields, ops []string, q *ui.Signal[Query], o QueryBuilderOptions) ui.Element {
	name := who("QueryBuilder", label)
	bad := name + " needs a query"
	if label == "" || q == nil {
		panic(bad)
	}
	var check func(g Query)
	check = func(g Query) {
		rules("QueryBuilder", label, fields, ops, g.Rules)
		for _, k := range g.Groups {
			check(k)
		}
	}
	whole := ui.NewMemoFunc(func() Query {
		now := q.Get()
		check(now)
		return now
	}, nil)
	ui.Untrack(whole.Get)
	def(&o.All, "All")
	def(&o.Any, "Any")
	def(&o.AddRule, "Add rule")
	def(&o.AddGroup, "Add group")
	def(&o.RemoveGroup, "Remove group")
	def(&o.Field, "Field %d")
	def(&o.Op, "Operator %d")
	def(&o.Value, "Value %d")
	def(&o.Remove, "Remove rule %d")
	say, next := ruleCopy{o.Field, o.Op, o.Value, o.Remove}, fresh()
	root := ui.Column().Style(filled).Role(ui.RoleGroup).Label(label)
	told := func(event string, depth int) {
		root.SetChanged()
		kit.Log("QueryBuilder", event, "depth", depth)
	}
	var group func(g queryGroup)
	group = func(g queryGroup) {
		rs := owned(name, bad, func() []Rule { return g.now().Rules }, ruleID, nil)
		gs := owned(name, bad, func() []Query { return g.now().Groups }, queryID, nil)
		blank := func() Rule {
			return Rule{ID: next(func(id string) bool { return rs.index(id) >= 0 }), Field: fields[0], Op: ops[0]}
		}
		box := ui.Column().BaseStyle(cardBase).Style(filled, edge, rounded(1))
		if g.depth > 0 {
			box.Style(s.Background(s.Palette.Surface.Alpha(0.5)))
		}
		kit.Arrive(box, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
			ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				for i, name := range []string{o.All, o.Any} {
					on := func() bool { return g.now().Any == (i == 1) }
					kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(4, 12)).Label(name).Checked(on)).
						Style(s.Radius(999), s.Background(s.Palette.SurfaceHover), s.When(on, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))).
						OnClick(func() {
							if ui.Untrack(on) {
								return
							}
							g.edit(func(q *Query) { q.Any = i == 1 })
							sound.Play(sound.Toggle)
							told("joined", g.depth)
						}).Children(func() { ui.Text(name).Style(bold) })
				}
				ui.Box().Style(rest)
				kit.OnClick(pill(o.AddRule), sound.Pop, func() {
					g.edit(func(q *Query) { q.Rules = append(slices.Clone(q.Rules), blank()) })
					told("added rule", g.depth)
				})
				kit.OnClick(pill(o.AddGroup), sound.Pop, func() {
					id := next(func(id string) bool { return gs.index(id) >= 0 })
					g.edit(func(q *Query) { q.Groups = append(slices.Clone(q.Groups), Query{ID: id, Rules: []Rule{blank()}}) })
					told("added group", g.depth)
				})
				if g.gone != nil {
					kit.OnClick(pill(o.RemoveGroup), sound.Delete, g.gone)
				}
			})
			rs.each(func(id string, now func() Rule) {
				ruleRow(fields, ops, now, rs.place(id), say, func(edit func(*Rule)) {
					g.edit(func(q *Query) { q.Rules = changed(q.Rules, id, edit) })
					told("edited", g.depth)
				}, func() {
					g.edit(func(q *Query) { q.Rules = without(q.Rules, ruleID, id) })
					told("removed rule", g.depth)
				})
			})
			gs.each(func(id string, now func() Query) {
				group(queryGroup{g.depth + 1, now, func(edit func(*Query)) {
					g.edit(func(q *Query) {
						q.Groups = slices.Clone(q.Groups)
						if i := slices.IndexFunc(q.Groups, func(k Query) bool { return k.ID == id }); i >= 0 {
							edit(&q.Groups[i])
						}
					})
				}, func() {
					g.edit(func(q *Query) { q.Groups = without(q.Groups, queryID, id) })
					told("removed group", g.depth+1)
				}})
			})
		})
	}
	return root.Children(func() {
		group(queryGroup{0, whole.Get, func(edit func(*Query)) {
			now := q.Peek()
			edit(&now)
			q.Set(now)
		}, nil})
	})
}

// pill is a small ghost button.
func pill(label string) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(centered, s.Padding(4, 10)).Label(label)).Style(rounded(1), lights, s.TextColor(s.Palette.Accent)).
		Children(func() { ui.Text(label).Style(rem(0.85)) })
}
