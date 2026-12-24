package gallery

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/home"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var homeEntries = []Entry{
	{ID: 1371, Name: "Light", Category: "home", Summary: "Light with brightness and tone; cue Toggle.", Demo: demoHomeLight},
	{ID: 1372, Name: "Thermostat", Category: "home", Summary: "Dial for target temperature; cue Tick.", Demo: demoHomeThermostat},
	{ID: 1373, Name: "Lock", Category: "home", Summary: "Hold to lock or unlock; cue Success.", Demo: demoHomeLock},
	{ID: 1374, Name: "Camera", Category: "home", Summary: "Camera tile with live dot.", Demo: demoHomeCamera},
	{ID: 1375, Name: "Scene", Category: "home", Summary: "Scene buttons; cue Tap.", Demo: demoHomeScene},
	{ID: 1376, Name: "Rooms", Category: "home", Summary: "Room tabs; cue Select.", Demo: demoHomeRooms},
	{ID: 1377, Name: "Device", Category: "home", Summary: "Device tile with state; cue Toggle.", Demo: demoHomeDevice},
	{ID: 1378, Name: "Fan", Category: "home", Summary: "Fan speed with spinning blades; cue Tick.", Demo: demoHomeFan},
	{ID: 1379, Name: "Blinds", Category: "home", Summary: "Blinds position slider; cue Tick.", Demo: demoHomeBlinds},
	{ID: 1380, Name: "Energy", Category: "home", Summary: "Energy use chart.", Demo: demoHomeEnergy},
	{ID: 1381, Name: "Plug", Category: "home", Summary: "Plug toggle with power draw; cue Toggle.", Demo: demoHomePlug},
	{ID: 1382, Name: "Speaker", Category: "home", Summary: "Speaker with volume; cue Tick.", Demo: demoHomeSpeaker},
	{ID: 1383, Name: "AirQuality", Category: "home", Summary: "Air quality index ring.", Demo: demoHomeAirQuality},
	{ID: 1384, Name: "Humidity", Category: "home", Summary: "Humidity gauge.", Demo: demoHomeHumidity},
	{ID: 1385, Name: "Sensors", Category: "home", Summary: "Door and window sensors.", Demo: demoHomeSensors},
	{ID: 1386, Name: "Automation", Category: "home", Summary: "When and then rule; cue Toggle.", Demo: demoHomeAutomation},
	{ID: 1387, Name: "Vacuum", Category: "home", Summary: "Vacuum status and dock; cue Tap.", Demo: demoHomeVacuum},
	{ID: 1388, Name: "Garage", Category: "home", Summary: "Garage door with state; cue Toggle.", Demo: demoHomeGarage},
	{ID: 1389, Name: "Sprinklers", Category: "home", Summary: "Zones with run; cue Toggle.", Demo: demoHomeSprinklers},
	{ID: 1390, Name: "HomeSummary", Category: "home", Summary: "Home status overview.", Demo: demoHomeSummary},
}

func init() { register(homeEntries...) }

func demoHomeLight(log func(string)) {
	on, level, tone := ui.NewSignal(true), ui.NewSignal(0.7), ui.NewSignal(0)
	ui.Column().Style(s.Width(380)).Children(func() {
		home.Light("Ceiling light", on, level, tone, home.LightOptions{Room: "Living room"}).OnChange(func() {
			log(fmt.Sprintf("on %v, %d%%, tone %d", on.Peek(), int(math.Round(level.Peek()*100)), tone.Peek()))
		})
	})
}

func demoHomeThermostat(log func(string)) {
	target := ui.NewSignal(21.5)
	ui.Column().Style(s.Width(340)).Children(func() {
		home.Thermostat("Living room", target, 20, home.ThermostatOptions{}).OnChange(func() {
			log("target " + strconv.FormatFloat(target.Peek(), 'f', 1, 64))
		})
	})
}

func demoHomeLock(log func(string)) {
	locked := ui.NewSignal(true)
	ui.Column().Style(s.Width(320)).Children(func() {
		home.Lock("Front door", locked, home.LockOptions{}).OnChange(func() {
			log(fmt.Sprintf("locked %v", locked.Peek()))
		})
	})
}

func demoHomeCamera(log func(string)) {
	frame := func() *ui.Bitmap { return photos()[1] }
	at := func() time.Time { return time.Date(2026, 10, 25, 19, 42, 8, 0, time.UTC) }
	ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
		home.Camera("Front porch", frame, at, home.CameraOptions{Room: "Entrance"})
	})
}

