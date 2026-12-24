package geo

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCoordinatesEdits(t *testing.T) {
	at := ui.NewSignal(studio)
	changes, copied := 0, false
	tt := open(t, func() {
		Coordinates(at, CoordinatesOptions{OnCopy: func() { copied = true }}).OnChange(func() { changes++ })
	}, 520, 500)
	settles(t, tt)
	if !exact(tt, "37°45′36″N") || !exact(tt, "122°24′53″W") {
		t.Fatalf("coordinate texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("95")
	tt.Frame()
	if at.Peek() != studio || changes != 0 || !exact(tt, "Enter a number from -85 to 85") {
		t.Errorf("an out-of-range latitude changed the point to %v: %q", at.Peek(), tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("-33.8688")
	tt.Frame()
	settles(t, tt)
	if got := at.Peek(); got.Lat != -33.8688 || got.Lng != studio.Lng || !exact(tt, "33°52′08″S") {
		t.Errorf("valid latitude gave %v, %q", got, tt.Texts())
	}
	if exact(tt, "Enter a number from -85 to 85") || changes == 0 {
		t.Errorf("error stayed or no change reported (%d)", changes)
	}
	before := baseline()
	click(t, tt, "Copy")
	cues(t, before, sound.Pop)
	if tt.Clipboard() != "-33.8688,-122.4148" || !exact(tt, "Copied") || !copied {
		t.Errorf("clipboard %q, texts %q", tt.Clipboard(), tt.Texts())
	}
	// An outside point rewrites the fields and clears Copied.
	changes = 0
	at.Set(Point{Lat: 51.5074, Lng: -0.1278})
	tt.Frame()
	tt.Frame()
	if exact(tt, "Copied") || !exact(tt, "51°30′27″N") || changes != 0 {
		t.Errorf("outside change left %q", tt.Texts())
	}
	// The field holds the new latitude; a digit extends it.
	lat := rectOf(t, tt, "Latitude")
	tt.ClickAt(ui.Point{X: lat.X + 20, Y: lat.Y + lat.H + 18})
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Type("1")
	tt.Frame()
	if at.Peek().Lat != 51.50741 || changes != 1 {
		t.Errorf("typing after an outside change gave latitude %v, %d changes", at.Peek().Lat, changes)
	}
}

func regionCountries() []Country {
	return []Country{
		{ID: "us", Name: "United States", Regions: []string{"California", "Oregon", "Washington"}},
		{ID: "ca", Name: "Canada", Regions: []string{"British Columbia", "Ontario"}},
	}
}

func TestRegionSelectPicks(t *testing.T) {
	country, region := ui.NewSignal("us"), ui.NewSignal("California")
	countries, changes := regionCountries(), 0
	tt := open(t, func() {
		RegionSelect(countries, country, region, RegionSelectOptions{}).OnChange(func() { changes++ })
	}, 520, 600)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Oregon")
	if region.Peek() != "Oregon" || changes != 1 {
		t.Fatalf("region %q, %d changes", region.Peek(), changes)
	}
	cues(t, before, sound.Select)
	before = baseline()
	click(t, tt, "Oregon")
	cues(t, before)
	before = baseline()
	click(t, tt, "United States")
	settles(t, tt)
	click(t, tt, "Canada")
	if country.Peek() != "ca" || region.Peek() != "" || changes != 2 {
		t.Errorf("country %q region %q after switching, %d changes", country.Peek(), region.Peek(), changes)
	}
	cues(t, before, sound.Open, sound.Select)
	settles(t, tt)
	if !exact(tt, "Ontario") || exact(tt, "Oregon") {
		t.Errorf("regions did not follow the country: %q", tt.Texts())
	}
}

func TestRegionSelectRejects(t *testing.T) {
	country, region := ui.NewSignal("us"), ui.NewSignal("Ontario")
	panics(t, "not in", func() { RegionSelect(regionCountries(), country, region, RegionSelectOptions{}) })
	country, region = ui.NewSignal("atlantis"), ui.NewSignal("")
	panics(t, "listed country", func() { RegionSelect(regionCountries(), country, region, RegionSelectOptions{}) })
	country = ui.NewSignal("ca")
	panics(t, "repeated", func() {
		RegionSelect([]Country{{ID: "ca", Name: "Canada", Regions: []string{"Ontario", "Ontario"}}}, country, region, RegionSelectOptions{})
	})
}

func TestRegionSelectKeepsIdentity(t *testing.T) {
	country, region := ui.NewSignal("us"), ui.NewSignal("")
	countries := listOf(regionCountries()...)
	tt := open(t, func() {
		RegionSelect(countries, country, region, RegionSelectOptions{})
	}, 520, 600)
	settles(t, tt)
	swapUnderPress(t, tt, "Oregon", func() {
		next := regionCountries()
		next[0].Regions[0], next[0].Regions[1] = next[0].Regions[1], next[0].Regions[0]
		countries.Set(next)
	})
	if region.Peek() == "California" {
		t.Error("the region that slid under the pointer was picked")
	}
}

func locatorStores() []Store {
	return []Store{
		{ID: "mission", Name: "Riverbend Mission", Address: "2125 Bryant St", At: studio, Open: true},
		{ID: "dogpatch", Name: "Riverbend Dogpatch", Address: "901 Minnesota St", At: Point{Lat: 37.7576, Lng: -122.3880}},
	}
}

func TestStoreLocatorPicks(t *testing.T) {
	picked, changes := ui.NewSignal(""), 0
	tt := open(t, func() {
		StoreLocator(locatorStores(), picked, StoreLocatorOptions{From: always(studio)}).OnChange(func() { changes++ })
	}, 520, 700)
	settles(t, tt)
	if !exact(tt, "0 m") || !exact(tt, "Closed") {
		t.Errorf("store texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Riverbend Dogpatch")
	if picked.Peek() != "dogpatch" || changes != 1 {
		t.Fatalf("picked %q, %d changes", picked.Peek(), changes)
	}
	cues(t, before, sound.Select)
	if !moving(tt) {
		t.Error("the map did not move to the picked store")
	}
	before = baseline()
	settles(t, tt)
	click(t, tt, "Riverbend Dogpatch")
	cues(t, before)
	panics(t, "no store", func() { StoreLocator(locatorStores(), ui.NewSignal("oakland"), StoreLocatorOptions{}) })
}

func TestDeliveryTrackerProgress(t *testing.T) {
	progress := ui.NewSignal(0.3)
	route := []Point{{Lat: 37.7650, Lng: -122.4190}, {Lat: 37.7625, Lng: -122.4150}, studio}
	tt := open(t, func() {
		DeliveryTracker(route, progress, DeliveryTrackerOptions{Courier: "Lucas Martin", Minutes: always(10)})
	}, 520, 600)
	settles(t, tt)
	if !exact(tt, "Arriving in 10 min") {
		t.Fatalf("tracker texts %q", tt.Texts())
	}
	progress.Set(1)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	mid := tt.Image()
	settles(t, tt)
	if !exact(tt, "Delivered") {
		t.Errorf("finished tracker texts %q", tt.Texts())
	}
	// Mid-glide, the map differs from where the courier ends.
	end := tt.Image()
	same := true
	for y := 12; y < 180 && same; y++ {
		for x := 12; x < 500; x++ {
			if mid.RGBAAt(x, y) != end.RGBAAt(x, y) {
				same = false
				break
			}
		}
	}
	if same {
		t.Error("the courier jumped instead of moving")
	}
	panics(t, "progress", func() {
		DeliveryTracker(route, 1.5, DeliveryTrackerOptions{Courier: "Lucas Martin"})
	})
}

func TestGeofenceSlides(t *testing.T) {
	radius := ui.NewSignal(500.0)
	changes := 0
	tt := open(t, within(420, func() {
		Geofence(always(studio), radius, GeofenceOptions{}).OnChange(func() { changes++ })
	}), 520, 600)
	settles(t, tt)
	lo := rectOf(t, tt, "100 m")
	hi := rectOf(t, tt, "2.0 km")
	before := baseline()
	x, y := (lo.X+lo.W+hi.X)/2, lo.Y+lo.H/2
	press(tt, x, y)
	release(tt, x, y)
	got := radius.Peek()
	if got <= 900 || got >= 1200 || math.Mod(got, 50) != 0 || changes != 1 {
		t.Errorf("halfway press gave radius %v, %d changes", got, changes)
	}
	cues(t, before, sound.Tick)
	var u Units
	u.fill()
	if !exact(tt, span(got, false, u)) {
		t.Errorf("radius text missing: %q", tt.Texts())
	}
	panics(t, "radius", func() { Geofence(always(studio), ui.NewSignal(50.0), GeofenceOptions{}) })
	panics(t, "steps", func() { Geofence(always(studio), ui.NewSignal(500.0), GeofenceOptions{Step: 0.01}) })
}

func TestElevationTotalsAndHover(t *testing.T) {
	samples := []float64{100, 150, 120, 180}
	tt := open(t, within(420, func() {
		Elevation(samples, 5400, ElevationOptions{})
	}), 520, 600)
	settles(t, tt)
	expect(t, tt, "+110 m", "−30 m", "High 180 m", "Low 100 m", "5.4 km")
	read := rectOf(t, tt, "High 180 m")
	head := rectOf(t, tt, "Elevation")
	// The chart sits between the heading and the readout.
	y := (head.Y + head.H + read.Y) / 2
	tt.MoveTo(ui.Point{X: read.X + (420-32)*1.5/4, Y: y})
	tt.Frame()
	if !exact(tt, "150 m at 1.8 km") {
		t.Errorf("hovering the second sample shows %q", tt.Texts())
	}
	panics(t, "samples", func() { Elevation([]float64{1}, 100, ElevationOptions{}) })
	panics(t, "heights", func() { Elevation([]float64{1, 10000}, 100, ElevationOptions{}) })
}

func TestAddressLookupSuggests(t *testing.T) {
	query, chosen, changes := ui.NewSignal(""), ui.NewSignal(""), 0
	addresses := []Address{
		{ID: "bryant", Line: "2125 Bryant St", City: "San Francisco, CA 94110"},
		{ID: "folsom", Line: "2140 Folsom St", City: "San Francisco, CA 94110"},
		{ID: "dolores", Line: "501 Dolores St", City: "San Francisco, CA 94114"},
	}
	tt := open(t, func() {
		AddressLookup(query, addresses, chosen, AddressLookupOptions{}).OnChange(func() { changes++ })
	}, 520, 600)
	settles(t, tt)
	click(t, tt, "Start typing an address")
	tt.Type("21")
	tt.Frame()
	settles(t, tt)
	if exact(tt, "501 Dolores St") || !exact(tt, "San Francisco, CA 94110") {
		t.Fatalf("suggestions %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "2140 Folsom St, San Francisco, CA 94110")
	if chosen.Peek() != "folsom" || query.Peek() != "2140 Folsom St, San Francisco, CA 94110" || changes != 2 {
		t.Fatalf("chosen %q query %q, %d changes", chosen.Peek(), query.Peek(), changes)
	}
	cues(t, before, sound.Select)
	click(t, tt, "Start typing an address")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zzz")
	tt.Frame()
	settles(t, tt)
	if chosen.Peek() != "" || !exact(tt, "No matching addresses") {
		t.Errorf("editing kept %q, texts %q", chosen.Peek(), tt.Texts())
	}
	panics(t, "repeated", func() {
		AddressLookup(query, []Address{addresses[0], addresses[0]}, chosen, AddressLookupOptions{})
	})
}
