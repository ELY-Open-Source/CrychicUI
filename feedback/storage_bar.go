package feedback

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StoragePart is a named share in the caller's color.
type StoragePart struct {
	// ID stays the same for the life of a part.
	ID, Name string
	Size     float64
	Color    s.Color
}

// StorageBarOptions tune a StorageBar.
type StorageBarOptions struct {
	// Format writes each part's size; "%.0f GB" when empty.
	Format string
}

func partID(p StoragePart) string { return p.ID }

// StorageBar is a usage bar of growing parts, with legend.
func StorageBar[V ui.ListValue[StoragePart]](label string, parts V, total float64, o StorageBarOptions) ui.Element {
	const text = "feedback: StorageBar needs a label, parts and a finite total over their sum"
	if label == "" || math.IsInf(total, 0) {
		panic(text)
	}
	needed("StorageBar", label, "parts", parts)
	def(&o.Format, "%.0f GB")
	all := tabled(parts, fmt.Sprintf("feedback: StorageBar %q", label), partID, func(list []StoragePart) {
		names := make([]string, len(list))
		for i, p := range list {
			if p.Name == "" || slices.Contains(names[:i], p.Name) || !(p.Size >= 0) || math.IsInf(p.Size, 0) {
				panic("feedback: StorageBar parts need distinct names and finite sizes")
			}
			names[i] = p.Name
		}
		if !(filledBy(list) <= total) {
			panic(text)
		}
	})
	if len(all.Peek().ids) == 0 {
		panic(text)
	}
	sum := func() float64 {
		now := all.Get()
		used := 0.0
		for _, id := range now.ids {
			used += now.at[id].Size
		}
		return used
	}
	return ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
		bar := ui.Box().BaseStyle(across, s.Height(10)).Style(filled, s.Gap(1), s.Radius(kit.Space(1)), s.Background(s.Palette.Border), s.Overflow(s.Clip))
		bar.Role(ui.RoleMeter).Label(label).Range(0, total, sum).Children(func() {
			rows(all, func(id string, now *ui.Memo[StoragePart]) {
				a := ui.Smooth
				a.Delay = time.Duration(slices.Index(all.Peek().ids, id)) * 80 * time.Millisecond
				size := ui.AnimateTo(func() float32 { return float32(now.Get().Size / total) }, a)
				grown := ui.Keyframes(grow, ui.KeyframeOptions{Delay: a.Delay})
				ui.Box().Style(s.Height(s.Fill), s.Background(func() s.Color { return now.Get().Color }),
					share(func() float32 { return size.Get() * grown.Get() }))
			})
		})
		ui.Box().BaseStyle(across, s.Gap(16)).Style(s.Wrap(true)).Children(func() {
			rows(all, func(_ string, now *ui.Memo[StoragePart]) {
				small := s.FontSize(kit.Rem(0.85))
				ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
					ui.Box().BaseStyle(s.Size(10, 10)).
						Style(s.Radius(kit.Space(0.75)), s.Background(func() s.Color { return now.Get().Color }))
					ui.Text(func() string { return now.Get().Name }).Style(small)
					kit.Numeric(func() string { return fmt.Sprintf(o.Format, now.Get().Size) }).Style(small, s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}

func filledBy(list []StoragePart) float64 {
	sum := 0.0
	for _, p := range list {
		sum += p.Size
	}
	return sum
}
