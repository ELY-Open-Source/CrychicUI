package display

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WeatherCondition is the condition a Weather shows.
type WeatherCondition int

// Weather conditions.
const (
	WeatherSunny WeatherCondition = iota
	WeatherCloudy
	WeatherRainy
	WeatherSnowy
)

func (w WeatherCondition) known() bool { return w >= WeatherSunny && w <= WeatherSnowy }

// Weather is a condition icon and temperature.
func Weather[T ui.FloatValue](condition func() WeatherCondition, temperature T, unit string) ui.Element {
	const bad = "display: Weather needs a condition, finite temperature and unit"
	if unit == "" {
		panic(bad)
	}
	who := named("Weather", unit)
	need(condition, who, "condition")
	sky, degrees := checked(condition, WeatherCondition.known, bad), checked(number(temperature, who, "temperature"), finite, bad)
	shown := formatNumber(degrees.Get)
	return ui.Box().BaseStyle(valueBase).Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must([...]string{"sun", "cloud", "cloud-rain", "snowflake"}[sky.Get()]) }).
			BaseStyle(glyphBase).ContentTransition(ui.ContentTransition{})
		kit.Numeric(func() string { return shown() + unit }).Style(s.FontWeight(s.Bold))
	})
}
