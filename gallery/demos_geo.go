package gallery

import (
	"fmt"
	"math"
	"slices"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/geo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var geoEntries = []Entry{
	{ID: 1486, Name: "MapCanvas", Category: "geo", Summary: "Drawn map that pans and zooms; cue Tick.", Demo: demoGeoMapCanvas},
	{ID: 1487, Name: "Pin", Category: "geo", Summary: "Pin that drops in; cue Drop.", Demo: demoGeoPin},
	{ID: 1488, Name: "Cluster", Category: "geo", Summary: "Pin cluster with count.", Demo: demoGeoCluster},
	{ID: 1489, Name: "LocationSearch", Category: "geo", Summary: "Places search; cue Select.", Demo: demoGeoLocationSearch},
	{ID: 1490, Name: "PlaceCard", Category: "geo", Summary: "Place with rating and hours.", Demo: demoGeoPlaceCard},
	{ID: 1491, Name: "Directions", Category: "geo", Summary: "Route steps.", Demo: demoGeoDirections},
	{ID: 1492, Name: "Distance", Category: "geo", Summary: "Distance badge.", Demo: demoGeoDistance},
	{ID: 1493, Name: "Compass", Category: "geo", Summary: "Needle turning to a heading.", Demo: demoGeoCompass},
	{ID: 1494, Name: "Coordinates", Category: "geo", Summary: "Latitude and longitude fields.", Demo: demoGeoCoordinates},
	{ID: 1495, Name: "RegionSelect", Category: "geo", Summary: "Country and region; cue Select.", Demo: demoGeoRegionSelect},
	{ID: 1496, Name: "StoreLocator", Category: "geo", Summary: "Stores list and map.", Demo: demoGeoStoreLocator},
	{ID: 1497, Name: "DeliveryTracker", Category: "geo", Summary: "Courier moving along a route.", Demo: demoGeoDeliveryTracker},
	{ID: 1498, Name: "Geofence", Category: "geo", Summary: "Radius circle resized; cue Tick.", Demo: demoGeoGeofence},
	{ID: 1499, Name: "Elevation", Category: "geo", Summary: "Elevation profile.", Demo: demoGeoElevation},
	{ID: 1500, Name: "AddressLookup", Category: "geo", Summary: "Address suggestions; cue Select.", Demo: demoGeoAddressLookup},
}

func init() { register(geoEntries...) }

// geoStudio is the Riverbend Clay Co. studio in the Mission.
var geoStudio = geo.Point{Lat: 37.7599, Lng: -122.4148}

// geoWide is a column w DIP wide.
func geoWide(w float32, content func()) ui.Element {
	return ui.Column().Style(s.Width(w)).Children(content)
}

func geoAt(p geo.Point) func() geo.Point { return func() geo.Point { return p } }

func geoMinutes(n int) func() int { return func() int { return n } }

func demoGeoMapCanvas(log func(string)) {
	view := ui.NewSignal(geo.View{Center: geoStudio, Zoom: 14})
	geoWide(480, func() {
		geo.MapCanvas(view, []geo.MapPin{
			{ID: "riverbend", Name: "Riverbend Clay Co.", At: geoStudio},
			{ID: "mission", Name: "Mission Clay Supply", At: geo.Point{Lat: 37.7650, Lng: -122.4190}},
			{ID: "kiln", Name: "Kiln & Wheel Repair", At: geo.Point{Lat: 37.7545, Lng: -122.4060}},
		}, geo.MapCanvasOptions{}).OnChange(func() {
			v := view.Peek()
			log(fmt.Sprintf("center %.4f, %.4f, zoom %g", v.Center.Lat, v.Center.Lng, v.Zoom))
		})
	})
}

func demoGeoPin(log func(string)) {
	ui.Row().Style(s.Width(360), s.Gap(16), s.Justify(s.Center)).Children(func() {
		for i, name := range []string{"Studio", "Clay supply", "Kiln repair"} {
			geo.Pin(name, geo.PinOptions{Tint: [3]int{0, 1, 3}[i], OnClick: func() { log("dropped " + name) }})
		}
	})
}

func demoGeoCluster(log func(string)) {
	ui.Row().Style(s.Width(360), s.Gap(16), s.Justify(s.Center)).Children(func() {
		for _, n := range []int{4, 27, 312, 1840} {
			geo.Cluster(n, geo.ClusterOptions{})
		}
	})
}

func geoPlaces() []geo.Place {
	return []geo.Place{
		{ID: "riverbend", Name: "Riverbend Clay Co.", Address: "2125 Bryant St", Icon: "flame", At: geoStudio},
		{ID: "mission", Name: "Mission Clay Supply", Address: "2414 Mission St", Icon: "package", At: geo.Point{Lat: 37.7650, Lng: -122.4190}},
		{ID: "fogline", Name: "Fogline Ceramics", Address: "2900 18th St", Icon: "store", At: geo.Point{Lat: 37.7620, Lng: -122.4110}},
		{ID: "kiln", Name: "Kiln & Wheel Repair", Address: "1450 Folsom St", Icon: "wrench", At: geo.Point{Lat: 37.7545, Lng: -122.4060}},
		{ID: "dolores", Name: "Dolores Park Café", Address: "501 Dolores St", Icon: "coffee", At: geo.Point{Lat: 37.7610, Lng: -122.4260}},
	}
}

func demoGeoLocationSearch(log func(string)) {
	query, picked, places := ui.NewSignal(""), ui.NewSignal(""), geoPlaces()
	before := ""
	geoWide(420, func() {
		geo.LocationSearch(query, places, picked, geo.LocationSearchOptions{From: geoAt(geoStudio)}).OnChange(func() {
			if id := picked.Peek(); id != before {
				before = id
				log("picked " + places[slices.IndexFunc(places, func(p geo.Place) bool { return p.ID == id })].Name)
			} else {
				log(fmt.Sprintf("query %d runes", utf8.RuneCountInString(query.Peek())))
			}
		})
	})
}

func demoGeoPlaceCard(log func(string)) {
	geoWide(380, func() {
		geo.PlaceCard(func() geo.Place {
			return geo.Place{
				ID: "dolores", Name: "Dolores Park Café", Address: "501 Dolores St, San Francisco", Icon: "coffee", Hours: "7:00–19:00",
				At: geo.Point{Lat: 37.7610, Lng: -122.4260}, Rating: 4.6, Reviews: 1284, Open: true, Photo: productShots()[1],
			}
		}, geo.PlaceCardOptions{})
	})
}

func demoGeoDirections(log func(string)) {
	geoWide(400, func() {
		geo.Directions([]geo.Step{
			{ID: "bryant", Text: "Head north on Bryant St", Turn: "arrow-up", Meters: 350, Minutes: 1},
			{ID: "20th", Text: "Turn left onto 20th St", Turn: "corner-up-left", Meters: 600, Minutes: 2},
			{ID: "mission", Text: "Turn right onto Mission St", Turn: "corner-up-right", Meters: 900, Minutes: 3},
			{ID: "supply", Text: "Mission Clay Supply is on the left", Turn: "arrow-up-left", Meters: 150, Minutes: 1},
		}, geo.DirectionsOptions{Arrive: "Arrive at Mission Clay Supply"})
	})
}

func demoGeoDistance(log func(string)) {
	ui.Column().Style(s.Width(360), s.Gap(10), s.Align(s.Start)).Children(func() {
		geo.Distance(850, geo.DistanceOptions{Icon: "footprints", Minutes: geoMinutes(11)})
		geo.Distance(4200, geo.DistanceOptions{Icon: "bike", Minutes: geoMinutes(16)})
		geo.Distance(12400, geo.DistanceOptions{Icon: "car", Minutes: geoMinutes(68)})
		geo.Distance(4200, geo.DistanceOptions{Icon: "car", Imperial: true})
	})
}

func demoGeoCompass(log func(string)) {
	heading := ui.NewSignal(292)
	ui.Column().Style(s.Width(320), s.Gap(12), s.Align(s.Center)).Children(func() {
		geo.Compass(func() float64 { return float64(heading.Get()) }, geo.CompassOptions{})
		button.Outline("Turn 90°", func() {
			heading.Set((heading.Peek() + 90) % 360)
			log(fmt.Sprintf("heading %d", heading.Peek()))
		})
	})
}

func demoGeoCoordinates(log func(string)) {
	geoWide(420, func() {
		geo.Coordinates(ui.NewSignal(geoStudio), geo.CoordinatesOptions{OnCopy: func() { log("copied") }}).
			OnChange(func() { log("coordinates edited") })
	})
}

func demoGeoRegionSelect(log func(string)) {
	country, region := ui.NewSignal("us"), ui.NewSignal("California")
	countries := []geo.Country{
		{ID: "us", Name: "United States", Regions: []string{"California", "Oregon", "Washington", "New York"}},
		{ID: "ca", Name: "Canada", Regions: []string{"British Columbia", "Ontario", "Quebec"}},
		{ID: "jp", Name: "Japan", Regions: []string{"Tokyo", "Kyoto", "Osaka"}},
		{ID: "mx", Name: "Mexico", Regions: []string{"Jalisco", "Oaxaca", "Yucatán"}},
	}
	ui.Column().Style(s.Width(400), s.Height(300)).Children(func() {
		geo.RegionSelect(countries, country, region, geo.RegionSelectOptions{}).OnChange(func() {
			i := slices.IndexFunc(countries, func(k geo.Country) bool { return k.ID == country.Peek() })
			log(fmt.Sprintf("country %s, region %s", countries[i].Name, region.Peek()))
		})
	})
}

func demoGeoStoreLocator(log func(string)) {
	picked := ui.NewSignal("mission")
	stores := []geo.Store{
		{ID: "mission", Name: "Riverbend Mission", Address: "2125 Bryant St", At: geoStudio, Open: true},
		{ID: "dogpatch", Name: "Riverbend Dogpatch", Address: "901 Minnesota St", At: geo.Point{Lat: 37.7576, Lng: -122.3880}, Open: true},
		{ID: "north-beach", Name: "Riverbend North Beach", Address: "1600 Stockton St", At: geo.Point{Lat: 37.8000, Lng: -122.4100}},
		{ID: "sunset", Name: "Riverbend Sunset", Address: "1220 Irving St", At: geo.Point{Lat: 37.7640, Lng: -122.4700}, Open: true},
	}
	geoWide(440, func() {
		from := geoAt(geo.Point{Lat: 37.7700, Lng: -122.4300})
		geo.StoreLocator(stores, picked, geo.StoreLocatorOptions{From: from}).OnChange(func() {
			log("picked " + stores[slices.IndexFunc(stores, func(k geo.Store) bool { return k.ID == picked.Peek() })].Name)
		})
	})
}

func demoGeoDeliveryTracker(log func(string)) {
	step := ui.NewSignal(3)
	progress := func() float64 { return float64(step.Get()) / 10 }
	ui.Column().Style(s.Width(440), s.Gap(10), s.Align(s.Start)).Children(func() {
		geo.DeliveryTracker([]geo.Point{
			{Lat: 37.7650, Lng: -122.4190}, {Lat: 37.7650, Lng: -122.4150}, {Lat: 37.7625, Lng: -122.4150},
			{Lat: 37.7625, Lng: -122.4120}, {Lat: 37.7599, Lng: -122.4120}, geoStudio,
		}, progress, geo.DeliveryTrackerOptions{
			Courier: "Lucas Martin", Minutes: func() int { return int(math.Round((1 - progress()) * 14)) },
		})
		button.Outline("Advance", func() {
			step.Set(min(10, step.Peek()+3))
			log(fmt.Sprintf("progress %d%%", step.Peek()*10))
		}).Disabled(func() bool { return step.Get() >= 10 })
	})
}

func demoGeoGeofence(log func(string)) {
	radius := ui.NewSignal(500.0)
	geoWide(420, func() {
		geo.Geofence(geoAt(geoStudio), radius, geo.GeofenceOptions{Label: "Studio alert radius"}).
			OnChange(func() { log(fmt.Sprintf("radius %.0f m", radius.Peek())) })
	})
}

func demoGeoElevation(log func(string)) {
	samples := make([]float64, 41)
	for i := range samples {
		x := float64(i) / 40
		samples[i] = math.Round(60 + 210*math.Sin(x*math.Pi) + 30*math.Sin(x*9))
	}
	geoWide(440, func() { geo.Elevation(samples, 5400, geo.ElevationOptions{Title: "Twin Peaks loop"}) })
}

func demoGeoAddressLookup(log func(string)) {
	query, chosen, before := ui.NewSignal("21"), ui.NewSignal(""), ""
	geoWide(420, func() {
		geo.AddressLookup(query, []geo.Address{
			{ID: "bryant", Line: "2125 Bryant St", City: "San Francisco, CA 94110"},
			{ID: "folsom", Line: "2140 Folsom St", City: "San Francisco, CA 94110"},
			{ID: "dolores", Line: "501 Dolores St", City: "San Francisco, CA 94114"},
			{ID: "mission", Line: "2100 Mission St", City: "San Francisco, CA 94110"},
			{ID: "folsom-south", Line: "1450 Folsom St", City: "San Francisco, CA 94103"},
		}, chosen, geo.AddressLookupOptions{}).OnChange(func() {
			was := before
			before = chosen.Peek()
			if before != was && before != "" {
				log("chose " + query.Peek())
			} else {
				log(fmt.Sprintf("query %d runes", utf8.RuneCountInString(query.Peek())))
			}
		})
	})
}
