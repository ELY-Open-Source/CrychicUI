package home

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestLockOnePressOneTurn(t *testing.T) {
	locked, changes := sig(true), 0
	tt := open(t, func() { Lock("Front door", locked, LockOptions{}).OnChange(func() { changes++ }) }, 400, 400)
	at, away := uitest.Find(t, tt, "Unlock Front door").Center(), ui.Point{X: 5, Y: 5}
	for _, first := range []time.Duration{time.Second, 200 * time.Millisecond} {
		tt.Press(at, 0)
		tt.Advance(first)
		tt.MoveTo(away)
		tt.MoveTo(at)
		tt.Advance(2 * time.Second)
		tt.Release(at)
		if locked.Peek() || changes != 1 {
			t.Errorf("left after %v: %d turns, locked %v", first, changes, locked.Peek())
		}
	}
}

func TestLockTurnsByPointerAlone(t *testing.T) {
	locked := sig(true)
	tt := open(t, func() { Lock("Front door", locked, LockOptions{}) }, 400, 400)
	if err := tt.Focus("Unlock Front door"); err != nil {
		t.Fatal(err)
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(2 * time.Second)
	tt.KeyRelease(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	holds(t, "held keys", locked, true)
}

func TestLockTurnsByLeftButtonAlone(t *testing.T) {
	locked := sig(true)
	tt := open(t, func() { Lock("Front door", locked, LockOptions{}) }, 400, 400)
	at := uitest.Find(t, tt, "Unlock Front door").Center()
	tt.PressButton(at, 1, 1)
	tt.Advance(2 * time.Second)
	tt.ReleaseButton(at, 1)
	holds(t, "the right button held", locked, true)
}

func TestTimersEndWithTheView(t *testing.T) {
	shown, locked, running := sig(true), sig(true), sig("a")
	tt := open(t, func() {
		ui.Show(shown.Get, func() {
			Lock("Front door", locked, LockOptions{})
			Sprinklers([]Zone{{"a", "Lawn", 1}}, running, SprinklersOptions{})
		})
	}, 420, 700)
	tt.Press(uitest.Find(t, tt, "Unlock Front door").Center(), 0)
	shown.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Minute)
	holds(t, "an unmounted lock", locked, true)
	holds(t, "an unmounted zone", running, "a")
}

func TestSprinklersExternalStop(t *testing.T) {
	running, changes := sig(""), 0
	tt := open(t, func() {
		Sprinklers([]Zone{{"f", "Front lawn", 1}, {"h", "Hedges", 8}}, running, SprinklersOptions{}).OnChange(func() { changes++ })
	}, 420, 500)
	uitest.Click(t, tt, "Run Front lawn")
	tt.Advance(30 * time.Second)
	running.Set("")
	tt.Frame()
	tt.Advance(70 * time.Second)
	running.Set("f")
	tt.Frame()
	holds(t, "restart after an outside stop", running, "f")
	shows(t, tt, "1:00 left")
	if changes != 1 {
		t.Errorf("%d changes, want the click alone", changes)
	}
}

func TestGarageCopyBesideButton(t *testing.T) {
	door := sig(false)
	tt := open(t, func() { Garage("Garage", door, GarageOptions{Closed: "door"}) }, 420, 500)
	uitest.Click(t, tt, "Open Garage")
	holds(t, "door", door, true)
}

func TestThermostatCustomRange(t *testing.T) {
	target, changes := sig(10.2), 0
	o := ThermostatOptions{Min: 10.2, Max: 11.2, Step: 0.5}
	tt := open(t, func() { Thermostat("Hall", target, 20, o).OnChange(func() { changes++ }) }, 420, 500)
	uitest.Click(t, tt, "Warmer")
	uitest.Click(t, tt, "Warmer")
	if v := target.Peek(); math.Abs(v-11.2) > 1e-9 {
		t.Errorf("warmer stops at %v, not the top", v)
	}
	uitest.Click(t, tt, "Cooler")
	uitest.Click(t, tt, "Cooler")
	if v := target.Peek(); math.Abs(v-10.2) > 1e-9 || changes != 4 {
		t.Errorf("cooler stops at %v after %d changes", v, changes)
	}
	clicked(t, tt, "Cooler")
	if changes != 4 {
		t.Errorf("a step past the bottom reported: %d", changes)
	}
	for _, step := range []float64{math.Inf(1), 1e-16, math.SmallestNonzeroFloat64} {
		refuses(t, `home: Thermostat "Hall" needs a target and a finite range with a step of at most 1e6 per range`,
			func() { Thermostat("Hall", sig(20.0), 20, ThermostatOptions{Step: step}) })
	}
}

func TestEnergyHoverEndsWithItsBar(t *testing.T) {
	full := []EnergyUse{{"a", "06:00", 1}, {"b", "07:00", 2}, {"c", "08:00", 3}, {"d", "09:00", 0.5}}
	use := lists(full...)
	tt := open(t, func() { Energy(use, EnergyOptions{}) }, 420, 400)
	r := uitest.Find(t, tt, "06:00")
	tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y - 12})
	shows(t, tt, "1.0")
	// The bar and the pointer leave within one frame.
	use.Set(full[1:])
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	use.Set(full)
	tt.Advance(2 * time.Second)
	shows(t, tt, "6.5", "Energy today")
}

