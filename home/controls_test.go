package home

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func picture() image.Image { return image.NewRGBA(image.Rect(0, 0, 4, 4)) }

func TestLightSwitchDimTone(t *testing.T) {
	on, level, tone := sig(true), sig(0.7), sig(0)
	tt := open(t, func() { Light("Ceiling light", on, level, tone, LightOptions{}) }, 420, 400)
	shows(t, tt, "70%")
	clicked(t, tt, "Switch Ceiling light", sound.Toggle)
	shows(t, tt, "Off")
	holds(t, "switch", on, false)
	uitest.Click(t, tt, "Cool")
	holds(t, "a dark light's tone", tone, 0)
	uitest.Click(t, tt, "Brightness")
	holds(t, "a dark light's level", level, 0.7)
	uitest.Click(t, tt, "Switch Ceiling light")
	clicked(t, tt, "Cool", sound.Select)
	clicked(t, tt, "Cool")
	holds(t, "tone", tone, 2)
	clicked(t, tt, "Brightness", sound.Tick)
	if v := level.Peek(); math.Abs(v-0.5) > 0.011 {
		t.Errorf("level %v, want about half", v)
	}
	text := `home: Light "Lamp" needs a level of 0.01 to 1 and a tone of 0 to 2`
	refuses(t, text, func() { Light("Lamp", on, sig(0.0), tone, LightOptions{}) })
	refuses(t, text, func() { Light("Lamp", on, level, sig(3), LightOptions{}) })
}

func TestThermostatSteps(t *testing.T) {
	target, current := sig(21.5), sig(20.0)
	tt := open(t, func() { Thermostat("Living room", target, current, ThermostatOptions{}) }, 420, 500)
	shows(t, tt, "Heating", "Now 20.0°")
	clicked(t, tt, "Warmer", sound.Tick)
	holds(t, "warmer", target, 22)
	shows(t, tt, "22.0")
	target.Set(30)
	tt.Frame()
	clicked(t, tt, "Warmer")
	uitest.Click(t, tt, "Cooler")
	holds(t, "cooler from the top", target, 29.5)
	target.Set(18)
	current.Set(21)
	tt.Advance(2 * time.Second)
	shows(t, tt, "Cooling", "Now 21.0°")
	current.Set(18.25)
	tt.Frame()
	shows(t, tt, "Idle")
	refuses(t, `home: Thermostat "Hall" target 35 must sit in 10..30, current in -60..60`,
		func() { Thermostat("Hall", sig(35.0), 20, ThermostatOptions{}) })
	refuses(t, `home: Thermostat "Hall" target 20 must sit in 10..30, current in -60..60`,
		func() { Thermostat("Hall", sig(20.0), 61, ThermostatOptions{}) })
	refuses(t, `home: Thermostat "Hall" needs a target and a finite range with a step of at most 1e6 per range`,
		func() { Thermostat("Hall", sig(20.0), 20, ThermostatOptions{Min: 30, Max: 10}) })
}

func hold(tt *ui.Tester, p ui.Point, d time.Duration) {
	tt.Press(p, 0)
	tt.Advance(d)
	tt.Release(p)
}

func TestLockHold(t *testing.T) {
	locked := sig(true)
	tt := open(t, func() { Lock("Front door", locked, LockOptions{}) }, 400, 400)
	at := uitest.Find(t, tt, "Unlock Front door").Center()
	before := uitest.Baseline()
	hold(tt, at, 300*time.Millisecond)
	uitest.Cues(t, before)
	holds(t, "a short press", locked, true)
	hold(tt, at, 2*time.Second)
	uitest.Cues(t, before, sound.Success)
	holds(t, "a hold", locked, false)
	shows(t, tt, "Unlocked", "Hold to lock", "Lock Front door")
	tt.Advance(time.Second)
	moves(t, tt, "after the hold", false)
	refuses(t, `home: Lock "Door" needs a locked state and a hold of 0.1 to 5 s`,
		func() { Lock("Door", locked, LockOptions{Hold: 50 * time.Millisecond}) })
}