func demoHomeScene(log func(string)) {
	active, runs := ui.NewSignal("evening"), ui.NewSignal(0)
	scenes := []home.SceneItem{{ID: "morning", Name: "Good morning", Icon: "sunrise"}, {ID: "evening", Name: "Evening", Icon: "sunset"},
		{ID: "movie", Name: "Movie night", Icon: "clapperboard"}, {ID: "away", Name: "Away", Icon: "house"},
		{ID: "bedtime", Name: "Bedtime", Icon: "moon"}, {ID: "focus", Name: "Focus", Icon: "lamp-desk"}}
	// Running the active scene again is no change, but counts.
	ui.Watch(runs.Get, func(n, _ int) {
		for _, it := range scenes {
			if n > 0 && it.ID == active.Peek() {
				log(fmt.Sprintf("runs %d, scene %s", n, it.Name))
			}
		}
	})
	ui.Column().Style(s.Width(400)).Children(func() {
		home.Scene(scenes, active, home.SceneOptions{Runs: runs})
	})
}

func demoHomeRooms(log func(string)) {
	picked := ui.NewSignal("living")
	rooms := []home.Room{{ID: "living", Name: "Living room", Icon: "sofa", On: 3}, {ID: "kitchen", Name: "Kitchen", Icon: "utensils-crossed", On: 1},
		{ID: "bedroom", Name: "Bedroom", Icon: "bed-double"}, {ID: "bathroom", Name: "Bathroom", Icon: "bath"},
		{ID: "studio", Name: "Studio", Icon: "palette", On: 2}}
	ui.Column().Style(s.Width(460)).Children(func() {
		home.Rooms(rooms, picked, home.RoomsOptions{}).OnChange(func() {
			for _, r := range rooms {
				if r.ID == picked.Peek() {
					log("room " + r.Name)
				}
			}
		})
	})
}

func demoHomeDevice(log func(string)) {
	coffee, tv := ui.NewSignal(false), ui.NewSignal(true)
	ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(400), s.Gap(10)).Children(func() {
		home.Device("Coffee maker", "coffee", coffee, home.DeviceOptions{Room: "Kitchen"}).OnChange(func() {
			log(fmt.Sprintf("coffee maker on %v", coffee.Peek()))
		})
		home.Device("Television", "tv", tv, home.DeviceOptions{Room: "Living room"}).OnChange(func() {
			log(fmt.Sprintf("television on %v", tv.Peek()))
		})
	})
}

func demoHomeFan(log func(string)) {
	speed := ui.NewSignal(2)
	ui.Column().Style(s.Width(380)).Children(func() {
		home.Fan("Ceiling fan", speed, home.FanOptions{Room: "Bedroom"}).OnChange(func() {
			log(fmt.Sprintf("speed %d", speed.Peek()))
		})
	})
}

func demoHomeBlinds(log func(string)) {
	open := ui.NewSignal(0.35)
	ui.Column().Style(s.Width(380)).Children(func() {
		home.Blinds("Bay window", open, home.BlindsOptions{Room: "Living room"}).OnChange(func() {
			log(fmt.Sprintf("open %d%%", int(math.Round(open.Peek()*100))))
		})
	})
}

func demoHomeEnergy(log func(string)) {
	var use []home.EnergyUse
	for i, v := range []float64{0.3, 0.2, 0.2, 0.2, 0.3, 0.4, 0.9, 1.1, 0.8, 0.5, 0.4, 0.5, 0.7, 0.6, 0.5, 0.5, 0.7, 1.0, 1.6, 1.4, 1.2, 0.9, 0.6, 0.4} {
		use = append(use, home.EnergyUse{ID: strconv.Itoa(i), Label: fmt.Sprintf("%02d:00", i), Value: v})
	}
	ui.Column().Style(s.Width(440)).Children(func() {
		home.Energy(use, home.EnergyOptions{})
	})
}

func demoHomePlug(log func(string)) {
	on := ui.NewSignal(true)
	today := func() float64 { return 0.38 }
	ui.Column().Style(s.Width(380)).Children(func() {
		home.Plug("Desk lamp plug", on, 42.6, home.PlugOptions{Room: "Studio", Today: today}).OnChange(func() {
			log(fmt.Sprintf("plug %v", on.Peek()))
		})
	})
}

