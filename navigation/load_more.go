package navigation

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadMoreOptions tune a LoadMore.
type LoadMoreOptions struct {
	// Step is shown per click; 10 when zero.
	Step int
	// More is the button's copy.
	More string
}

// LoadMore shows items and a button for more.
func LoadMore[T any, K comparable, V ui.ListValue[T]](label string, shown *ui.Signal[int], items V, key func(T) K, item func(T), o LoadMoreOptions) ui.Element {
	if o.Step == 0 {
		o.Step = 10
	}
	bad := fmt.Sprintf("navigation: LoadMore %q needs 0 <= shown <= total, an item builder and Step >= 1", label)
	all := kit.List[T](items)
	if label == "" || shown == nil || all == nil || item == nil || o.Step < 1 {
		panic(bad)
	}
	def(&o.More, "Show more")
	now := func() []T {
		list, n := all(), shown.Get()
		if n < 0 || n > len(list) {
			panic(bad)
		}
		kit.Unique(list, key, who("LoadMore", label))
		return list[:n]
	}
	from := 0
	root := ui.Column().BaseStyle(upward, s.Gap(4)).Style(fill).Label(label)
	return root.Children(func() {
		ui.For(now, key, func(it T) {
			i := slices.IndexFunc(ui.Untrack(all), func(o T) bool { return key(o) == key(it) })
			delay := time.Duration(min(max(i-from, 0), 10)) * 40 * time.Millisecond
			kit.Arrive(ui.Column().Style(fill), kit.From{Y: 6, Fade: 1}, delay).Children(func() { item(it) })
		})
		ui.Show(func() bool { return shown.Get() < len(all()) }, func() {
			ui.Box().Style(kit.Enter, s.AlignSelf(s.Center)).Children(func() {
				button.Outline(o.More, func() {
					from = shown.Peek()
					shown.Set(min(len(ui.Untrack(all)), from+o.Step))
					root.SetChanged()
					kit.Log("LoadMore", "more", "shown", shown.Peek())
				})
			})
		})
	})
}
