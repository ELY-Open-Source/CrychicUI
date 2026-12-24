package finance

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WatchItem is one watched symbol and its recent prices.
type WatchItem struct {
	ID, Symbol, Name string
	Price, Change    float64
	Points           []float64
}

// WatchlistOptions word the card.
type WatchlistOptions struct{ Title string }

// Watchlist lists symbols and picks an ID; cue Select.
func Watchlist[V ui.ListValue[WatchItem]](items V, currency string, selected *ui.Signal[string], o WatchlistOptions) ui.Element {
	const short = "finance: Watchlist needs items, a currency and a selection or -1"
	if currency == "" || selected == nil {
		panic(short)
	}
	def(&o.Title, "Watchlist")
	symbol := func(it WatchItem) string { return it.Symbol }
	list := listed(items, func(it WatchItem) string { return it.ID }, fmt.Sprintf("finance: Watchlist %q", o.Title), func(all []WatchItem) {
		if len(all) == 0 {
			panic(short)
		}
		for i, it := range all {
			if it.ID == "" || it.Symbol == "" || it.Price < 0 || !finite(it.Price) || !finite(it.Change) || len(it.Points) < 2 || twins(all, i, symbol) {
				panic(fmt.Sprintf("finance: Watchlist item %q needs a unique symbol, finite values and two points", it.Symbol))
			}
		}
	})
	ui.Effect(func() {
		if at := selected.Get(); at != "" && !list.has(at) {
			panic(short)
		}
	})
	root := card(8)
	return root.Children(func() {
		kit.CardHead("activity", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(list.count()) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(6)).Style(filled).FocusGroup(ui.Vertical).Children(func() {
			arrive := kit.Stagger()
			list.each(func(id string, item func() WatchItem, _ func() int) {
				b := kit.Press(ui.ButtonBase().BaseStyle(across, s.Gap(12), s.Padding(8)).
					Style(filled, corners(), lit, s.Checked(s.Background(s.Palette.Accent.Alpha(0.1))))).
					Label(func() string { return item().Symbol }).Checked(func() bool { return selected.Get() == id }).OnClick(func() {
					if selected.Peek() == id {
						return
					}
					selected.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Watchlist", "selected", "index", list.index(id))
				})
				arrive(b).Children(func() { watchRow(item, currency) })
			})
		})
	})
}

func watchRow(item func() WatchItem, currency string) {
	symbol := func() string { return item().Symbol }
	symbolTile(symbol)
	stack(2, func() {
		line(symbol, 0.9).Style(bold, filled)
		optional(func() string { return item().Name }, 0.75)
	})
	sparkline("", func() []float64 { return item().Points }, func() s.Color { return changeInk(item().Change) }, s.Size(72, 32)).Style(kept)
	ui.Column().BaseStyle(s.Align(s.End), s.Gap(4)).Style(kept).Children(func() {
		money(func() float64 { return item().Price }, currency, 0.85).Style(bold)
		changePill(func() float64 { return item().Change })
	})
}

// sparkline draws points as a line over a faint area.
func sparkline(label string, points func() []float64, ink func() s.Color, base s.Attr) ui.Element {
	now := checked(func() []float64 {
		all := points()
		for _, v := range all {
			if !finite(v) {
				panic("finance: sparkline points must be finite")
			}
		}
		if len(all) > 0 && !finite(slices.Max(all)-slices.Min(all)) {
			panic("finance: sparkline range overflows")
		}
		return all
	})
	unitOf, tint := ui.NewMemo(kit.Space(1)), ui.NewMemo(ink)
	box := ui.Box().BaseStyle(base)
	if label != "" {
		box.Role(ui.RoleImage).Label(label)
	}
	draw := drawIn(800 * time.Millisecond)
	repaint(box, now.Get)
	repaint(box, unitOf.Get)
	repaint(box, tint.Get)
	repaint(box, draw.Get)
	return box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		all, k, u := now.Peek(), draw.Peek(), unitOf.Peek()
		if len(all) < 2 {
			return
		}
		in := ui.Rect{X: r.X, Y: r.Y + u/2, W: r.W, H: r.H - u}
		line, area, _, _ := trace(in, r.Y+r.H, all, slices.Min(all), slices.Max(all))
		p.FillPath(area, tint.Peek().Alpha(0.12*k))
		p.StrokePath(line.Trim(0, k), 0.4*u, tint.Peek())
	}))
}
