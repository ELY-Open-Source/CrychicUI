package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// ProviderButton is a sign-in button with a provider icon.
func ProviderButton[L ui.StringValue](label L, iconName string, onClick func()) ui.Element {
	return textButton("ProviderButton", label, sound.Tap, onClick).Style(surface, reacting).Children(func() {
		glyph(iconName)
		words(label)
	})
}
