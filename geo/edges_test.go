package geo

import (
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestGeofenceRejectsSteps(t *testing.T) {
	for _, step := range []float64{math.Inf(1), 5000} {
		panics(t, "steps", func() { Geofence(always(studio), ui.NewSignal(500.0), GeofenceOptions{Step: step}) })
	}
}

func TestMapCanvasPanWrapsAndClamps(t *testing.T) {
	view := ui.NewSignal(View{Center: Point{Lat: 85, Lng: 0}, Zoom: 3})
	changes := 0
	tt := open(t, within(400, func() {
		MapCanvas(view, []MapPin(nil), MapCanvasOptions{MinZoom: 3}).OnChange(func() { changes++ })
	}), 520, 500)
	settles(t, tt)
	r := rectOf(t, tt, "Map")
	x, y := r.X+r.W/2, r.Y+r.H/2
	drag := func(dx, dy float32) {
		press(tt, x, y)
		tt.MoveTo(ui.Point{X: x + dx, Y: y + dy})
		tt.Frame()
		release(tt, x+dx, y+dy)
	}
	drag(0, 60)
	if got := view.Peek().Center; changes != 0 || got != (Point{Lat: 85, Lng: 0}) {
		t.Errorf("a pan clamped at the pole reported %d changes, center %v", changes, got)
	}
	// One long drag passes 540 degrees here.
	x = r.X + 10
	drag(400, 0)
	if lng := view.Peek().Center.Lng; !(lng >= -180 && lng <= 180) || lng == 0 || changes == 0 {
		t.Errorf("a long pan left longitude %v, %d changes", lng, changes)
	}
}

func TestAntimeridian(t *testing.T) {
	r := ui.Rect{X: 0, Y: 0, W: 400, H: 300}
	x, _ := project(Point{Lng: -179.99}, Point{Lng: 179.99}, 12, r)
	if x < 0 || x > 400 {
		t.Errorf("a pin 0.02° away across the antimeridian projects to x %v", x)
	}
	mid, zoom := fit([]Point{{Lng: 179.99}, {Lng: -179.99}}, r)
	if math.Abs(math.Abs(mid.Lng)-180) > 0.001 || zoom < 10 {
		t.Errorf("fitting across the antimeridian gave center %v zoom %v", mid, zoom)
	}
}

func TestLongCopyStaysInside(t *testing.T) {
	u := Units{Kilometers: "Approximately %s kilometers", Meters: "Approximately %s meters"}
	walk := "Estimated walking time %d minutes"
	for _, c := range []struct {
		name  string
		view  func()
		texts []string
	}{
		{"Directions", func() {
			Directions([]Step{{ID: "north", Text: "Head north", Turn: "arrow-up", Meters: 2000, Minutes: 7}}, DirectionsOptions{Time: walk, Units: u})
		}, []string{"Directions", "Approximately 2.0 kilometers", "Estimated walking time 7 minutes"}},
		{"Distance", func() {
			Distance(2000, DistanceOptions{Minutes: always(7), Time: walk, Units: u})
		}, []string{"Approximately 2.0 kilometers", "Estimated walking time 7 minutes"}},
		{"Elevation", func() {
			Elevation([]float64{100, 180}, 2000, ElevationOptions{High: "Highest point on the whole route %s", Low: "Lowest point on the whole route %s", Units: u})
		}, []string{"Highest point on the whole route Approximately 180 meters", "Lowest point on the whole route Approximately 100 meters", "Approximately 2.0 kilometers"}},
		{"Geofence", func() {
			Geofence(always(studio), ui.NewSignal(500.0), GeofenceOptions{Units: Units{Meters: "Approximately %s meters from the studio", Kilometers: "Approximately %s kilometers from the studio"}})
		}, []string{"Approximately 100 meters from the studio", "Approximately 2.0 kilometers from the studio"}},
	} {
		tt := open(t, within(320, c.view), 520, 900)
		settles(t, tt)
		for _, text := range c.texts {
			r, ok := tt.Find(text)
			if !ok {
				t.Errorf("%s: %q missing: %q", c.name, text, tt.Texts())
				continue
			}
			inside(t, c.name+" "+text, r, 10, 330)
		}
		if c.name == "Geofence" {
			lo, _ := tt.Find(c.texts[0])
			hi, _ := tt.Find(c.texts[1])
			if room := hi.X - (lo.X + lo.W); room < 80 {
				t.Errorf("Geofence leaves the slider %v DIP", room)
			}
		}
	}
}

func TestTerrainSeamless(t *testing.T) {
	shot := func(lat, lng float64) *image.RGBA {
		view := ui.NewSignal(View{Center: Point{Lat: lat, Lng: lng}, Zoom: 14})
		tt := open(t, within(400, func() { MapCanvas(view, []MapPin(nil), MapCanvasOptions{}) }), 420, 400)
		settles(t, tt)
		return tt.Image()
	}
	// 37.75 shows parks; 37.72 shows a river band.
	for _, lat := range []float64{37.75, 37.72} {
		a, b := shot(lat, 180), shot(lat, -180)
		diff := 0
		for i := 0; i < len(a.Pix); i += 4 {
			if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] {
				diff++
			}
		}
		if diff > 200 {
			t.Errorf("at latitude %v the map at +180° and -180° differs in %d pixels", lat, diff)
		}
	}
}

func TestPinPaintsInsideItsBox(t *testing.T) {
	tt := open(t, func() { Pin("Studio", PinOptions{}) }, 400, 300)
	settles(t, tt)
	b := rectOf(t, tt, "Studio")
	img := tt.Image()
	bg := img.RGBAAt(2, 2)
	// The box sits under 4 DIP of padding, 64 tall.
	bottom := int(b.Y + 4 + 64)
	for y := bottom; y < bottom+2; y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			if img.RGBAAt(x, y) != bg {
				t.Fatalf("pin paint at %d,%d below its box", x, y)
			}
		}
	}
}
