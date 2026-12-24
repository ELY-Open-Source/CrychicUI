package geo

import (
	"image"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// differ reports whether two pictures differ inside r.
func differ(a, b *image.RGBA, r ui.Rect) bool {
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return true
			}
		}
	}
	return false
}

func TestNumbersFollow(t *testing.T) {
	count, meters, minutes := ui.NewSignal(4), ui.NewSignal(850.0), ui.NewSignal(0)
	tt := open(t, func() {
		Cluster(count, ClusterOptions{})
		Distance(meters, DistanceOptions{Minutes: minutes.Get})
	}, 400, 300)
	settles(t, tt)
	small := rectOf(t, tt, "4 places")
	expect(t, tt, "4", "850 m")
	count.Set(312)
	meters.Set(4200)
	minutes.Set(16)
	settles(t, tt)
	expect(t, tt, "312", "4.2 km", "16 min")
	if big := rectOf(t, tt, "312 places"); big.W <= small.W {
		t.Errorf("312 places are %v wide, 4 places %v", big.W, small.W)
	}
	recovers(t, `geo: Cluster "%d places" needs at least 2 places, got 1`, func() { count.Set(1) })
	count.Set(5)
	recovers(t, `geo: Distance "navigation" needs 0 to 41,000 km`, func() { meters.Set(math.NaN()) })
	meters.Set(1)
	recovers(t, `geo: Distance "navigation" needs minutes >= 0, got -1`, func() { minutes.Set(-1) })
	minutes.Set(0)
}

func TestMapFollowsOutside(t *testing.T) {
	view, changes := ui.NewSignal(View{Center: studio, Zoom: 14}), 0
	pins := listOf(MapPin{ID: "studio", Name: "Studio", At: studio})
	tt := open(t, within(400, func() {
		MapCanvas(view, pins, MapCanvasOptions{}).OnChange(func() { changes++ })
	}), 520, 500)
	settles(t, tt)
	r := rectOf(t, tt, "Map")
	expect(t, tt, "500 m")
	was := tt.Image()
	pins.Set(nil)
	settles(t, tt)
	bare := tt.Image()
	if !differ(was, bare, r) {
		t.Error("a pin that went is still painted")
	}
	view.Set(View{Center: Point{Lat: 37.77, Lng: -122.42}, Zoom: 14})
	settles(t, tt)
	moved := tt.Image()
	if !differ(bare, moved, r) {
		t.Error("the map did not follow its center")
	}
	view.Set(View{Center: Point{Lat: 37.77, Lng: -122.42}, Zoom: 10})
	settles(t, tt)
	if exact(tt, "500 m") || !differ(moved, tt.Image(), r) {
		t.Errorf("the map did not follow its zoom: %q", tt.Texts())
	}
	if changes != 0 {
		t.Errorf("the app's own changes were reported %d times", changes)
	}
	recovers(t, `geo: MapCanvas "Map" needs a view`, func() { view.Set(View{Center: studio, Zoom: 19}) })
	view.Set(View{Center: studio, Zoom: 14})
	recovers(t, `geo: MapCanvas "Map" duplicate key a`, func() {
		pins.Set([]MapPin{{ID: "a", Name: "Kiln", At: studio}, {ID: "a", Name: "Wheel", At: studio}})
	})
	pins.Set(nil)
}

