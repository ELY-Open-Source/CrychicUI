// Package geo holds map, place and location components.
package geo

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// metersPerDegree is one degree of latitude.
const metersPerDegree = 111320.0

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// always reads a value that never changes.
func always[T any](v T) func() T { return func() T { return v } }

// pick follows on with one of two values.
func pick[T any](on func() bool, yes, no T) func() T {
	return func() T {
		if on() {
			return yes
		}
		return no
	}
}

// num reads any number value; nil is NaN.
func num[V ui.FloatValue](v V) func() float64 {
	if kit.IsNil(v) {
		return math.NaN
	}
	switch x := any(v).(type) {
	case func() float64:
		return x
	case ui.Reader[float64]:
		return x.Get
	}
	return always(reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float())
}

// whole reads any count; nil is 0.
func whole[V s.IntValue](v V) func() int {
	if kit.IsNil(v) {
		return always(0)
	}
	switch x := any(v).(type) {
	case func() int:
		return x
	case ui.Reader[int]:
		return x.Get
	}
	return always(int(reflect.ValueOf(v).Int()))
}

// optional reads an option; nil is the zero.
func optional[T any](read func() T) func() T {
	if read == nil {
		var none T
		return always(none)
	}
	return read
}

// items reads any list value; nil is an empty list.
func items[T any, V ui.ListValue[T]](list V) func() []T { return optional(kit.List[T](list)) }

// checked follows read, which panics on bad data, here first.
func checked[T any](read func() T) *ui.Memo[T] {
	m := ui.NewMemoFunc(read, nil)
	m.Peek()
	return m
}

func column[T, R any](list []T, of func(T) R) []R {
	out := make([]R, len(list))
	for i, it := range list {
		out[i] = of(it)
	}
	return out
}

// roster is a checked list whose rows go by ID.
type roster[T any] struct {
	all *ui.Memo[[]T]
	id  func(T) string
}

// listed checks the list as it changes; name labels twins.
func listed[T any, V ui.ListValue[T]](list V, id func(T) string, name string, check func([]T)) roster[T] {
	read := items[T](list)
	return roster[T]{checked(func() []T {
		all := read()
		check(all)
		kit.Unique(all, id, name)
		return all
	}), id}
}

// index is where an item stands, -1 for none.
func (l roster[T]) index(id string) int {
	return slices.IndexFunc(l.all.Get(), func(it T) bool { return l.id(it) == id })
}

// follow reads an item; a row leaving keeps its last.
func (l roster[T]) follow(id string) func() T {
	var last T
	return ui.NewMemoFunc(func() T {
		if i := l.index(id); i >= 0 {
			last = l.all.Get()[i]
		}
		return last
	}, nil).Get
}

// each keeps a row for every ID that ids lists.
func (l roster[T]) each(ids func() []string, line func(id string, item func() T)) {
	ui.For(ids, func(id string) string { return id }, func(id string) { line(id, l.follow(id)) })
}

// ids lists every item's ID.
func (l roster[T]) ids() []string { return column(l.all.Get(), l.id) }

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, name := range items {
		if strings.TrimSpace(name) == "" || seen[name] {
			panic(fmt.Sprintf("geo: %s item %q is blank or repeated", component, name))
		}
		seen[name] = true
	}
}

// valid panics unless at is a real place.
func valid(component, label string, at Point) {
	if !(at.Lat >= -85 && at.Lat <= 85 && at.Lng >= -180 && at.Lng <= 180) {
		panic(fmt.Sprintf("geo: %s %q needs latitude ±85 and longitude ±180, got %v", component, label, at))
	}
}

// scale is pixels per degree of latitude at zoom.
func scale(zoom float64) float64 { return 256 * math.Exp2(zoom) / 360 }

// wrap brings a longitude into -180 to 180.
func wrap(lng float64) float64 {
	l := math.Mod(lng+180, 360)
	if l < 0 {
		l += 360
	}
	return l - 180
}