func demoHomeSpeaker(log func(string)) {
	playing, volume := ui.NewSignal(true), ui.NewSignal(0.45)
	track := func() home.Track { return home.Track{Title: "Holocene", Artist: "Bon Iver", Art: photos()[2]} }
	ui.Column().Style(s.Width(400)).Children(func() {
		home.Speaker("Kitchen speaker", track, playing, volume, home.SpeakerOptions{Room: "Kitchen"}).OnChange(func() {
			log(fmt.Sprintf("playing %v, volume %d%%", playing.Peek(), int(math.Round(volume.Peek()*100))))
		})
	})
}

func demoHomeAirQuality(log func(string)) {
	pollutants := func() []home.Pollutant {
		return []home.Pollutant{
			{ID: "pm25", Name: "PM2.5", Value: "8", Unit: "µg/m³"}, {ID: "pm10", Name: "PM10", Value: "14", Unit: "µg/m³"},
			{ID: "co2", Name: "CO₂", Value: "640", Unit: "ppm"}, {ID: "voc", Name: "VOC", Value: "0.3", Unit: "mg/m³"}}
	}
	ui.Column().Style(s.Width(420)).Children(func() {
		home.AirQuality(func() int { return 42 }, home.AirQualityOptions{Pollutants: pollutants})
	})
}

func demoHomeHumidity(log func(string)) {
	ui.Column().Style(s.Width(340)).Children(func() {
		home.Humidity(48, home.HumidityOptions{Room: "Bedroom"})
	})
}

func demoHomeSensors(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() {
		home.Sensors([]home.Sensor{
			{ID: "front", Name: "Front door", Room: "Entrance", Since: "Closed 2h ago"},
			{ID: "balcony", Name: "Balcony door", Room: "Living room", Since: "Open 12 min", Open: true},
			{ID: "kitchen", Name: "Kitchen window", Room: "Kitchen", Kind: home.WindowSensor, Since: "Open 40 min", Open: true},
			{ID: "bedroom", Name: "Bedroom window", Room: "Bedroom", Kind: home.WindowSensor, Since: "Closed since 07:10"},
		}, home.SensorsOptions{})
	})
}

func demoHomeAutomation(log func(string)) {
	on := ui.NewSignal(true)
	r := home.Rule{Name: "Sunset lights", When: "The sun sets", Then: "Turn on the living room lights at 40%",
		WhenIcon: "sunset", ThenIcon: "lightbulb", Last: "Ran yesterday at 18:14"}
	ui.Column().Style(s.Width(400)).Children(func() {
		home.Automation(r, on, home.AutomationOptions{}).OnChange(func() {
			log(fmt.Sprintf("rule %v", on.Peek()))
		})
	})
}

func demoHomeVacuum(log func(string)) {
	state := ui.NewSignal(home.Docked)
	ui.Column().Style(s.Width(400)).Children(func() {
		home.Vacuum("Robo vacuum", state, 0.86, home.VacuumOptions{Room: "Living room"}).OnChange(func() {
			log(fmt.Sprintf("vacuum %d", state.Peek()))
		})
	})
}

func demoHomeGarage(log func(string)) {
	open := ui.NewSignal(false)
	ui.Column().Style(s.Width(360)).Children(func() {
		home.Garage("Garage", open, home.GarageOptions{}).OnChange(func() {
			log(fmt.Sprintf("door %v", open.Peek()))
		})
	})
}

func demoHomeSprinklers(log func(string)) {
	running := ui.NewSignal("")
	zones := []home.Zone{{ID: "lawn", Name: "Front lawn", Minutes: 15}, {ID: "garden", Name: "Back garden", Minutes: 20},
		{ID: "beds", Name: "Vegetable beds", Minutes: 10}, {ID: "hedges", Name: "Hedges", Minutes: 8}}
	ui.Column().Style(s.Width(420)).Children(func() {
		home.Sprinklers(zones, running, home.SprinklersOptions{}).OnChange(func() {
			name := ""
			for _, z := range zones {
				if z.ID == running.Peek() {
					name = z.Name
				}
			}
			log("running " + name)
		})
	})
}

func demoHomeSummary(log func(string)) {
	status := func() home.HomeStatus {
		return home.HomeStatus{Name: "14 Alder Street", Inside: 21.5, Energy: 8.2, Lights: 4, On: 7, Locked: true}
	}
	ui.Column().Style(s.Width(420)).Children(func() {
		home.HomeSummary(status, home.HomeSummaryOptions{})
	})
}
