package media

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestPhotoGrid(t *testing.T) {
	imgs := shots(red, green, green, green, green, green, green)
	tt := uitest.Open(t, uitest.Padded(func() { PhotoGrid("Wall", imgs, PhotoGridOptions{}) }), 480, 700)
	tt.Frame()
	uitest.Settles(t, tt, "grid")
	r := uitest.Find(t, tt, "Wall")
	if !at(tt, r.X+r.W*0.33, r.Y+r.W*0.33, redInk) {
		t.Error("first tile does not span two columns and two rows")
	}
	if !at(tt, r.X+r.W*0.85, r.Y+r.W*0.15, greenInk) {
		t.Error("second tile not beside the first")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W*0.33, Y: r.Y + r.W*0.33})
	tt.Frame()
	if !stirs(tt) {
		t.Error("tile does not lift on hover")
	}
	rejects(t, `media: PhotoGrid "x" columns must not be negative`, func() { PhotoGrid("x", imgs, PhotoGridOptions{Columns: -1}) })
}

func TestAlbumCard(t *testing.T) {
	playing, changed := ui.NewSignal(false), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		AlbumCard("Blue", "Joni", red, playing, AlbumCardOptions{}).OnChange(func() { changed++ })
	}), 400, 400)
	tt.Frame()
	uitest.Rests(t, tt, "card")
	p := uitest.Find(t, tt, "Play")
	hidden := tt.Image().RGBAAt(int(p.X+p.W/2), int(p.Y+p.H/2))
	r := uitest.Find(t, tt, "Blue")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.W/2})
	tt.Frame()
	uitest.Rests(t, tt, "play rising")
	if shown := tt.Image().RGBAAt(int(p.X+p.W/2), int(p.Y+p.H/2)); shown == hidden {
		t.Error("play does not rise on hover")
	}
	before := uitest.Baseline()
	click(t, tt, "Play")
	if !playing.Peek() || changed != 1 {
		t.Errorf("playing %v changed %d after Play", playing.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Toggle)
	rejects(t, `media: AlbumCard "" needs a title and state`, func() { AlbumCard("", "", nil, ui.NewSignal(false), AlbumCardOptions{}) })
}

func TestCoverFlow(t *testing.T) {
	front, changed := ui.NewSignal("1"), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		CoverFlow("Shelf", shots(red, green, blue), front, CoverFlowOptions{}).OnChange(func() { changed++ })
	}), 600, 400)
	tt.Frame()
	uitest.Rests(t, tt, "covers")
	r := uitest.Find(t, tt, "Shelf")
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	if !at(tt, cx, cy, redInk) {
		t.Fatal("first cover not in front")
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	uitest.Rests(t, tt, "turn")
	if front.Peek() != "2" || !at(tt, cx, cy, greenInk) {
		t.Errorf("at %q after Right, want the second cover in front", front.Peek())
	}
	if !at(tt, cx-100, cy, redInk) || !at(tt, cx+100, cy, blueInk) {
		t.Error("side covers do not show beside the front one")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	uitest.Rests(t, tt, "end")
	tt.ClickAt(ui.Point{X: cx - 66, Y: cy})
	tt.Frame()
	if front.Peek() != "3" {
		t.Errorf("at %q after a click on the front cover's edge, want 3", front.Peek())
	}
	tt.ClickAt(ui.Point{X: cx - 90, Y: cy})
	tt.Frame()
	if front.Peek() != "2" || changed != 3 {
		t.Errorf("at %q changed %d after a click on the left cover", front.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Swipe, sound.Swipe, sound.Swipe)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if front.Peek() != "1" {
		t.Errorf("at %q after Right in right-to-left, want 1", front.Peek())
	}
	rejects(t, `media: CoverFlow "x" needs a choice from 0 to 0`, func() { CoverFlow("x", shots(red), ui.NewSignal("4"), CoverFlowOptions{}) })
}

func TestCollage(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() { Collage("Mood", shots(red, green, blue), CollageOptions{}) }), 500, 400)
	tt.Frame()
	uitest.Settles(t, tt, "collage")
	r := uitest.Find(t, tt, "Mood")
	if !at(tt, r.X+r.W*0.3, r.Y+r.H/2, redInk) || !at(tt, r.X+r.W*0.85, r.Y+r.H/4, greenInk) ||
		!at(tt, r.X+r.W*0.85, r.Y+r.H*3/4, blueInk) {
		t.Error("collage is not one large image beside a column")
	}
	rejects(t, `media: Collage "x" images must not be nil`, func() { Collage("x", shots(nil), CollageOptions{}) })
}

func TestPolaroids(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() {
		Polaroids("Prints", []Print{{"b", red, "Beach"}, {"h", green, "Hills"}}, PolaroidsOptions{})
	}), 500, 500)
	tt.Frame()
	uitest.Rests(t, tt, "prints")
	if !shows(tt, "Beach") || !shows(tt, "Hills") {
		t.Errorf("texts %q, want both captions", tt.Texts())
	}
	r := uitest.Find(t, tt, "Prints")
	tilted := bytes.Clone(tt.Image().Pix)
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	uitest.Rests(t, tt, "lift")
	if bytes.Equal(tilted, tt.Image().Pix) {
		t.Error("top print does not lift on hover")
	}
	rejects(t, `media: Polaroids "x" images must not be nil`, func() {
		Polaroids("x", []Print{{"a", red, "a"}, {ID: "b", Caption: "b"}}, PolaroidsOptions{})
	})
}