func TestZoomLimitHandsFocusOn(t *testing.T) {
	view := ui.NewSignal(View{Center: studio, Zoom: 17})
	tt := open(t, within(400, func() { MapCanvas(view, []MapPin(nil), MapCanvasOptions{}) }), 520, 500)
	settles(t, tt)
	if err := tt.Focus("Zoom in"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if view.Peek().Zoom != 18 || !tt.Focused("Zoom out") {
		t.Errorf("zoom %v, focus on Zoom out %v", view.Peek().Zoom, tt.Focused("Zoom out"))
	}
}

func TestPicksFollowOutside(t *testing.T) {
	picked, query, changes := ui.NewSignal(""), ui.NewSignal(""), 0
	heard := func() { changes++ }
	tt := open(t, func() {
		StoreLocator(locatorStores(), picked, StoreLocatorOptions{}).OnChange(heard)
		LocationSearch(query, searchPlaces(), picked, LocationSearchOptions{}).OnChange(heard)
	}, 520, 900)
	settles(t, tt)
	was, r := tt.Image(), rectOf(t, tt, "Stores")
	picked.Set("dogpatch")
	settles(t, tt)
	if !tt.Checked("Riverbend Dogpatch") || !differ(was, tt.Image(), r) {
		t.Error("the locator did not follow its pick")
	}
	picked.Set("mission")
	query.Set("clay supply")
	settles(t, tt)
	if !tt.Checked("Mission Clay Supply") || exact(tt, "Dolores Park Café") {
		t.Errorf("the search did not follow: %q", tt.Texts())
	}
	if changes != 0 {
		t.Errorf("the app's own changes were reported %d times", changes)
	}
	recovers(t, `geo: StoreLocator "Stores" has no store "oakland"`, func() { picked.Set("oakland") })
	picked.Set("")
}

func TestRegionFollowsOutside(t *testing.T) {
	country, region, changes := ui.NewSignal("us"), ui.NewSignal(""), 0
	tt := open(t, func() {
		RegionSelect(regionCountries(), country, region, RegionSelectOptions{}).OnChange(func() { changes++ })
	}, 520, 600)
	settles(t, tt)
	region.Set("Oregon")
	tt.Frame()
	if !tt.Checked("Oregon") {
		t.Error("the region did not follow")
	}
	region.Set("")
	country.Set("ca")
	settles(t, tt)
	expect(t, tt, "Canada", "Ontario")
	if exact(tt, "Oregon") || changes != 0 {
		t.Errorf("texts %q, %d changes", tt.Texts(), changes)
	}
	recovers(t, `geo: RegionSelect region "Oregon" is not in "Canada"`, func() { region.Set("Oregon") })
	region.Set("")
}

func TestRegionMenuKeys(t *testing.T) {
	country, region := ui.NewSignal("us"), ui.NewSignal("")
	tt := open(t, func() { RegionSelect(regionCountries(), country, region, RegionSelectOptions{}) }, 520, 600)
	settles(t, tt)
	before := baseline()
	if err := tt.Focus("United States"); err != nil {
		t.Fatal(err)
	}
	for _, k := range []ui.Key{ui.KeyEnter, ui.KeyDown, ui.KeyEnter} {
		tt.Key(0, k)
		settles(t, tt)
	}
	if country.Peek() != "ca" {
		t.Errorf("the keys chose %q", country.Peek())
	}
	cues(t, before, sound.Open, sound.Select)
}

func TestDirectionsFollow(t *testing.T) {
	steps := listOf(Step{ID: "north", Text: "Head north", Turn: "arrow-up", Meters: 350, Minutes: 30})
	tt := open(t, func() { Directions(steps, DirectionsOptions{}) }, 520, 600)
	settles(t, tt)
	steps.Set([]Step{{ID: "north", Text: "Head north-east", Turn: "arrow-up-right", Meters: 350, Minutes: 30},
		{ID: "left", Text: "Turn left", Turn: "corner-up-left", Meters: 1650, Minutes: 38}})
	settles(t, tt)
	expect(t, tt, "Head north-east", "Turn left", "2.0 km", "1 h 8 min")
	if exact(tt, "Head north") {
		t.Error("the old step stayed")
	}
	recovers(t, `geo: Directions "Directions" needs steps`, func() { steps.Set(nil) })
	steps.Set([]Step{{ID: "go", Text: "Go", Turn: "arrow-up"}})
}

func TestElevationFollows(t *testing.T) {
	samples, length := listOf(100.0, 150, 120, 180), ui.NewSignal(5400.0)
	tt := open(t, within(420, func() { Elevation(samples, length, ElevationOptions{}) }), 520, 600)
	settles(t, tt)
	read, head := rectOf(t, tt, "High 180 m"), rectOf(t, tt, "Elevation")
	at := ui.Point{X: read.X + 385, Y: (head.Y + head.H + read.Y) / 2}
	tt.MoveTo(at)
	tt.Frame()
	expect(t, tt, "180 m at 5.4 km")
	// The hovered sample goes, then the pointer leaves.
	samples.Set([]float64{100, 200})
	length.Set(2000)
	tt.Frame()
	expect(t, tt, "+100 m", "High 200 m", "2.0 km")
	tt.MoveTo(ui.Point{X: at.X - 5, Y: at.Y})
	tt.Frame()
	expect(t, tt, "200 m at 2.0 km")
	tt.MoveTo(ui.Point{X: 500, Y: 590})
	tt.Frame()
	expect(t, tt, "High 200 m")
	recovers(t, `geo: Elevation "Elevation" needs 2 to 200 samples, got 1`, func() { samples.Set([]float64{1}) })
	samples.Set([]float64{1, 2})
}

func TestGeofenceKeysAndOutside(t *testing.T) {
	center, radius, changes := ui.NewSignal(studio), ui.NewSignal(500.0), 0
	tt := open(t, within(420, func() {
		Geofence(center.Get, radius, GeofenceOptions{}).OnChange(func() { changes++ })
	}), 520, 600)
	settles(t, tt)
	r := rectOf(t, tt, "Radius")
	box := ui.Rect{X: 30, Y: r.Y + r.H + 20, W: 380, H: 150}
	was := tt.Image()
	center.Set(Point{Lat: 37.77, Lng: -122.42})
	settles(t, tt)
	moved := tt.Image()
	radius.Set(1500)
	settles(t, tt)
	expect(t, tt, "1.5 km")
	if !differ(was, moved, box) || !differ(moved, tt.Image(), box) || changes != 0 {
		t.Errorf("the map did not follow, or %d changes of the app were reported", changes)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if radius.Peek() != 1450 || changes != 3 {
		t.Errorf("the arrows gave %v, %d changes", radius.Peek(), changes)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if radius.Peek() != 2000 || changes != 4 {
		t.Errorf("the end gave %v, %d changes", radius.Peek(), changes)
	}
	recovers(t, `geo: Geofence "Radius" needs a radius from 100 to 2000`, func() { radius.Set(3000) })
	radius.Set(500)
}

func TestTrackerRejectsLater(t *testing.T) {
	progress := ui.NewSignal(0.3)
	route := listOf(studio, Point{Lat: 37.7650, Lng: -122.4190})
	tt := open(t, func() { DeliveryTracker(route, progress, DeliveryTrackerOptions{Courier: "Lucas Martin"}) }, 520, 600)
	settles(t, tt)
	was := tt.Image()
	route.Set([]Point{studio, {Lat: 37.7599, Lng: -122.4260}})
	settles(t, tt)
	if !differ(was, tt.Image(), ui.Rect{X: 12, Y: 12, W: 480, H: 160}) {
		t.Error("the map did not follow its route")
	}
	recovers(t, `geo: DeliveryTracker "Lucas Martin" needs`, func() { progress.Set(1.5) })
	progress.Set(1)
}

func TestAddressFollowsOutside(t *testing.T) {
	query, chosen, changes := ui.NewSignal("21"), ui.NewSignal(""), 0
	list := listOf(Address{ID: "bryant", Line: "2125 Bryant St", City: "San Francisco"}, Address{ID: "folsom", Line: "2140 Folsom St", City: "San Francisco"})
	tt := open(t, func() { AddressLookup(query, list, chosen, AddressLookupOptions{}).OnChange(func() { changes++ }) }, 520, 600)
	settles(t, tt)
	chosen.Set("folsom")
	settles(t, tt)
	expect(t, tt, "2140 Folsom St, San Francisco")
	if _, ok := tt.Find("2125 Bryant St, San Francisco"); ok || changes != 0 {
		t.Errorf("suggestions stayed beside the pick, or %d changes were reported", changes)
	}
	recovers(t, `needs a query and a listed chosen address`, func() { list.Set(list.Peek()[:1]) })
	chosen.Set("")
}

func TestSpacingScales(t *testing.T) {
	var c *ui.Context
	tt := open(t, func() {
		c = ui.Current()
		Pin("Studio", PinOptions{})
		Compass(90, CompassOptions{})
		Cluster(4, ClusterOptions{})
		within(320, func() { MapCanvas(ui.NewSignal(View{Center: studio, Zoom: 14}), []MapPin(nil), MapCanvasOptions{}) })()
	}, 500, 900)
	settles(t, tt)
	names := []string{"Studio", "Heading", "4 places", "Map"}
	size := func() (all []float32) {
		for _, name := range names {
			all = append(all, rectOf(t, tt, name).H)
		}
		return all
	}
	gap := func() float32 {
		m, b := rectOf(t, tt, "Map"), rectOf(t, tt, "Zoom in")
		return b.Y - m.Y
	}
	was, near := size(), gap()
	theme := ui.LightTheme()
	theme.Spacing = 5
	c.SetTheme(theme)
	settles(t, tt)
	for i, now := range size() {
		if now < was[i]*1.15 {
			t.Errorf("%s went from %v to %v high at spacing 5", names[i], was[i], now)
		}
	}
	if now := gap(); math.Abs(float64(now-near-2)) > 0.6 {
		t.Errorf("the zoom buttons' inset went from %v to %v", near, now)
	}
}

func TestCopyHoldsTwoSeconds(t *testing.T) {
	at := ui.NewSignal(studio)
	tt := open(t, func() { Coordinates(at, CoordinatesOptions{}) }, 520, 500)
	settles(t, tt)
	click(t, tt, "Copy")
	expect(t, tt, "Copied")
	tt.Advance(1900 * time.Millisecond)
	expect(t, tt, "Copied")
	tt.Advance(300 * time.Millisecond)
	if exact(tt, "Copied") || slices.Index(tt.Texts(), "Copy") < 0 {
		t.Errorf("after two seconds: %q", tt.Texts())
	}
	recovers(t, `geo: Coordinates "Latitude" needs latitude ±85`, func() { at.Set(Point{Lat: 90}) })
	at.Set(studio)
}

func TestHoverKeepsChosenLook(t *testing.T) {
	country, region, picked := ui.NewSignal("us"), ui.NewSignal("Oregon"), ui.NewSignal("mission")
	tt := open(t, func() {
		RegionSelect(regionCountries(), country, region, RegionSelectOptions{})
		StoreLocator(locatorStores(), picked, StoreLocatorOptions{})
	}, 520, 700)
	settles(t, tt)
	was := tt.Image()
	for name, same := range map[string]bool{"Oregon": true, "Washington": false, "Riverbend Mission": true, "Riverbend Dogpatch": false} {
		if err := tt.Hover(name); err != nil {
			t.Fatal(err)
		}
		settles(t, tt)
		if differ(was, tt.Image(), rectOf(t, tt, name)) == same {
			t.Errorf("hovering %s: same look %v, want %v", name, !same, same)
		}
	}
}
