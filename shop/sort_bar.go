package shop

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SortBarOptions word the bar; Count takes the product count.
type SortBarOptions struct{ Count, Sort string }

var (
	sortBase = s.Of(row, s.Gap(6), s.Padding(6, 10))
	sortItem = s.Of(row, s.Gap(8), s.Padding(6, 8))
)

// SortBar shows the count and a sort menu; cue Select.
func SortBar[V ui.ListValue[string]](count func() int, sort *ui.Signal[string], choices V, o SortBarOptions) ui.Element {
	const text = "shop: SortBar needs a count and choices"
	read := kit.List[string](choices)
	if count == nil || sort == nil || read == nil {
		panic(text)
	}
	def(&o.Count, "%d products")
	def(&o.Sort, "Sort by")
	n := valid(count, func(v int) {
		if v < 0 {
			panic(text)
		}
	})
	list := listed(read, func(ch string) string { return ch }, fmt.Sprintf("shop: SortBar %q", o.Sort), func(all []string) {
		if len(all) == 0 {
			panic(text)
		}
		for i, ch := range all {
			if ch == "" || slices.Index(all, ch) != i {
				panic(fmt.Sprintf("shop: SortBar choice %q must be unique text", ch))
			}
		}
		if !slices.Contains(all, sort.Get()) {
			panic(fmt.Sprintf("shop: SortBar sort %q is not a choice", sort.Get()))
		}
	})
	ui.Effect(func() { list.all.Get() }) // a closed menu checks its choices too
	open := ui.NewSignal(false)
	root := ui.Row().BaseStyle(row, s.Gap(8), s.Padding(0, 0, 8, 0)).Style(filled, below).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		kit.Numeric(func() string { return fmt.Sprintf(o.Count, n()) }).Style(bold, rest, s.SingleLine(true))
		trigger := kit.Press(ui.ButtonBase().BaseStyle(sortBase).Label(o.Sort).Style(kept, round(), edge, plain,
			s.When(open, s.Background(s.Palette.SurfaceHover))))
		trigger.OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
			glyph("arrow-down-wide-narrow", 16).Style(muted)
			kit.Muted(o.Sort).Style(size(0.85), kept)
			ui.Text(sort).ContentTransition(ui.ContentTransition{}).Style(size(0.85), bold, kept)
			glyph("chevron-down", 16).Style(muted, eased, s.When(open, s.Rotate(180)))
		})
		ui.PopoverBase(trigger, open, func(p ui.Element) {
			panel(p.Label(o.Sort), 0, s.MinWidth(176), s.Padding(4), s.Gap(2))
			ui.ScrollView().BaseStyle(s.Overflow(s.Scroll), s.MaxHeight(288), s.Gap(2)).Style(filled).Children(func() {
				list.each(func(ch string, _ func() string) {
					on := func() bool { return sort.Get() == ch }
					item := kit.Press(ui.ButtonBase().BaseStyle(sortItem).Label(ch).Checked(on).Style(filled, kept, round(), plain))
					item.FocusRingOffset(-2)
					if ui.Untrack(on) {
						item.AutoFocus()
					}
					item.OnClick(func() {
						open.Set(false)
						if sort.Peek() == ch {
							return
						}
						sort.Set(ch)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("SortBar", "selected", "index", list.at(ch))
					}).Children(func() {
						ui.Text(ch).Style(size(0.85), rest, s.SingleLine(true))
						glyph("check", 14).Style(s.TextColor(s.Palette.Accent), s.Opacity(func() float32 { return unit(on()) }))
					})
				})
			})
		})
	})
}
