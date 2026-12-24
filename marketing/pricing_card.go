package marketing

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// PricingCardOptions word the card.
type PricingCardOptions struct {
	PlanWords
	// Yearly and Current follow; Current disables the button.
	Yearly, Current func() bool
}

// PricingCard is one plan with its features; cue Tap.
func PricingCard(p Plan, onChoose func(), o PricingCardOptions) ui.Element {
	validPlan("PricingCard", p)
	need("PricingCard", p.Name, "onChoose", onChoose)
	o.fill()
	yearly, current := orZero(o.Yearly), orZero(o.Current)
	return planCard(always(p), yearly, current, o.PlanWords, func() {
		sound.Play(sound.Tap)
		kit.Log("PricingCard", "chosen", "yearly", yearly())
		onChoose()
	})
}
