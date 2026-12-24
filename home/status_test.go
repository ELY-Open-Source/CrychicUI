package home

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
)

func TestPlugDraw(t *testing.T) {
	on, watts, today := sig(true), sig(42.6), sig(0.38)
	tt := open(t, func() { Plug("Desk lamp plug", on, watts, PlugOptions{Today: today.Get}) }, 420, 300)
	shows(t, tt, "42.6 W", "0.38 kWh today")
	watts.Set(50)
	today.Set(0.4)
	tt.Frame()
	shows(t, tt, "50.0 W", "0.40 kWh today")
	clicked(t, tt, "Switch Desk lamp plug", sound.Toggle)
	holds(t, "plug", on, false)
	shows(t, tt, "0.0 W")
	today.Set(0)
	tt.Frame()
	hides(t, tt, "0.00 kWh today")
	text := `home: Plug "Plug" needs an on state, 0 to 1e5 watts and 0 to 1e6 kWh today`
	refuses(t, text, func() { Plug("Plug", on, -1, PlugOptions{}) })
	refuses(t, text, func() { Plug("Plug", on, 1, PlugOptions{Today: always(-1.0)}) })
}

func TestSpeakerPlayAndVolume(t *testing.T) {
	playing, volume := sig(true), sig(0.3)
	track := sig(Track{Title: "Holocene", Artist: "Bon Iver"})
	tt := open(t, func() { Speaker("Kitchen speaker", track.Get, playing, volume, SpeakerOptions{}) }, 420, 300)
	moves(t, tt, "a playing speaker", true)
	clicked(t, tt, "Pause", sound.Tap)
	tt.Advance(2 * time.Second)
	holds(t, "pause", playing, false)
	moves(t, tt, "a paused speaker", false)
	uitest.Find(t, tt, "Play")
	clicked(t, tt, "Volume", sound.Tick)
	holds(t, "volume", volume, 0.5)
	track.Set(Track{Title: "Towers", Art: bitmap()})
	tt.Frame()
	shows(t, tt, "Towers")
	hides(t, tt, "Holocene", "Bon Iver")
	text := `home: Speaker "S" needs a track title, a playing state and a volume of 0 to 1`
	refuses(t, text, func() { Speaker("S", track.Get, playing, sig(2.0), SpeakerOptions{}) })
	refuses(t, text, func() { Speaker("S", always(Track{}), playing, volume, SpeakerOptions{}) })
}

func TestAirQualityBands(t *testing.T) {
	index := sig(0)
	tt := open(t, func() { AirQuality(index.Get, AirQualityOptions{}) }, 420, 400)
	for _, tc := range []struct {
		aqi  int
		want string
	}{{0, "Good"}, {50, "Good"}, {51, "Moderate"}, {100, "Moderate"}, {101, "Poor"}, {200, "Poor"}, {201, "Hazardous"}, {500, "Hazardous"}} {
		shows(t, open(t, func() { AirQuality(always(tc.aqi), AirQualityOptions{}) }, 420, 400), tc.want)
		index.Set(tc.aqi)
		tt.Advance(2 * time.Second)
		shows(t, tt, tc.want)
	}
	moves(t, tt, "the ring", false)
	refuses(t, `home: AirQuality "Air quality" needs an index of 0 to 500, got 501`, func() { AirQuality(always(501), AirQualityOptions{}) })
	refuses(t, `home: AirQuality item "PM10" is blank or repeated`, func() {
		AirQuality(always(10), AirQualityOptions{Pollutants: always([]Pollutant{{"1", "PM10", "1", "x"}, {"2", "PM10", "2", "x"}})})
	})
	refuses(t, `home: AirQuality pollutant "PM10" needs a value`, func() {
		AirQuality(always(10), AirQualityOptions{Pollutants: always([]Pollutant{{ID: "1", Name: "PM10"}})})
	})
}