// project maps at into r, centered on center at zoom.
func project(center, at Point, zoom float64, r ui.Rect) (float32, float32) {
	k := scale(zoom)
	cos := math.Cos(center.Lat * math.Pi / 180)
	return r.X + r.W/2 + float32(wrap(at.Lng-center.Lng)*k*cos), r.Y + r.H/2 - float32((at.Lat-center.Lat)*k)
}

// mix goes k of the way between two theme colors.
func mix(t *ui.Theme, from, to s.Color, k float32) s.Color {
	return t.Resolve(from).Mix(t.Resolve(to), k)
}

// terrain paints land, parks, a river and streets.
func terrain(p *ui.Painter, r ui.Rect, t *ui.Theme, center Point, zoom float64) {
	p.Fill(r, mix(t, t.SurfaceHover, t.Success, 0.08), 0)
	k := scale(zoom)
	cos := math.Cos(center.Lat * math.Pi / 180)
	lat0, lat1 := center.Lat-float64(r.H/2)/k, center.Lat+float64(r.H/2)/k
	lng0, lng1 := center.Lng-float64(r.W/2)/(k*cos), center.Lng+float64(r.W/2)/(k*cos)
	const block = 0.02
	// Parks and rivers below a few pixels are not drawn.
	for i := math.Floor(lat0 / block); k*block >= 8 && i*block < lat1; i++ {
		for j := math.Floor(lng0 / block); j*block < lng1; j++ {
			// 18,000 blocks circle the globe.
			if (int64(i)*73856093^int64(math.Mod(math.Mod(j, 18000)+18000, 18000))*19349663)%7 != 0 {
				continue
			}
			x0, y0 := project(center, Point{(i + 0.85) * block, (j + 0.15) * block}, zoom, r)
			x1, y1 := project(center, Point{(i + 0.15) * block, (j + 0.85) * block}, zoom, r)
			p.Fill(ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, t.Success.Alpha(0.16), float32(k*block*0.06))
		}
	}
	for band := math.Floor(lat0/0.05) - 1; k*0.05 >= 30 && band*0.05 < lat1+0.05; band++ {
		// Whole waves per turn keep the river seamless.
		var river ui.Path
		for n := 0; n <= 48; n++ {
			lng := lng0 + (lng1-lng0)*float64(n)/48
			x, y := project(center, Point{band*0.05 + 0.017 + 0.004*math.Sin(lng*math.Pi/180*10313), lng}, zoom, r)
			if n == 0 {
				river.MoveTo(x, y)
			} else {
				river.LineTo(x, y)
			}
		}
		p.StrokePath(&river, max(4, float32(k*0.0012)), mix(t, t.Accent, t.Background, 0.7))
	}
	road := func(step float64, width float32, ink s.Color) {
		if k*step < 18 {
			return
		}
		for lat := math.Floor(lat0/step) * step; lat < lat1; lat += step {
			_, y := project(center, Point{lat, center.Lng}, zoom, r)
			p.Fill(ui.Rect{X: r.X, Y: y - width/2, W: r.W, H: width}, ink, 0)
		}
		for lng := math.Floor(lng0/step) * step; lng < lng1; lng += step {
			x, _ := project(center, Point{center.Lat, lng}, zoom, r)
			p.Fill(ui.Rect{X: x - width/2, Y: r.Y, W: width, H: r.H}, ink, 0)
		}
	}
	road(0.004, 2, t.Background)
	road(0.02, 5, mix(t, t.Background, t.Warning, 0.25))
}

// pin paints a map pin tipped at x, y.
func pin(p *ui.Painter, x, y, size float32, ink, hole s.Color) {
	head := y - size
	var tip ui.Path
	tip.MoveTo(x-size*0.5, head+size*0.3).LineTo(x+size*0.5, head+size*0.3).LineTo(x, y).Close()
	p.FillPath(&tip, ink)
	var disc ui.Path
	p.FillPath(disc.Circle(x, head, size*0.6), ink)
	var dot ui.Path
	p.FillPath(dot.Circle(x, head, size*0.24), hole)
}