func TestCameraLiveAndOffline(t *testing.T) {
	frame, at := ui.NewSignal[*ui.Bitmap](nil), ui.NewSignal(time.Date(2026, 10, 25, 19, 42, 8, 0, time.UTC))
	tt := open(t, func() { Camera("Porch", frame.Get, at.Get, CameraOptions{}) }, 420, 400)
	shows(t, tt, "Offline")
	hides(t, tt, "LIVE")
	moves(t, tt, "offline", false)
	frame.Set(bitmap())
	tt.Frame()
	tt.Advance(2 * time.Second)
	shows(t, tt, "LIVE", "19:42:08")
	hides(t, tt, "Offline")
	moves(t, tt, "live", true)
	at.Set(at.Peek().Add(time.Second))
	frame.Set(bitmap())
	tt.Frame()
	shows(t, tt, "19:42:09")
	frame.Set(nil)
	tt.Frame()
	tt.Advance(2 * time.Second)
	shows(t, tt, "Offline")
	hides(t, tt, "LIVE")
	moves(t, tt, "offline again", false)
	text := `home: Camera "Porch" needs a name and a frame time`
	refuses(t, text, func() { Camera("Porch", always(bitmap()), always(time.Time{}), CameraOptions{}) })
	refuses(t, text, func() { Camera("Porch", always(bitmap()), nil, CameraOptions{}) })
}

func TestCameraWithoutFrames(t *testing.T) {
	tt := open(t, func() { Camera("Porch", nil, nil, CameraOptions{}) }, 420, 400)
	shows(t, tt, "Offline")
}

func TestSceneRunsAndHolds(t *testing.T) {
	scenes := lists(SceneItem{"1", "Morning", "sunrise"}, SceneItem{"2", "Evening", "sunset"},
		SceneItem{"3", "Movie", "clapperboard"}, SceneItem{"4", "Away", "house"})
	active, changes := sig("2"), 0
	tt := open(t, func() { Scene(scenes, active, SceneOptions{}).OnChange(func() { changes++ }) }, 420, 500)
	clicked(t, tt, "Movie", sound.Tap)
	clicked(t, tt, "Movie", sound.Tap)
	holds(t, "active", active, "3")
	if changes != 1 {
		t.Errorf("%d changes, want 1", changes)
	}
	at := uitest.Find(t, tt, "Morning").Center()
	tt.Press(at, 0)
	was := scenes.Peek()
	scenes.Set([]SceneItem{was[1], was[0], was[2], was[3]})
	tt.Frame()
	tt.Release(at)
	if active.Peek() == "2" {
		t.Error("a reorder under the press ran the scene that slid in")
	}
	refuses(t, `home: Scene item "A" is blank or repeated`, func() {
		Scene([]SceneItem{{"1", "A", "sun"}, {"2", "A", "moon"}}, sig(""), SceneOptions{})
	})
	refuses(t, `home: Scene "Scenes" needs scenes and an active name among them`,
		func() { Scene(scenes, sig("Nope"), SceneOptions{}) })
}

func TestRoomsPick(t *testing.T) {
	rooms := lists(Room{"l", "Living room", "sofa", 3}, Room{"k", "Kitchen", "utensils-crossed", 1}, Room{"b", "Bedroom", "bed-double", 0})
	picked := sig("l")
	tt := open(t, func() { Rooms(rooms, picked, RoomsOptions{}) }, 600, 200)
	shows(t, tt, "3 on")
	hides(t, tt, "0 on")
	clicked(t, tt, "Kitchen", sound.Select)
	clicked(t, tt, "Kitchen")
	holds(t, "picked", picked, "k")
	rooms.Set([]Room{{"k", "Kitchenette", "utensils-crossed", 0}, {"b", "Bedroom", "bed-double", 2}})
	tt.Frame()
	tt.Advance(time.Second)
	shows(t, tt, "Kitchenette", "2 on")
	hides(t, tt, "Living room", "1 on")
	refuses(t, `home: Rooms room "A" needs an icon and an on count of 0 or more`,
		func() { Rooms([]Room{{"a", "A", "sofa", -1}}, sig("a"), RoomsOptions{}) })
	refuses(t, `home: Rooms "Rooms" needs rooms and a picked name among them`,
		func() { Rooms([]Room{{"a", "A", "sofa", 0}}, sig("A"), RoomsOptions{}) })
}

func TestDeviceToggles(t *testing.T) {
	on := sig(false)
	tt := open(t, func() { Device("Coffee maker", "coffee", on, DeviceOptions{Room: "Kitchen"}) }, 300, 300)
	clicked(t, tt, "Switch Coffee maker", sound.Toggle)
	tt.Advance(2 * time.Second)
	holds(t, "device", on, true)
	shows(t, tt, "On", "Kitchen")
	refuses(t, `home: Device "Fridge" needs a name, an icon and an on state`, func() { Device("Fridge", "", on, DeviceOptions{}) })
}