func TestRoomKeepsFocusAsItChanges(t *testing.T) {
	rooms := lists(Room{"a", "Attic", "sofa", 0}, Room{"h", "Hall", "house", 0})
	tt := open(t, func() { Rooms(rooms, sig("a"), RoomsOptions{}) }, 600, 200)
	if err := tt.Focus("Hall"); err != nil {
		t.Fatal(err)
	}
	rooms.Set([]Room{{"h", "Hall", "house", 2}, {"a", "Attic", "sofa", 0}})
	tt.Frame()
	shows(t, tt, "2 on")
	if !tt.Focused("Hall") {
		t.Error("a changed room lost the focus")
	}
}

func TestEnergyLongLabelsFit(t *testing.T) {
	use := []EnergyUse{{"m", "Monday, October 19, 2026 at 06:00", 4}, {"t", "Tuesday, October 20, 2026 at 06:00", 6},
		{"w", "Wednesday, October 21, 2026 at 06:00", 5}}
	tt := open(t, func() { Energy(use, EnergyOptions{}) }, 320, 400)
	var right float32
	for _, u := range use {
		r := uitest.Find(t, tt, u.Label)
		inside(t, u.Label, r, right, 310)
		right = r.X + r.W
	}
}

func TestEnergyLongPeakFits(t *testing.T) {
	use := []EnergyUse{{"w", "Wednesday, October 21, 2026, 06:00–07:00 America/New_York", 4},
		{"t", "Thursday, October 22, 2026, 06:00–07:00 America/New_York", 6}}
	tt := open(t, func() { Energy(use, EnergyOptions{}) }, 320, 400)
	title, chip := uitest.Find(t, tt, "Energy today"), uitest.Find(t, tt, "Peak "+use[1].Label)
	inside(t, "title", title, 10, chip.X)
	inside(t, "peak", chip, title.X+title.W, 310)
	if title.W < 40 {
		t.Errorf("title squeezed to %.1f", title.W)
	}
}

func TestSceneRunsFull(t *testing.T) {
	runs, active := sig(math.MaxInt-1), sig("")
	scenes := []SceneItem{{"e", "Evening", "sunset"}, {"a", "Away", "house"}}
	tt := open(t, func() { Scene(scenes, active, SceneOptions{Runs: runs}) }, 420, 400)
	uitest.Click(t, tt, "Evening")
	tt.Advance(2 * time.Second)
	holds(t, "last run", runs, math.MaxInt)
	holds(t, "last scene", active, "e")
	clicked(t, tt, "Away")
	holds(t, "a full count", runs, math.MaxInt)
	holds(t, "a full count's scene", active, "e")
	refuses(t, `home: Scene "Scenes" needs a run count of 0 or more`, func() { Scene(scenes, sig(""), SceneOptions{Runs: sig(-1)}) })
}

