package social

import (
	"fmt"
	"math"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GiftData is one gift and sent count.
type GiftData struct {
	ID, Name, Icon string
	Count          int
}

// GiftOptions word the send hint; Count formats the grouped total.
type GiftOptions struct{ Send, Count string }

func giftID(g GiftData) string { return g.ID }

var giftInks = [...]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}

// Gift sends gifts, selecting the sent ID; cue Pop.
func Gift(gifts *ui.Signal[[]GiftData], selected *ui.Signal[string], o GiftOptions) ui.Element {
	const bad = "social: Gift needs gifts and selection"
	if gifts == nil || selected == nil {
		panic(bad)
	}
	all := listed(gifts, giftID, bad, func(all []GiftData) {
		if len(all) == 0 {
			panic(bad)
		}
		for _, gift := range all {
			if gift.Name == "" || gift.Icon == "" || gift.Count < 0 {
				panic(fmt.Sprintf("social: Gift %q needs a name, icon and count", gift.ID))
			}
		}
		unique("Gift", column(all, giftID))
	})
	known(all, selected, bad)
	def(&o.Send, "Send")
	def(&o.Count, "×%s")
	number := numbers()
	root := ui.Box().BaseStyle(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(8)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		arrive := kit.Stagger()
		each(all, func(id string, at func() spot[GiftData]) {
			ink := func() s.Color { return giftInks[at().index%len(giftInks)] }
			name, count := func() string { return at().item.Name }, func() int { return at().item.Count }
			on := is(selected, id)
			glow := func() s.Attr { return s.Background(ink().Alpha(0.08)) }
			b := ui.ButtonBase().BaseStyle(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(4), s.Padding(12, 8)).
				Label(name).Checked(on).Disabled(func() bool { return count() == math.MaxInt })
			kit.Press(b.Style(s.MinWidth(0), s.Radius(kit.Radius(1.5)), s.BorderWidth(1), over(glow),
				s.Background(func() s.Color { return hue(on, ink().Alpha(0.08), s.Palette.Background)() }),
				s.BorderColor(func() s.Color { return hue(on, ink(), s.Palette.Border)() })))
			kit.OnClick(b, sound.Pop, func() {
				next := slices.Clone(gifts.Peek())
				i := all.Peek().at[id].index
				next[i].Count++
				gifts.Set(next)
				selected.Set(id)
				kit.Log("Gift", "sent", "index", i, "count", next[i].Count)
				root.SetChanged()
			})
			arrive(b).Children(func() {
				ui.Box().BaseStyle(s.Size(44)).Style(kept).Children(func() {
					ui.DynamicOn(count, func(int) {
						tile := ui.Box().BaseStyle(centered).Style(s.Size(s.Fill), round, s.TextColor(ink),
							s.Background(func() s.Color { return ink().Alpha(0.14) }))
						turn(tile, -12, 1.35, 0).Children(func() { glyph(func() string { return at().item.Icon }, 22) })
					})
				})
				line(name, 0.8, bold, middle)
				kit.Numeric(func() string { return fmt.Sprintf(o.Count, number(count())) }).Style(size(0.72), fullLine, middle, s.TextColor(ink))
				kit.Muted(o.Send).Style(size(0.68), kept)
			})
		})
	})
}