func TestFanSpeeds(t *testing.T) {
	speed := sig(2)
	tt := open(t, func() { Fan("Ceiling fan", speed, FanOptions{}) }, 420, 300)
	moves(t, tt, "a running fan", true)
	clicked(t, tt, "Off", sound.Tick)
	tt.Advance(2 * time.Second)
	holds(t, "off", speed, 0)
	moves(t, tt, "a fan that is off", false)
	// The state text reads Off too; press the button.
	low := uitest.Find(t, tt, "Low")
	before := uitest.Baseline()
	tt.ClickAt(ui.Point{X: low.X - low.W/2 - 4, Y: low.Y + low.H/2})
	uitest.Cues(t, before)
	holds(t, "off again", speed, 0)
	speed.Set(3)
	tt.Frame()
	moves(t, tt, "a fan set to high", true)
	refuses(t, `home: Fan "Fan" needs a speed of 0 to 3`, func() { Fan("Fan", sig(4), FanOptions{}) })
}

func TestBlindsSlider(t *testing.T) {
	at, changes := sig(0.35), 0
	tt := open(t, func() { Blinds("Bay window", at, BlindsOptions{}).OnChange(func() { changes++ }) }, 420, 300)
	shows(t, tt, "35% open")
	clicked(t, tt, "Position", sound.Tick)
	holds(t, "click", at, 0.5)
	shows(t, tt, "50% open")
	clicked(t, tt, "Position")
	tt.Key(0, ui.KeyRight)
	holds(t, "right arrow", at, 0.55)
	tt.Key(0, ui.KeyLeft)
	holds(t, "left arrow", at, 0.5)
	// A drag within one step edits nothing.
	mid := uitest.Find(t, tt, "Position").Center()
	tt.Press(mid, 0)
	tt.MoveTo(ui.Point{X: mid.X + 3, Y: mid.Y})
	holds(t, "a short drag", at, 0.5)
	if changes != 3 {
		t.Errorf("%d changes, want 3", changes)
	}
	tt.MoveTo(ui.Point{X: 5000, Y: mid.Y})
	tt.Release(ui.Point{X: 5000, Y: mid.Y})
	holds(t, "a long drag", at, 1)
	for v, want := range map[float64]string{0: "Closed", 1: "Open"} {
		at.Set(v)
		tt.Frame()
		shows(t, tt, want)
	}
	if changes != 4 {
		t.Errorf("%d changes after the drag, want 4", changes)
	}
	refuses(t, `home: Blinds "Window" needs an open share of 0 to 1`, func() { Blinds("Window", sig(1.5), BlindsOptions{}) })
}

func TestEnergyHover(t *testing.T) {
	use := lists(EnergyUse{"a", "06:00", 1}, EnergyUse{"b", "07:00", 2}, EnergyUse{"c", "08:00", 3}, EnergyUse{"d", "09:00", 0.5})
	tt := open(t, func() { Energy(use, EnergyOptions{}) }, 420, 400)
	shows(t, tt, "6.5", "Peak 08:00")
	r := uitest.Find(t, tt, "06:00")
	tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y - 12})
	tt.Advance(2 * time.Second)
	shows(t, tt, "1.0")
	use.Set([]EnergyUse{{"a", "06:00", 4}, {"b", "07:00", 2}, {"c", "08:00", 3}})
	tt.Frame()
	shows(t, tt, "4.0", "Peak 06:00")
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	shows(t, tt, "9.0", "Energy today")
	refuses(t, `home: Energy "Energy today" needs 2 to 48 values, each with a label`,
		func() { Energy([]EnergyUse{{"a", "06:00", 1}}, EnergyOptions{}) })
	refuses(t, `home: Energy "Energy today" value "07:00" must be 0 to 1e6`,
		func() { Energy([]EnergyUse{{"a", "06:00", 1}, {"b", "07:00", -1}}, EnergyOptions{}) })
	refuses(t, `home: Energy item "" is blank or repeated`,
		func() { Energy([]EnergyUse{{"a", "06:00", 1}, {"b", "", 1}}, EnergyOptions{}) })
}