func TestEditsAreHeard(t *testing.T) {
	rule := Rule{Name: "Rule", When: "Dusk", Then: "Lamp", WhenIcon: "sunset", ThenIcon: "lightbulb"}
	flag := func(view func(on *ui.Signal[bool]) ui.Element) (func() ui.Element, func(), func() bool) {
		on := sig(false)
		return func() ui.Element { return view(on) }, func() { on.Set(false) }, on.Peek
	}
	for _, tc := range []struct {
		name, click string
		make        func() (view func() ui.Element, reset func(), edited func() bool)
		after, back func(tt *ui.Tester) bool
	}{
		{"Light", "Switch Lamp", func() (func() ui.Element, func(), func() bool) {
			level, tone := sig(0.5), sig(0)
			return flag(func(on *ui.Signal[bool]) ui.Element { return Light("Lamp", on, level, tone, LightOptions{}) })
		}, text("50%"), text("Off")},
		{"Device", "Switch TV", func() (func() ui.Element, func(), func() bool) {
			return flag(func(on *ui.Signal[bool]) ui.Element { return Device("TV", "coffee", on, DeviceOptions{}) })
		}, text("On"), text("Off")},
		{"Plug", "Switch Plug", func() (func() ui.Element, func(), func() bool) {
			return flag(func(on *ui.Signal[bool]) ui.Element { return Plug("Plug", on, 5, PlugOptions{}) })
		}, text("5.0 W"), text("0.0 W")},
		{"Automation", "Switch Rule", func() (func() ui.Element, func(), func() bool) {
			return flag(func(on *ui.Signal[bool]) ui.Element { return Automation(rule, on, AutomationOptions{}) })
		}, checked("Switch Rule", true), checked("Switch Rule", false)},
		{"Garage", "Open Garage", func() (func() ui.Element, func(), func() bool) {
			return flag(func(on *ui.Signal[bool]) ui.Element { return Garage("Garage", on, GarageOptions{}) })
		}, text("Close Garage"), text("Closed")},
		{"Speaker", "Play", func() (func() ui.Element, func(), func() bool) {
			volume := sig(0.5)
			return flag(func(on *ui.Signal[bool]) ui.Element {
				return Speaker("Speaker", always(Track{Title: "Song"}), on, volume, SpeakerOptions{})
			})
		}, text("Pause"), text("Play")},
		{"Speaker volume", "Volume", func() (func() ui.Element, func(), func() bool) {
			on, volume := sig(false), sig(0.0)
			return func() ui.Element {
				return Speaker("Speaker", always(Track{Title: "Song"}), on, volume, SpeakerOptions{})
			}, func() { volume.Set(0) }, func() bool { return volume.Peek() == 0.5 }
		}, reads("Volume", 0.5), reads("Volume", 0)},
		{"Light level", "Brightness", func() (func() ui.Element, func(), func() bool) {
			on, level, tone := sig(true), sig(0.1), sig(0)
			return func() ui.Element { return Light("Lamp", on, level, tone, LightOptions{}) },
				func() { level.Set(0.1) }, func() bool { return level.Peek() > 0.4 }
		}, func(tt *ui.Tester) bool { return !tt.HasExactText("10%") }, text("10%")},
		{"Light tone", "Cool", func() (func() ui.Element, func(), func() bool) {
			on, level, tone := sig(true), sig(0.1), sig(0)
			return func() ui.Element { return Light("Lamp", on, level, tone, LightOptions{}) },
				func() { tone.Set(0) }, func() bool { return tone.Peek() == 2 }
		}, checked("Cool", true), checked("Warm", true)},
		{"Fan", "High", func() (func() ui.Element, func(), func() bool) {
			speed := sig(0)
			return func() ui.Element { return Fan("Fan", speed, FanOptions{}) },
				func() { speed.Set(0) }, func() bool { return speed.Peek() == 3 }
		}, pressed("High"), pressed("Off")},
		{"Vacuum", "Start", func() (func() ui.Element, func(), func() bool) {
			state := sig(Docked)
			return func() ui.Element { return Vacuum("Robot", state, 1, VacuumOptions{}) },
				func() { state.Set(Docked) }, func() bool { return state.Peek() == Cleaning }
		}, text("Cleaning"), text("Docked")},
		{"Thermostat", "Warmer", func() (func() ui.Element, func(), func() bool) {
			target := sig(20.0)
			return func() ui.Element { return Thermostat("Hall", target, 20, ThermostatOptions{}) },
				func() { target.Set(20) }, func() bool { return target.Peek() == 20.5 }
		}, text("20.5"), text("20.0")},
		{"Rooms", "Hall", func() (func() ui.Element, func(), func() bool) {
			picked := sig("a")
			return func() ui.Element {
				return Rooms([]Room{{"a", "Attic", "sofa", 0}, {"h", "Hall", "house", 0}}, picked, RoomsOptions{})
			}, func() { picked.Set("a") }, func() bool { return picked.Peek() == "h" }
		}, checked("Hall", true), checked("Attic", true)},
		{"Scene", "Away", func() (func() ui.Element, func(), func() bool) {
			active := sig("")
			return func() ui.Element { return Scene([]SceneItem{{"w", "Away", "house"}}, active, SceneOptions{}) },
				func() { active.Set("") }, func() bool { return active.Peek() == "w" }
		}, checked("Away", true), checked("Away", false)},
		{"Sprinklers", "Run Lawn", func() (func() ui.Element, func(), func() bool) {
			running := sig("")
			return func() ui.Element { return Sprinklers([]Zone{{"l", "Lawn", 9}}, running, SprinklersOptions{}) },
				func() { running.Set("") }, func() bool { return running.Peek() == "l" }
		}, text("9:00 left"), text("9 min")},
	} {
		view, reset, edited := tc.make()
		changes := 0
		tt := open(t, func() { view().OnChange(func() { changes++ }) }, 420, 500)
		uitest.Click(t, tt, tc.click)
		if !edited() || changes != 1 || !tc.after(tt) {
			t.Errorf("%s clicked: edited %v, %d changes, %q", tc.name, edited(), changes, tt.Texts())
		}
		reset()
		tt.Advance(3 * time.Second)
		if changes != 1 || !tc.back(tt) {
			t.Errorf("%s set from outside: %d changes, %q", tc.name, changes, tt.Texts())
		}
	}
}

