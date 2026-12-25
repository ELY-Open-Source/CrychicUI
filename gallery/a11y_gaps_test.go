package gallery

// a11yGaps are faults left open; see docs/accessibility.md.
var a11yGaps = map[string]string{
	"TestA11yMenus/button/DropdownButton":    "its popup is not told as a menu",
	"TestA11yPopups/button/DropdownButton":   "the focus stays on the button",
	"TestA11yPopups/typography/Footnote":     "its popup holds nothing focusable",
	"TestA11yPopups/feedback/Beacon":         "its popup holds nothing focusable",
	"TestA11yNames/input/RichEditor":         "MyGo's editor makes the unnamed rows",
	"TestA11yPointer/button/SlideConfirm":    "confirms by pointer only",
	"TestA11yPointer/input/SignaturePad":     "signs by pointer only",
	"TestA11yPointer/motion/Marquee":         "pauses by hover only",
	"TestA11yPointer/motion/VerticalMarquee": "pauses by hover only",
	"TestA11yPointer/motion/PullRefresh":     "pulls by pointer only",
	"TestA11yPointer/fx/ClickBurst":          "decoration",
	"TestA11yPointer/fx/WaterRipple":         "decoration",
	"TestA11yPointer/data/Inventory":         "the demo takes no pointer, nothing to match",
}