// Units word distances; each format takes a number string.
type Units struct{ Meters, Kilometers, Feet, Miles string }

func (u *Units) fill() {
	def(&u.Meters, "%s m")
	def(&u.Kilometers, "%s km")
	def(&u.Feet, "%s ft")
	def(&u.Miles, "%s mi")
}

// meters panics unless m is a distance on Earth.
func meters(component, label string, m float64) {
	if !(m >= 0 && m <= 4.1e7) {
		panic(fmt.Sprintf("geo: %s %q needs 0 to 41,000 km, got %v m", component, label, m))
	}
}

// span words m meters, metric or imperial.
func span(m float64, imperial bool, u Units) string {
	num := func(v float64, prec int) string { return strconv.FormatFloat(v, 'f', prec, 64) }
	if imperial {
		if ft := math.Round(m * 3.28084); ft < 1000 {
			return fmt.Sprintf(u.Feet, num(ft, 0))
		}
		mi := m / 1609.344
		if math.Round(mi*10) < 100 {
			return fmt.Sprintf(u.Miles, num(mi, 1))
		}
		return fmt.Sprintf(u.Miles, num(mi, 0))
	}
	if r := math.Round(m); r < 1000 {
		return fmt.Sprintf(u.Meters, num(r, 0))
	}
	km := m / 1000
	if math.Round(km*10) < 100 {
		return fmt.Sprintf(u.Kilometers, num(km, 1))
	}
	return fmt.Sprintf(u.Kilometers, num(km, 0))
}

// duration words minutes, switching to hours past one.
func duration(minutes int, short, long string) string {
	if minutes < 60 {
		return fmt.Sprintf(short, minutes)
	}
	return fmt.Sprintf(long, minutes/60, minutes%60)
}

// haversine is the great-circle meters from a to b.
func haversine(a, b Point) float64 {
	rad := math.Pi / 180
	dLat, dLng := (b.Lat-a.Lat)*rad, (b.Lng-a.Lng)*rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * 6371000 * math.Asin(math.Min(1, math.Sqrt(h)))
}

// bounds are the corners of pts, unwrapped from the first.
func bounds(pts []Point) (lo, hi Point) {
	lo, hi = pts[0], pts[0]
	for _, q := range pts {
		lng := pts[0].Lng + wrap(q.Lng-pts[0].Lng)
		lo = Point{min(lo.Lat, q.Lat), min(lo.Lng, lng)}
		hi = Point{max(hi.Lat, q.Lat), max(hi.Lng, lng)}
	}
	return lo, hi
}

// middle is the wrapped center of pts.
func middle(pts []Point) Point {
	lo, hi := bounds(pts)
	return Point{(lo.Lat + hi.Lat) / 2, wrap((lo.Lng + hi.Lng) / 2)}
}

// fit is the center and zoom showing pts in r.
func fit(pts []Point, r ui.Rect) (Point, float64) {
	lo, hi := bounds(pts)
	mid := middle(pts)
	cos := math.Cos(mid.Lat * math.Pi / 180)
	dLat, dLng := max(hi.Lat-lo.Lat, 0.002), max((hi.Lng-lo.Lng)*cos, 0.002)
	k := min(float64(r.H)*0.7/dLat, float64(r.W)*0.8/dLng)
	return mid, math.Min(18, math.Log2(k*360/256))
}

// number returns what groups digits for the locale.
func number() func(n int) string {
	c := ui.Current()
	return func(n int) string {
		return i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
	}
}

// star is a filled five-point star inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer, inner := min(r.W, r.H)/2, min(r.W, r.H)/5
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		th := float64(i) * math.Pi / 5
		x, y := cx+rad*float32(math.Sin(th)), cy-rad*float32(math.Cos(th))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}