func TestAirQualityReadingsFollow(t *testing.T) {
	list := lists(Pollutant{"p", "PM10", "14", "µg/m³"})
	tt := open(t, func() { AirQuality(always(42), AirQualityOptions{Pollutants: list.Get}) }, 420, 400)
	shows(t, tt, "PM10", "14")
	list.Set([]Pollutant{{"p", "PM10", "15", "µg/m³"}, {"c", "CO₂", "640", "ppm"}})
	tt.Frame()
	shows(t, tt, "15", "CO₂", "640")
	hides(t, tt, "14")
}

func TestHumidityBands(t *testing.T) {
	percent := sig(50.0)
	tt := open(t, func() { Humidity(percent, HumidityOptions{}) }, 420, 400)
	for v, want := range map[float64]string{39.9: "Dry", 40: "Comfortable", 60: "Comfortable", 60.1: "Humid"} {
		shows(t, open(t, func() { Humidity(v, HumidityOptions{}) }, 420, 400), want)
		percent.Set(v)
		tt.Advance(2 * time.Second)
		shows(t, tt, want)
	}
	text := `home: Humidity "Humidity" needs 0 to 100 percent and a band inside it`
	refuses(t, text, func() { Humidity(50, HumidityOptions{Low: 60, High: 40}) })
	refuses(t, text, func() { Humidity(101, HumidityOptions{}) })
}

func TestSensorsSummary(t *testing.T) {
	sensors := lists(Sensor{ID: "f", Name: "Front door", Open: true}, Sensor{ID: "k", Name: "Kitchen window", Kind: WindowSensor, Open: true},
		Sensor{ID: "b", Name: "Back door"})
	tt := open(t, func() { Sensors(sensors, SensorsOptions{}) }, 420, 400)
	shows(t, tt, "2 open")
	sensors.Set([]Sensor{{ID: "b", Name: "Back door"}})
	tt.Frame()
	shows(t, tt, "All closed")
	sensors.Set([]Sensor{{ID: "b", Name: "Back door", Room: "Hall", Since: "Open 2 min", Open: true}})
	tt.Frame()
	shows(t, tt, "1 open", "Open", "Hall", "Open 2 min")
	sensors.Set(nil)
	tt.Frame()
	shows(t, tt, "No sensors yet")
	hides(t, tt, "All closed")
	refuses(t, `home: Sensors sensor "Gate" has an unknown kind`, func() { Sensors([]Sensor{{Name: "Gate", Kind: 7}}, SensorsOptions{}) })
	refuses(t, `home: Sensors item "A" is blank or repeated`,
		func() { Sensors([]Sensor{{ID: "1", Name: "A"}, {ID: "2", Name: "A"}}, SensorsOptions{}) })
}

func TestAutomationSwitch(t *testing.T) {
	on := sig(true)
	r := Rule{Name: "Sunset lights", When: "The sun sets", Then: "Lights on", WhenIcon: "sunset", ThenIcon: "lightbulb"}
	tt := open(t, func() { Automation(r, on, AutomationOptions{}) }, 420, 400)
	clicked(t, tt, "Switch Sunset lights", sound.Toggle)
	holds(t, "rule", on, false)
	refuses(t, `home: Automation "R" needs a when, a then, their icons and an on state`,
		func() { Automation(Rule{Name: "R", When: "w", Then: "t"}, on, AutomationOptions{}) })
}

func TestVacuumRun(t *testing.T) {
	state, battery := sig(Docked), sig(0.86)
	tt := open(t, func() { Vacuum("Robo vacuum", state, battery, VacuumOptions{}) }, 420, 500)
	moves(t, tt, "a docked vacuum", false)
	clicked(t, tt, "Dock")
	clicked(t, tt, "Start", sound.Tap)
	tt.Advance(2 * time.Second)
	holds(t, "start", state, Cleaning)
	shows(t, tt, "Cleaning")
	moves(t, tt, "a cleaning vacuum", true)
	uitest.Click(t, tt, "Dock")
	holds(t, "dock", state, Returning)
	tt.Advance(2 * time.Second)
	moves(t, tt, "a returned vacuum", false)
	uitest.Click(t, tt, "Start")
	holds(t, "start from returning", state, Cleaning)
	battery.Set(0.1)
	tt.Frame()
	shows(t, tt, "10%")
	text := `home: Vacuum "V" needs a known state and a battery of 0 to 1`
	refuses(t, text, func() { Vacuum("V", state, 2, VacuumOptions{}) })
	refuses(t, text, func() { Vacuum("V", sig(VacuumState(3)), 1, VacuumOptions{}) })
}

