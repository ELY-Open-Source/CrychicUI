package data

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pair is a key and its value.
type Pair struct{ Key, Value string }

// KVTableOptions tune a KVTable.
type KVTableOptions struct {
	// Copy takes the key.
	Copy string
}

// KVTable lists keys and values to copy.
func KVTable[V ui.ListValue[Pair]](label string, pairs V, o KVTableOptions) ui.Element {
	name := who("KVTable", label)
	bad := name + " needs pairs"
	if label == "" {
		panic(bad)
	}
	key := func(p Pair) string { return p.Key }
	f := follow(name, bad, pairs, key, func(all []Pair) { unique("KVTable", label, all, key) })
	if len(ui.Untrack(f.all)) == 0 {
		panic(bad)
	}
	def(&o.Copy, "Copy %s")
	c := ui.Current()
	copied := ui.NewSignal("")
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	root := table(label)
	return root.Children(func() {
		f.rows(func(p Pair) {
			done := func() bool { return copied.Get() == p.Key }
			ui.Row().BaseStyle(rowBase, s.Padding(8, 12)).Style(filled, tinting).Role(ui.RoleRow).Children(func() {
				kit.Muted(p.Key).Style(s.Width(kit.Space(36)), kept, single).Role(ui.RoleRowHeader)
				ui.Text(p.Value).Style(restLine).Role(ui.RoleCell)
				tip := fmt.Sprintf(o.Copy, p.Key)
				ui.Box().Style(kept).Role(ui.RoleCell).Children(func() {
					b := square(tip, 28, func() {
						swapping(func() string {
							if done() {
								return "check"
							}
							return "copy"
						}).Style(muted, s.When(done, s.TextColor(s.Palette.Success)))
					}).Tooltip(tip).Style(lights)
					kit.OnClick(b, sound.Pop, func() {
						c.WriteClipboard(p.Value)
						copied.Set(p.Key)
						stop()
						stop = c.After(1500*time.Millisecond, func() { copied.Set("") })
						root.SetChanged()
						kit.Log("KVTable", "copied", "index", f.index(p.Key))
					})
				})
			})
		})
	})
}