func text(want string) func(*ui.Tester) bool {
	return func(tt *ui.Tester) bool { return tt.HasExactText(want) }
}

func checked(label string, want bool) func(*ui.Tester) bool {
	return func(tt *ui.Tester) bool { return tt.Checked(label) == want }
}

// pressed finds the button, not a text of that name.
func pressed(name string) func(*ui.Tester) bool {
	return func(tt *ui.Tester) bool {
		a, ok := tt.AccessByRole(ui.RoleButton, name)
		return ok && a.Checked
	}
}

func reads(name string, want float64) func(*ui.Tester) bool {
	return func(tt *ui.Tester) bool {
		a, ok := tt.AccessNamed(name)
		return ok && math.Abs(a.Now-want) < 1e-9
	}
}

func TestMetersFollow(t *testing.T) {
	aqi, percent, target := sig(42), sig(48.0), sig(20.0)
	tt := open(t, func() {
		AirQuality(aqi.Get, AirQualityOptions{Title: "Air"})
		Humidity(percent, HumidityOptions{Title: "Damp"})
		Thermostat("Hall", target, 20, ThermostatOptions{})
	}, 420, 1200)
	check := func(air, damp, hall float64) {
		t.Helper()
		for _, m := range []struct {
			name string
			want float64
		}{{"Air", air}, {"Damp", damp}, {"Hall", hall}} {
			if a, ok := tt.AccessByRole(ui.RoleMeter, m.name); !ok || a.Now != m.want {
				t.Errorf("%s reads %v (shown %v), want %v", m.name, a.Now, ok, m.want)
			}
		}
	}
	check(42, 48, 20)
	aqi.Set(80)
	percent.Set(20)
	target.Set(25)
	tt.Frame()
	moves(t, tt, "the meters", true)
	check(80, 20, 25)
	uitest.Rests(t, tt, "the meters")
}

