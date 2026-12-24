package code

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Watch is an expression and its value.
type Watch struct {
	Expr, Value string
}

func watchExpr(w Watch) string { return w.Expr }

// WatchesOptions word a Watches list.
type WatchesOptions struct {
	Placeholder, Add, Remove, Missing, Empty string
}

var (
	watchHead = s.Of(across, s.Gap(8), s.Padding(10, 12))
	watchRow  = s.Of(across, s.Gap(8), s.Padding(4, 4, 4, 12))
	watchExit = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true, Pose: true, Position: true}), s.Exit(s.Scale(0.9), s.Opacity(0)))
	tinyRound = s.Of(middle, s.Size(24, s.Px(24)))
	addBase   = s.Of(middle, s.Padding(4, 12))
	removeHot = s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.TextColor(s.Palette.Danger))
)

// Watches shows expressions and values; add and remove.
func Watches(label string, watches *ui.Signal[[]Watch], o WatchesOptions) ui.Element {
	if label == "" || watches == nil {
		panic(fmt.Sprintf("code: Watches %q needs a label and watches", label))
	}
	items := func() []Watch {
		now := watches.Get()
		seen := map[string]bool{}
		for _, w := range now {
			if w.Expr == "" || seen[w.Expr] {
				panic(fmt.Sprintf("code: Watches %q watches need unique expressions", label))
			}
			seen[w.Expr] = true
		}
		return now
	}
	ui.Untrack(items)
	def(&o.Placeholder, "Watch an expression")
	def(&o.Add, "Add")
	def(&o.Remove, "Remove")
	def(&o.Missing, "not available")
	def(&o.Empty, "No expressions watched")
	draft := ui.NewSignal("")
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	change := func(now []Watch, event string) {
		watches.Set(now)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Watches", event, "count", len(now))
	}
	// add appends a new expr and reports whether it did.
	add := func(expr string) bool {
		now := watches.Peek()
		if place(now, watchExpr, expr) >= 0 {
			kit.Log("Watches", "duplicate")
			return false
		}
		change(append(slices.Clone(now), Watch{Expr: expr}), "added")
		return true
	}
	remove := func(expr string) {
		change(slices.DeleteFunc(slices.Clone(watches.Peek()), func(w Watch) bool { return w.Expr == expr }), "removed")
	}
	return root.Children(func() {
		titleRow("eye", label, func() string { return strconv.Itoa(len(items())) }, watchHead).Style(under)
		ui.Column().BaseStyle(traceBody).Style(fill).Children(func() {
			ui.Show(func() bool { return len(items()) == 0 }, func() {
				kit.Muted(o.Empty).BaseStyle(s.Padding(8, 12)).Style(kit.Enter, font(0.8))
			})
			arrive := kit.Stagger()
			ui.For(keys(items, watchExpr), same, func(expr string) {
				now := lookup(items, watchExpr, expr)
				arrive(ui.Row().BaseStyle(watchRow).Style(fill, watchExit).Role(ui.RoleListItem).Label(expr)).Children(func() {
					watchFace(expr, func() string { return now().Value }, o.Missing)
					kit.Press(ui.ButtonBase().Label(o.Remove+" "+expr).Tooltip(o.Remove)).BaseStyle(tinyRound).Style(pill, muted, removeHot).
						OnClick(func() { remove(expr) }).Children(func() { ui.Icon(svg("x")).Style(square(14)) })
				})
			})
		})
		ui.Row().BaseStyle(promptBase).Style(fill, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Icon(svg("plus")).Style(square(14), muted)
			in := ui.TextInput(draft).Placeholder(o.Placeholder).OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false
				}
				if expr := strings.TrimSpace(k.Text()); expr != "" {
					k.SetText("")
					add(expr)
				}
				return true
			})
			in.Label(o.Placeholder).Style(mono, s.Grow(1), font(0.8))
			b := kit.Press(ui.ButtonBase().Label(o.Add)).BaseStyle(addBase).Style(pill, primary).
				Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" })
			b.OnClick(func() {
				if expr := strings.TrimSpace(draft.Peek()); expr != "" && add(expr) {
					draft.Set("")
					// The button turns off under its focus.
					if b.Focused() {
						in.Focus()
					}
				}
			}).Children(func() { ui.Text(o.Add).Style(bold, fixed, font(0.8)) })
		})
	})
}

// watchFace shows an expression and its value, if any.
func watchFace(expr string, value func() string, missing string) {
	ui.Text(expr).Style(mono, fixed, single, s.MaxWidth(s.Percent(55)), font(0.8))
	kit.Muted("=").Style(hintMono, font(0.8))
	ui.Text(func() string {
		if v := value(); v != "" {
			return v
		}
		return missing
	}).Style(mono, grows, single, font(0.8), s.TextColor(func() s.Color {
		if v := value(); v != "" {
			return valueInk(v)
		}
		return s.Palette.TextMuted
	}))
}