func TestMediaGrid(t *testing.T) {
	items := []MediaItem{{"d", "Dunes", red, 0}, {"t", "Trailer", blue, 42 * time.Second}}
	picked, changed := ui.NewSignal(""), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		MediaGrid("Library", items, picked, MediaGridOptions{}).OnChange(func() { changed++ })
	}), 500, 400)
	tt.Frame()
	if !shows(tt, "0:42") || !shows(tt, "Photo") {
		t.Errorf("texts %q, want the clip length and the photo badge", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Trailer, Video")
	click(t, tt, "Trailer, Video")
	if picked.Peek() != "t" || changed != 1 {
		t.Errorf("picked %q changed %d", picked.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tap)
	rejects(t, `media: MediaGrid "x" items need distinct names, images and lengths not negative`, func() {
		MediaGrid("x", []MediaItem{{"1", "a", red, 0}, {"2", "a", blue, 0}}, ui.NewSignal(""), MediaGridOptions{})
	})
}

func TestImageStack(t *testing.T) {
	top, changed := ui.NewSignal("1"), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		ImageStack("Stack", shots(red, green, blue), top, ImageStackOptions{}).OnChange(func() { changed++ })
	}), 500, 400)
	tt.Frame()
	uitest.Rests(t, tt, "stack")
	r := uitest.Find(t, tt, "Stack")
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	if !at(tt, cx, cy, redInk) {
		t.Fatal("first image not in front")
	}
	before := uitest.Baseline()
	click(t, tt, "Stack")
	uitest.Settles(t, tt, "cycle")
	if top.Peek() != "2" || changed != 1 || !at(tt, cx, cy, greenInk) {
		t.Errorf("top %q changed %d, want the second image in front", top.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Swipe)
	rejects(t, `media: ImageStack "x" needs a choice from 0 to 0`, func() { ImageStack("x", shots(red), ui.NewSignal("4"), ImageStackOptions{}) })
}

// panX moves a framing's pan sideways from outside.
func panX(f *ui.Signal[Framing], x float64) {
	k := f.Peek()
	k.X = x
	f.Set(k)
}

func TestAvatarUpload(t *testing.T) {
	f, saved, changed := ui.NewSignal(Framing{Zoom: 2, X: 1}), 0, 0
	tt := uitest.Open(t, uitest.Padded(func() {
		AvatarUpload("Avatar", halves(), f, AvatarUploadOptions{OnSave: func() { saved++ }}).OnChange(func() { changed++ })
	}), 500, 500)
	tt.Frame()
	uitest.Rests(t, tt, "avatar")
	v := uitest.Find(t, tt, "Position")
	cx, cy := v.X+v.W/2, v.Y+v.H/2
	if !at(tt, cx, cy, redInk) {
		t.Error("pan right should show the left half in the circle")
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if f.Peek().X != 1 || changed != 2 {
		t.Errorf("x %v changed %d; the edge press must change nothing", f.Peek().X, changed)
	}
	panX(f, -1)
	tt.Frame()
	uitest.Rests(t, tt, "pan")
	if !at(tt, cx, cy, blueInk) {
		t.Error("pan left should show the right half")
	}
	pull(tt, cx, cy, 5, 10, 15, 20, 25, 30)
	want := -1 + 30/(float64(v.W)*(2*64.0/48-1)/2)
	if math.Abs(f.Peek().X-want) > 0.05 {
		t.Errorf("x %v after a 30 DIP drag, want %v", f.Peek().X, want)
	}
	click(t, tt, "Save")
	if saved != 1 {
		t.Errorf("saved %d", saved)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Success)
	bad := `media: AvatarUpload "x" needs a max above 1 and a framing within it`
	rejects(t, bad, func() { AvatarUpload("x", red, ui.NewSignal(Framing{Zoom: 1}), AvatarUploadOptions{Max: 1}) })
	rejects(t, bad, func() { AvatarUpload("x", red, ui.NewSignal(Framing{Zoom: 5}), AvatarUploadOptions{}) })
}

func thirds() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 300, 100))
	for y := range 100 {
		for x := range 300 {
			img.SetRGBA(x, y, []color.RGBA{redInk, greenInk, blueInk}[x/100])
		}
	}
	return ui.NewBitmap(img)
}

func TestAvatarUploadWide(t *testing.T) {
	f, pic := ui.NewSignal(Framing{Zoom: 2, X: 1}), thirds()
	tt := uitest.Open(t, uitest.Padded(func() { AvatarUpload("Avatar", pic, f, AvatarUploadOptions{}) }), 500, 500)
	tt.Frame()
	uitest.Rests(t, tt, "avatar")
	v := uitest.Find(t, tt, "Position")
	cx, cy := v.X+v.W/2, v.Y+v.H/2
	for _, k := range []struct {
		x    float64
		ink  color.RGBA
		part string
	}{{1, redInk, "left"}, {0, greenInk, "middle"}, {-1, blueInk, "right"}} {
		panX(f, k.x)
		tt.Frame()
		uitest.Rests(t, tt, "pan")
		if !at(tt, cx, cy, k.ink) {
			t.Errorf("x %v does not show the %s third", k.x, k.part)
		}
	}
}

func TestCoverFlowSkipsHidden(t *testing.T) {
	front, changed := ui.NewSignal("1"), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		CoverFlow("Shelf", shots(red, green, blue, red, green), front, CoverFlowOptions{}).OnChange(func() { changed++ })
	}), 600, 400)
	tt.Frame()
	uitest.Rests(t, tt, "covers")
	r := uitest.Find(t, tt, "Shelf")
	before := uitest.Baseline()
	tt.ClickAt(ui.Point{X: r.X + r.W/2 + 220, Y: r.Y + r.H/2})
	tt.Frame()
	if front.Peek() != "1" || changed != 0 {
		t.Errorf("at %q changed %d after a click on blank space", front.Peek(), changed)
	}
	uitest.Cues(t, before)
}
