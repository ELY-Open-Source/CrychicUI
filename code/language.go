package code

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LangShare is one language's share of a codebase.
type LangShare struct {
	Name  string
	Share float64
}

func langName(l LangShare) string { return l.Name }

var (
	languageBody = s.Of(down, s.Gap(12), s.Padding(12))
	languageGrid = s.Gap(8)
	langItem     = s.Of(across, s.MinWidth(0), s.Gap(8))
	spareInks    = []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger, s.Palette.TextMuted}
)

// Language is a bar of language shares whose segments grow.
func Language[V ui.ListValue[LangShare]](label string, shares V) ui.Element {
	bad := fmt.Sprintf("code: Language %q needs a label and shares", label)
	read := kit.List[LangShare](shares)
	if label == "" || read == nil {
		panic(bad)
	}
	items := func() []LangShare {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		total := 0.0
		seen := map[string]bool{}
		for _, l := range now {
			if l.Name == "" || seen[l.Name] || !(l.Share > 0 && l.Share <= 1) {
				panic(fmt.Sprintf("code: Language %q needs unique names and shares in (0,1]", label))
			}
			seen[l.Name] = true
			total += l.Share
		}
		if total > 1.0001 {
			panic(fmt.Sprintf("code: Language %q shares add to %v, over 1", label, total))
		}
		return now
	}
	ui.Untrack(items)
	live := follows[LangShare](shares)
	inkAt := func(name string, i int) s.Color {
		if ink, known := langInk(name); known {
			return ink
		}
		return spareInks[i%len(spareInks)]
	}
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		kit.CardHead("code", label, nil)
		ui.Column().BaseStyle(languageBody).Style(fill).Children(func() {
			grown := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			parts := map[string]*ui.Animated{}
			bar := ui.Box().BaseStyle(s.Height(10)).Style(fill, pill, s.Background(s.Palette.Surface))
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				x := r.X
				for i, l := range ui.Untrack(items) {
					part := parts[l.Name]
					if part == nil {
						continue
					}
					w := r.W * part.Peek() * grown.Peek()
					if w > 2 {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: w - 2, H: r.H}, inkAt(l.Name, i), 0)
					}
					x += w
				}
			}))
			ui.Effect(func() {
				items()
				grown.Get()
				bar.Repaint()
			})
			ui.Box().BaseStyle(languageGrid).Style(fill, s.Columns(s.Repeat(2, s.Fr(1)))).Children(func() {
				arrive := kit.Stagger()
				ui.For(keys(items, langName), same, func(name string) {
					now := lookup(items, langName, name)
					share := func() float32 { return float32(now().Share) }
					part := ui.NewAnimated(ui.Untrack(share), ui.Smooth)
					if live {
						part = ui.AnimateTo(share, ui.Smooth)
					}
					parts[name] = part
					ui.OnCleanup(func() {
						if parts[name] == part {
							delete(parts, name)
						}
					})
					ui.Effect(func() {
						part.Get()
						bar.Repaint()
					})
					pct := func() string { return strconv.Itoa(int(now().Share*100+0.5)) + "%" }
					arrive(ui.Row().BaseStyle(langItem).Label(func() string { return name + " " + pct() })).Children(func() {
						ui.Box().BaseStyle(square(10)).Style(pill, s.Background(func() s.Color { return inkAt(name, max(0, place(items(), langName, name))) }))
						ui.Text(name).Style(grows, single, font(0.85))
						kit.Numeric(pct).Style(bold, fixed, font(0.8))
					})
				})
			})
		})
	})
}
