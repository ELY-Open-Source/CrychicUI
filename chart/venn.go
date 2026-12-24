package chart

import (
	"fmt"
	"math"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// VennOptions tune a Venn.
type VennOptions struct {
	// Size is the chart's width; zero gives the default.
	Size float32
	// Format prints a count; "%g" when empty.
	Format string
	// Join joins set names; " & " default.
	Join string
}

// vennData is sets and their regions as bit masks.
type vennData struct {
	sets   []string
	counts []float64
	masks  []int
}

// Venn overlaps 2 or 3 sets with region counts.
func Venn[N ui.ListValue[string], V ui.ListValue[float64]](label string, sets N, counts V, at *ui.Signal[int], o VennOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Join, " & ")
	readSets, nums := list[string](sets), list[float64](counts)
	count := func(d vennData) int { return len(d.masks) }
	data := laid("Venn", label, at, count, func() vennData {
		d := vennData{sets: readSets(), counts: nums()}
		named("Venn", label, d.sets)
		d.masks = map[int][]int{2: {1, 2, 3}, 3: {1, 2, 4, 3, 5, 6, 7}}[len(d.sets)]
		if d.masks == nil || len(d.counts) != len(d.masks) {
			panic(fmt.Sprintf("chart: Venn %q needs 2 or 3 sets; counts run A, B, AB or A, B, C, AB, AC, BC, ABC", label))
		}
		finite("Venn", label, d.counts...)
		for _, v := range d.counts {
			if v < 0 {
				panic(fmt.Sprintf("chart: Venn %q counts must not be negative", label))
			}
		}
		return d
	})
	size := side("Venn", label, o.Size, 56)
	st := newStage(data, at, func(vennData) sheet { return sheet{} })
	return wheel[vennData]{label: label, comp: "Venn", st: st, n: count, w: size, draw: drawVenn,
		hit: func(d vennData, now scene, x, y float32) int {
			m := 0
			for k := range d.sets {
				if cx, cy, r := d.circle(k, now.w); radius(x-cx, y-cy) <= r*now.g {
					m |= 1 << k
				}
			}
			for i, want := range d.masks {
				if want == m {
					return i
				}
			}
			return -1
		},
		describe: func(d vennData, i int) string {
			var in []string
			for k, n := range d.sets {
				if d.masks[i]&(1<<k) != 0 {
					in = append(in, n)
				}
			}
			return strings.Join(in, o.Join) + ": " + fmt.Sprintf(o.Format, d.counts[i])
		},
		center: func() {
			small := kit.Rem(0.85)
			each(func() int { return count(data.Get()) }, func(i int) {
				anchor(func() (float32, float32) {
					x, y := data.Get().spot(nth(data.Get().masks, i), 1)
					return 0.5 + x, 0.5 - y
				}, s.Center, s.Center, func() {
					kit.Numeric(func() string { return fmt.Sprintf(o.Format, nth(data.Get().counts, i)) }).
						Style(s.NoWrap(true), s.FontWeight(s.Bold), s.FontSize(small), ui.LiveOpacity(st.g))
				})
			})
		},
	}.chart(func(d vennData) []string { return d.sets })
}

// circle is set k's place in a chart w wide.
func (d vennData) circle(k int, w float32) (x, y, r float32) {
	r = w * 0.27
	a := 2 * math.Pi * float64(k) / float64(len(d.sets))
	if len(d.sets) == 2 {
		a += math.Pi / 2
	}
	x, y = mc.Polar(0, 0, r*0.6, a)
	return x, y, r
}

// spot is where region m's count goes, from the center.
func (d vennData) spot(m int, w float32) (x, y float32) {
	var ix, iy, ox, oy, ni, no float32
	for k := range d.sets {
		cx, cy, _ := d.circle(k, w)
		if m&(1<<k) != 0 {
			ix, iy, ni = ix+cx, iy+cy, ni+1
		} else {
			ox, oy, no = ox+cx, oy+cy, no+1
		}
	}
	// A region on its way out is in no set.
	if ni == 0 {
		return 0, 0
	}
	ix, iy = ix/ni, iy/ni
	if no > 0 {
		ix, iy = ix+0.5*(ix-ox/no), iy+0.5*(iy-oy/no)
	}
	return ix, iy
}

func drawVenn(p *ui.Painter, r ui.Rect, d vennData, now scene) {
	for k := range d.sets {
		ink := tone(now.t, k)
		if now.at >= 0 && d.masks[now.at]&(1<<k) == 0 {
			ink = ink.Alpha(0.4)
		}
		x, y, reach := d.circle(k, now.w)
		circle := new(ui.Path).Circle(r.X+r.W/2+x, r.Y+r.H/2+y, reach*now.g)
		p.FillPath(circle, ink.Alpha(0.3))
		width := float32(1.5)
		if now.hot >= 0 && now.hot < len(d.masks) && d.masks[now.hot]&(1<<k) != 0 {
			width = 3
		}
		p.StrokePath(circle, width, ink)
	}
}
