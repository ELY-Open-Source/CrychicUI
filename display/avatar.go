package display

import "github.com/egoist/mygo/ui"

// Avatar is an image or initials in a circle.
func Avatar[N ui.StringValue](name N, image func() *ui.Bitmap) ui.Element {
	return avatarCircle(text(name, "Avatar", "name"), image, 40)
}