func TestLockSetFromOutside(t *testing.T) {
	locked, changes := sig(true), 0
	tt := open(t, func() { Lock("Door", locked, LockOptions{}).OnChange(func() { changes++ }) }, 400, 400)
	shows(t, tt, "Locked")
	locked.Set(false)
	tt.Frame()
	shows(t, tt, "Unlocked", "Hold to lock", "Lock Door")
	if changes != 0 {
		t.Errorf("an outside turn made %d changes", changes)
	}
}

func TestBadLaterValuesPanic(t *testing.T) {
	level, percent, picked := sig(0.5), sig(50.0), sig("a")
	rooms, frame, at := lists(Room{"a", "Attic", "sofa", 0}), bitmap(), sig(time.Unix(0, 0))
	for _, tc := range []struct {
		want string
		view func()
		set  func()
	}{
		{`home: Blinds "Window" needs an open share of 0 to 1`, func() { Blinds("Window", level, BlindsOptions{}) }, func() { level.Set(math.NaN()) }},
		{`home: Humidity "Humidity" needs 0 to 100 percent and a band inside it`,
			func() { Humidity(percent, HumidityOptions{}) }, func() { percent.Set(101) }},
		{`home: Rooms "Rooms" needs rooms and a picked name among them`, func() { Rooms(rooms, picked, RoomsOptions{}) }, func() { rooms.Set(nil) }},
		{`home: Camera "Porch" needs a name and a frame time`,
			func() { Camera("Porch", always(frame), at.Get, CameraOptions{}) }, func() { at.Set(time.Time{}) }},
	} {
		tt := ui.NewTester(tc.view, 400, 400)
		uitest.Panics(t, tc.want, func() { tc.set(); tt.Frame() })
	}
}

func TestTwinIDsPanic(t *testing.T) {
	refuses(t, `home: Rooms "Rooms" duplicate key a (keys must be unique)`,
		func() { Rooms([]Room{{"a", "A", "sofa", 0}, {"a", "B", "sofa", 0}}, sig("a"), RoomsOptions{}) })
	refuses(t, `home: Scene "Scenes" duplicate key a (keys must be unique)`,
		func() { Scene([]SceneItem{{"a", "A", "sun"}, {"a", "B", "sun"}}, sig(""), SceneOptions{}) })
	refuses(t, `home: Sprinklers "Sprinklers" duplicate key a (keys must be unique)`,
		func() { Sprinklers([]Zone{{"a", "A", 1}, {"a", "B", 1}}, sig(""), SprinklersOptions{}) })
	refuses(t, `home: Sensors "Sensors" duplicate key a (keys must be unique)`,
		func() { Sensors([]Sensor{{ID: "a", Name: "A"}, {ID: "a", Name: "B"}}, SensorsOptions{}) })
	refuses(t, `home: Energy "Energy today" duplicate key a (keys must be unique)`,
		func() { Energy([]EnergyUse{{"a", "A", 1}, {"a", "B", 1}}, EnergyOptions{}) })
	refuses(t, `home: AirQuality "Air quality" duplicate key a (keys must be unique)`, func() {
		AirQuality(always(1), AirQualityOptions{Pollutants: always([]Pollutant{{"a", "A", "1", ""}, {"a", "B", "1", ""}})})
	})
	// A blank ID stands for no scene and no zone.
	refuses(t, `home: Scene item "" is blank or repeated`, func() { Scene([]SceneItem{{"", "A", "sun"}}, sig(""), SceneOptions{}) })
	refuses(t, `home: Sprinklers item "" is blank or repeated`, func() { Sprinklers([]Zone{{"", "A", 1}}, sig(""), SprinklersOptions{}) })
}

