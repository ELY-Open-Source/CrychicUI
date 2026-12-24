package dashboard

import (
	"fmt"
	"math"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageView is one page and its views.
type PageView struct {
	ID, Path string
	Views    int
}

// TopPagesOptions word the card; Views takes the total.
type TopPagesOptions struct{ Title, Views string }

var pageBase = s.Of(across, s.Gap(10), s.Padding(8))

// TopPages ranks pages with a views bar behind each row.
func TopPages[V ui.ListValue[PageView]](pages V, o TopPagesOptions) ui.Element {
	def(&o.Title, "Top pages")
	def(&o.Views, "%s views")
	list := listed(items[PageView](pages), func(v PageView) string { return v.ID }, fmt.Sprintf("dashboard: TopPages %q", o.Title), func(all []PageView) {
		if len(all) == 0 {
			panic("dashboard: TopPages needs pages")
		}
		total := 0
		for _, v := range all {
			if v.Views < 0 {
				panic(fmt.Sprintf("dashboard: TopPages page %q needs views of zero or more", v.Path))
			}
			if total > math.MaxInt-v.Views {
				panic("dashboard: TopPages total overflows")
			}
			total += v.Views
		}
		unique("TopPages", column(all, func(v PageView) string { return v.Path }))
	})
	views := ui.NewMemo(func() (v struct{ peak, total int }) {
		v.peak = 1
		for _, page := range list.all.Get() {
			v.peak = max(v.peak, page.Views)
			v.total += page.Views
		}
		return v
	})
	number := numbers()
	return card().Children(func() {
		kit.CardHead("file-text", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Views, number(views.Get().total)) }, s.Palette.TextMuted)
		})
		stack(s.Gap(4), s.Padding(8)).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, page func() PageView, place func() int) {
				row := ui.Box().BaseStyle(pageBase).Style(filled, s.Radius(kit.Radius(1)))
				over := ui.NewSignal(false)
				w := ui.AnimateTo(func() float32 { return float32(page().Views) / float32(views.Get().peak) }, ui.Smooth)
				ink := ui.AnimateColorTo(either(over.Get, s.Palette.Accent.Alpha(0.14), s.Palette.Accent.Alpha(0.08)), ui.Snappy)
				row.OnHover(over.Set).Draw(func(p *ui.Painter, r ui.Rect) {
					round := p.Theme().Radius
					kit.Inside(round, func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w.Peek(), H: r.H}, ink.Peek(), round)
					})(p, r)
				})
				repaint(row, w.Get)
				repaint(row, ink.Get)
				arrive(row).Children(func() {
					kit.Numeric(func() string { return strconv.Itoa(place() + 1) }).BaseStyle(s.Width(16)).Style(rem(0.75), muted, kept)
					ui.Text(func() string { return page().Path }).Style(s.Font("monospace"), rem(0.8), restLine)
					kit.Numeric(func() string { return number(page().Views) }).Style(rem(0.8), bold, kept)
				})
			})
		})
	})
}
