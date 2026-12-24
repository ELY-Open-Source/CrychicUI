package home

import (
	"image"
	"image/draw"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func same(a, b *image.RGBA) bool { return a.Rect == b.Rect && slices.Equal(a.Pix, b.Pix) }

// TestLooksFollow sets values from outside and compares pictures.
func TestLooksFollow(t *testing.T) {
	type look struct {
		view func()
		set  func()
	}
	rule := Rule{Name: "Rule", When: "Dusk", Then: "Lamp", WhenIcon: "sunset", ThenIcon: "lightbulb"}
	zones := []Zone{{"l", "Lawn", 9}, {"h", "Hedges", 8}}
	scenes := []SceneItem{{"e", "Evening", "sunset"}, {"a", "Away", "house"}}
	ran := 0
	for _, tc := range []struct {
		name string
		make func() look
	}{
		{"AirQuality", func() look {
			index, list := sig(42), lists(Pollutant{"p", "PM10", "14", "ppm"})
			return look{func() { AirQuality(index.Get, AirQualityOptions{Pollutants: list.Get}) },
				func() { index.Set(230); list.Set([]Pollutant{{"p", "PM2.5", "90", "ppb"}}) }}
		}},
		{"Automation", func() look {
			on := sig(true)
			return look{func() { Automation(rule, on, AutomationOptions{}) }, func() { on.Set(false) }}
		}},
		{"Blinds", func() look {
			at := sig(0.2)
			return look{func() { Blinds("Window", at, BlindsOptions{}) }, func() { at.Set(0.8) }}
		}},
		{"Camera", func() look {
			frame, at := sig(bitmap()), sig(time.Unix(0, 0))
			return look{func() { Camera("Porch", frame.Get, at.Get, CameraOptions{}) }, func() { frame.Set(nil) }}
		}},
		{"Device", func() look {
			on := sig(false)
			return look{func() { Device("TV", "tv", on, DeviceOptions{}) }, func() { on.Set(true) }}
		}},
		{"Energy", func() look {
			use := lists(EnergyUse{"a", "06:00", 1}, EnergyUse{"b", "07:00", 4}, EnergyUse{"c", "08:00", 1})
			return look{func() { Energy(use, EnergyOptions{}) },
				func() { use.Set([]EnergyUse{{"a", "06:00", 4}, {"b", "07:00", 2}, {"c", "08:00", 3}}) }}
		}},
		{"Fan", func() look {
			speed := sig(2)
			return look{func() { Fan("Fan", speed, FanOptions{}) }, func() { speed.Set(0) }}
		}},
		{"Garage", func() look {
			door := sig(false)
			return look{func() { Garage("Garage", door, GarageOptions{}) }, func() { door.Set(true) }}
		}},
		{"HomeSummary", func() look {
			now := sig(HomeStatus{Name: "Home", Inside: 21, Locked: true})
			return look{func() { HomeSummary(now.Get, HomeSummaryOptions{}) },
				func() { now.Set(HomeStatus{Name: "Cabin", Inside: 18, Energy: 3, Lights: 2, On: 5, Alerts: 2}) }}
		}},
		{"Humidity", func() look {
			at := sig(20.0)
			return look{func() { Humidity(at, HumidityOptions{}) }, func() { at.Set(80) }}
		}},
		{"Light", func() look {
			on, level, tone := sig(true), sig(0.7), sig(0)
			return look{func() { Light("Lamp", on, level, tone, LightOptions{}) }, func() { level.Set(0.3); tone.Set(2) }}
		}},
		{"Light switch", func() look {
			on, level, tone := sig(true), sig(0.7), sig(0)
			return look{func() { Light("Lamp", on, level, tone, LightOptions{}) }, func() { on.Set(false) }}
		}},
		{"Lock", func() look {
			locked := sig(true)
			return look{func() { Lock("Door", locked, LockOptions{}) }, func() { locked.Set(false) }}
		}},
		{"Plug", func() look {
			on, watts, today := sig(false), sig(5.0), sig(0.0)
			return look{func() { Plug("Plug", on, watts, PlugOptions{Today: today.Get}) },
				func() { on.Set(true); watts.Set(40); today.Set(0.4) }}
		}},
		{"Rooms", func() look {
			rooms, picked := lists(Room{"a", "Attic", "sofa", 0}, Room{"h", "Hall", "house", 2}), sig("a")
			return look{func() { Rooms(rooms, picked, RoomsOptions{}) },
				func() { rooms.Set([]Room{{"a", "Attic", "bath", 1}, {"h", "Hall", "house", 0}}); picked.Set("h") }}
		}},
		{"Scene", func() look {
			list, active := lists(scenes...), sig("e")
			return look{func() { Scene(list, active, SceneOptions{}) },
				func() { list.Set([]SceneItem{scenes[0], {"a", "Out", "moon"}}); active.Set("a") }}
		}},
		{"Sensors", func() look {
			list := lists(Sensor{ID: "f", Name: "Front door"})
			return look{func() { Sensors(list, SensorsOptions{}) }, func() { list.Set([]Sensor{{ID: "f", Name: "Front door", Open: true}}) }}
		}},
		{"Speaker", func() look {
			track, playing, volume := sig(Track{Title: "Song"}), sig(true), sig(0.3)
			return look{func() { Speaker("Speaker", track.Get, playing, volume, SpeakerOptions{}) },
				func() { track.Set(Track{Title: "Song", Art: bitmap()}); playing.Set(false); volume.Set(0.8) }}
		}},
		{"Sprinklers", func() look {
			running := sig("l")
			return look{func() { Sprinklers(zones, running, SprinklersOptions{}) }, func() { running.Set("") }}
		}},
		{"Thermostat", func() look {
			target, current := sig(20.0), sig(20.0)
			return look{func() { Thermostat("Hall", target, current, ThermostatOptions{}) }, func() { target.Set(28); current.Set(19) }}
		}},
		{"Vacuum", func() look {
			state, battery := sig(Cleaning), sig(0.86)
			return look{func() { Vacuum("Robot", state, battery, VacuumOptions{}) }, func() { state.Set(Returning); battery.Set(0.1) }}
		}},
		{"Vacuum off its dock", func() look {
			state := sig(Docked)
			return look{func() { Vacuum("Robot", state, 1, VacuumOptions{}) }, func() { state.Set(Returning) }}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			a, b := tc.make(), tc.make()
			b.set()
			built := open(t, b.view, 420, 500)
			built.Advance(3 * time.Second)
			tt := open(t, a.view, 420, 500)
			before := tt.Image()
			a.set()
			tt.Frame()
			tt.Advance(5 * time.Second)
			if same(before, built.Image()) {
				t.Error("both values look the same")
			}
			if !same(tt.Image(), built.Image()) {
				t.Error("set from outside, it looks unlike one built so")
			}
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

// TestDrawingsMove checks parts that only their own Draw changes.
func TestDrawingsMove(t *testing.T) {
	all := ui.Rect{W: 420, H: 500}
	moved := func(what string, tt *ui.Tester, r ui.Rect, act func()) {
		t.Helper()
		part := func() *image.RGBA {
			out := image.NewRGBA(image.Rect(0, 0, int(r.W), int(r.H)))
			draw.Draw(out, out.Rect, tt.Image(), image.Pt(int(r.X), int(r.Y)), draw.Src)
			return out
		}
		before := part()
		act()
		if same(before, part()) {
			t.Errorf("%s stands still", what)
		}
	}
	for what, view := range map[string]func(){
		"a running fan":     func() { Fan("Fan", sig(1), FanOptions{}) },
		"a playing speaker": func() { Speaker("Speaker", always(Track{Title: "Song"}), sig(true), sig(0.5), SpeakerOptions{}) },
		"a cleaning vacuum": func() { Vacuum("Robot", sig(Cleaning), 1, VacuumOptions{}) },
	} {
		tt := open(t, view, 420, 500)
		moved(what, tt, all, func() { tt.Advance(200 * time.Millisecond) })
	}
	tt := open(t, func() { Lock("Door", sig(true), LockOptions{Hold: 3 * time.Second}) }, 420, 500)
	tt.Press(uitest.Find(t, tt, "Unlock Door").Center(), 0)
	tt.Advance(time.Second)
	moved("a held lock", tt, all, func() { tt.Advance(time.Second) })

	tt = open(t, func() { Energy([]EnergyUse{{"a", "06:00", 1}, {"b", "07:00", 2}}, EnergyOptions{}) }, 420, 500)
	r := uitest.Find(t, tt, "06:00")
	moved("a hovered bar", tt, ui.Rect{W: 420, H: r.Y}, func() {
		tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y - 12})
		tt.Advance(time.Second)
	})

	tt = open(t, func() { Sprinklers([]Zone{{"l", "Lawn", 1}}, sig("l"), SprinklersOptions{}) }, 420, 500)
	text := uitest.Find(t, tt, "0:58 left")
	below := ui.Rect{Y: text.Y + text.H, W: 420, H: 60}
	moved("a running zone's meter", tt, below, func() { tt.Advance(30 * time.Second) })
}

// TestLockRingDrains checks the charge just after it ends.
func TestLockRingDrains(t *testing.T) {
	for _, held := range []time.Duration{400 * time.Millisecond, 600 * time.Millisecond} {
		locked := sig(true)
		tt := open(t, func() { Lock("Door", locked, LockOptions{}) }, 400, 400)
		r := uitest.Find(t, tt, "Unlock Door")
		// Full ink holds little blue, the bare ring much.
		lit := func() bool { return tt.Image().RGBAAt(int(r.X+r.W/2+14), int(r.Y+r.H/2-39)).B < 130 }
		if lit() {
			t.Fatal("a ring at rest is charged")
		}
		hold(tt, r.Center(), held)
		holds(t, "the lock", locked, held < 600*time.Millisecond)
		if !lit() {
			t.Errorf("held %v, the charge went at once", held)
		}
		tt.Advance(250 * time.Millisecond)
		if lit() {
			t.Errorf("held %v, the charge stays", held)
		}
	}
}