func TestNilsNameTheCaller(t *testing.T) {
	on, level, tone := sig(true), sig(0.5), sig(0)
	light := `home: Light "Ceiling light" needs a name, an on state, a level and a tone`
	refuses(t, light, func() { Light("Ceiling light", nil, level, tone, LightOptions{}) })
	refuses(t, light, func() { Light("Ceiling light", on, nil, tone, LightOptions{}) })
	refuses(t, light, func() { Light("Ceiling light", on, level, nil, LightOptions{}) })
	refuses(t, `home: Blinds "B" needs an open share of 0 to 1`, func() { Blinds("B", nil, BlindsOptions{}) })
	refuses(t, `home: Device "D" needs a name, an icon and an on state`, func() { Device("D", "tv", nil, DeviceOptions{}) })
	refuses(t, `home: Fan "F" needs a speed of 0 to 3`, func() { Fan("F", nil, FanOptions{}) })
	refuses(t, `home: Garage "G" needs an open state`, func() { Garage("G", nil, GarageOptions{}) })
	refuses(t, `home: Lock "L" needs a locked state and a hold of 0.1 to 5 s`, func() { Lock("L", nil, LockOptions{}) })
	refuses(t, `home: Plug "P" needs an on state, 0 to 1e5 watts and 0 to 1e6 kWh today`,
		func() { Plug("P", on, (*ui.Signal[float64])(nil), PlugOptions{}) })
	refuses(t, `home: Speaker "S" needs a track title, a playing state and a volume of 0 to 1`,
		func() { Speaker("S", nil, on, level, SpeakerOptions{}) })
	refuses(t, `home: Vacuum "V" needs a known state and a battery of 0 to 1`, func() { Vacuum("V", nil, 1, VacuumOptions{}) })
	refuses(t, `home: Humidity "Humidity" needs 0 to 100 percent and a band inside it`,
		func() { Humidity((func() float64)(nil), HumidityOptions{}) })
	refuses(t, `home: Rooms "Rooms" needs rooms and a picked name among them`, func() { Rooms([]Room{{"a", "A", "sofa", 0}}, nil, RoomsOptions{}) })
	refuses(t, `home: Scene "Scenes" needs scenes and an active name among them`, func() { Scene([]SceneItem{}, sig(""), SceneOptions{}) })
	refuses(t, `home: Sprinklers "Sprinklers" needs zones and a running name among them`,
		func() { Sprinklers([]Zone{{"a", "A", 1}}, nil, SprinklersOptions{}) })
	refuses(t, `home: Energy "Energy today" needs 2 to 48 values, each with a label`,
		func() { Energy((*ui.Signal[[]EnergyUse])(nil), EnergyOptions{}) })
}

func TestSpacingScalesTheParts(t *testing.T) {
	var c *ui.Context
	tt := open(t, func() {
		c = ui.Current()
		Lock("Door", sig(true), LockOptions{})
		Plug("Lamp", sig(true), 5, PlugOptions{})
		Thermostat("Hall", sig(20.0), 20, ThermostatOptions{})
	}, 600, 1200)
	size := func(name string) ui.Point {
		r := uitest.Find(t, tt, name)
		return ui.Point{X: r.W, Y: r.H}
	}
	names := []string{"Unlock Door", "Switch Lamp", "Warmer"}
	was := make([]ui.Point, len(names))
	for i, n := range names {
		was[i] = size(n)
	}
	th := *c.Theme()
	th.Spacing = 6
	c.SetTheme(&th)
	tt.Frame()
	tt.Advance(time.Second)
	for i, want := range []ui.Point{{X: 88, Y: 88}, {X: 36, Y: 20}, {X: 44, Y: 44}} {
		if wide := (ui.Point{X: want.X * 1.5, Y: want.Y * 1.5}); was[i] != want || size(names[i]) != wide {
			t.Errorf("%s: %v at spacing 4, %v at 6, want %v and %v", names[i], was[i], size(names[i]), want, wide)
		}
	}
}

func TestCuesOnlyForEdits(t *testing.T) {
	on := sig(false)
	tt := open(t, func() { Device("TV", "tv", on, DeviceOptions{}) }, 300, 300)
	before := uitest.Baseline()
	on.Set(true)
	tt.Advance(time.Second)
	uitest.Cues(t, before)
	shows(t, tt, "On")
	clicked(t, tt, "Switch TV", sound.Toggle)
	shows(t, tt, "Off")
}