func TestGarageMoving(t *testing.T) {
	door := sig(false)
	tt := open(t, func() { Garage("Garage", door, GarageOptions{}) }, 420, 500)
	shows(t, tt, "Closed")
	clicked(t, tt, "Open Garage", sound.Toggle)
	tt.Advance(400 * time.Millisecond)
	holds(t, "door", door, true)
	shows(t, tt, "Opening…")
	tt.Advance(3 * time.Second)
	shows(t, tt, "Open")
	uitest.Click(t, tt, "Close Garage")
	tt.Advance(400 * time.Millisecond)
	shows(t, tt, "Closing…")
	tt.Advance(3 * time.Second)
	shows(t, tt, "Closed")
}

func TestSprinklersRun(t *testing.T) {
	zones := []Zone{{"f", "Front lawn", 15}, {"g", "Back garden", 20}, {"h", "Hedges", 8}}
	running, changes := sig(""), 0
	tt := open(t, func() { Sprinklers(zones, running, SprinklersOptions{}).OnChange(func() { changes++ }) }, 420, 500)
	clicked(t, tt, "Run Front lawn", sound.Toggle)
	holds(t, "run", running, "f")
	shows(t, tt, "15:00 left")
	tt.Advance(61500 * time.Millisecond)
	shows(t, tt, "13:59 left")
	uitest.Click(t, tt, "Run Hedges")
	holds(t, "switch", running, "h")
	shows(t, tt, "8:00 left")
	hides(t, tt, "13:59 left")
	n := changes
	tt.Advance(8*time.Minute + time.Second)
	holds(t, "finish", running, "")
	shows(t, tt, "8 min")
	if changes != n+1 {
		t.Errorf("finish made %d changes, want 1", changes-n)
	}
	uitest.Click(t, tt, "Run Back garden")
	uitest.Click(t, tt, "Stop Back garden")
	holds(t, "stop", running, "")
	if n := tt.Timers(); n != 0 {
		t.Errorf("%d timers run after a stop", n)
	}
	refuses(t, `home: Sprinklers zone "A" needs 1 to 120 minutes`, func() { Sprinklers([]Zone{{"a", "A", 0}}, sig(""), SprinklersOptions{}) })
	refuses(t, `home: Sprinklers "Sprinklers" needs zones and a running name among them`,
		func() { Sprinklers([]Zone{{"a", "A", 5}}, sig("b"), SprinklersOptions{}) })
}

func TestHomeSummaryStatus(t *testing.T) {
	now := sig(HomeStatus{Name: "14 Alder Street", Inside: 21.46, Energy: 8.2, Lights: 4, On: 1234, Locked: true})
	tt := open(t, func() { HomeSummary(now.Get, HomeSummaryOptions{}) }, 420, 400)
	shows(t, tt, "14 Alder Street", "All doors locked", "21.5°", "8.2 kWh", "4", "1,234")
	now.Update(func(v HomeStatus) HomeStatus { v.Locked, v.On = false, 7; return v })
	tt.Frame()
	shows(t, tt, "A door is unlocked", "7")
	now.Update(func(v HomeStatus) HomeStatus { v.Alerts = 2; return v })
	tt.Frame()
	shows(t, tt, "2 alerts")
	refuses(t, `home: HomeSummary "Home" needs -60 to 60 degrees, 0 to 1e6 kWh and counts of 0 or more`,
		func() { HomeSummary(always(HomeStatus{Name: "Home", Inside: 99}), HomeSummaryOptions{}) })
}
