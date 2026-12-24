package media

import (
	"fmt"
	"image"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// halves is red on the left, blue on the right.
func halves() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 64, 48))
	for y := range 48 {
		for x := range 64 {
			c := redInk
			if x >= 32 {
				c = blueInk
			}
			img.SetRGBA(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

func TestImageView(t *testing.T) {
	img := ui.NewSignal[*ui.Bitmap](nil)
	tt := uitest.Open(t, uitest.Padded(func() { ImageView("Shot", img.Get, ImageViewOptions{}) }), 400, 400)
	tt.Frame()
	r := uitest.Find(t, tt, "Shot")
	if at(tt, r.X+r.W/2, r.Y+r.H/2, redInk) {
		t.Error("red shown before the image")
	}
	tt.Advance(400 * time.Millisecond)
	if !stirs(tt) {
		t.Error("placeholder does not shimmer")
	}
	img.Set(red)
	tt.Frame()
	uitest.Rests(t, tt, "image")
	if !at(tt, r.X+r.W/2, r.Y+r.H/2, redInk) {
		t.Error("image not shown")
	}
	shown := func() *ui.Bitmap { return red }
	rejects(t, `media: ImageView "" needs a label and a valid fit`, func() { ImageView("", shown, ImageViewOptions{}) })
	rejects(t, `media: ImageView "x" sizes must be finite and not negative`, func() { ImageView("x", shown, ImageViewOptions{Ratio: -1}) })
	rejects(t, `media: ImageView "x" needs a label and a valid fit`, func() { ImageView("x", shown, ImageViewOptions{Fit: 9}) })
}

func TestGallery(t *testing.T) {
	open, imgs := ui.NewSignal(""), shots(red, green, blue)
	tt := uitest.Open(t, func() { Gallery("Trip", imgs, open, GalleryOptions{}) }, 600, 500)
	tt.Frame()
	before := uitest.Baseline()
	click(t, tt, "Photo 2")
	if open.Peek() != "2" {
		t.Fatalf("open %q, want 2", open.Peek())
	}
	uitest.Rests(t, tt, "lightbox")
	if !at(tt, 300, 260, greenInk) {
		t.Error("lightbox does not show photo 2")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if open.Peek() != "3" {
		t.Errorf("open %q after Right twice, want 3", open.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() != "" {
		t.Errorf("open %q after Escape, want none", open.Peek())
	}
	uitest.Cues(t, before, sound.Open, sound.Swipe, sound.Close)
	rejects(t, `media: Gallery "x" needs a choice from -1 to 2`, func() { Gallery("x", imgs, ui.NewSignal("4"), GalleryOptions{}) })
	rejects(t, `media: Gallery "x" images must not be nil`, func() { Gallery("x", shots(nil), ui.NewSignal(""), GalleryOptions{}) })
}

func body(i int) { ui.Text(fmt.Sprint("Body ", i)) }

func TestCarousel(t *testing.T) {
	shown := ui.NewSignal(0)
	tt := uitest.Open(t, func() { Carousel("Tour", []int{0, 1, 2}, self, shown, body, CarouselOptions{}) }, 500, 400)
	uitest.Rests(t, tt, "carousel")
	view := uitest.Find(t, tt, "Tour")
	if r, ok := tt.Find("Body 1"); ok && r.W > 1 && r.X < view.X+view.W && r.X+r.W > view.X {
		t.Errorf("slide 1 visible before turning: %v", r)
	}
	before := uitest.Baseline()
	click(t, tt, "Next")
	if shown.Peek() != 1 {
		t.Fatalf("at %d after Next, want 1", shown.Peek())
	}
	tt.Advance(30 * time.Millisecond)
	uitest.Settles(t, tt, "carousel")
	if r := uitest.Find(t, tt, "Body 1"); r.X < view.X-1 || r.X > view.X+view.W/2 {
		t.Errorf("slide 1 at %v, want inside %v", r, view)
	}
	click(t, tt, "Slide 3")
	_ = tt.Click("Next")
	tt.Frame()
	if shown.Peek() != 2 {
		t.Errorf("at %d, want 2", shown.Peek())
	}
	pull(tt, view.X+view.W/2, view.Y+view.H/2, 40, 80, 160)
	if shown.Peek() != 1 {
		t.Errorf("at %d after a drag right, want 1", shown.Peek())
	}
	uitest.Cues(t, before, sound.Swipe, sound.Swipe, sound.Swipe)
}

func TestCarouselKeys(t *testing.T) {
	shown := ui.NewSignal(1)
	tt := uitest.Open(t, func() { Carousel("Tour", []int{0, 1, 2}, self, shown, body, CarouselOptions{}) }, 500, 400)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if shown.Peek() != 0 {
		t.Errorf("at %d after Left, want 0", shown.Peek())
	}
}

func TestSlideshow(t *testing.T) {
	shown, changed := ui.NewSignal(0), 0
	tt := uitest.Open(t, func() {
		Slideshow("Show", []int{0, 1, 2}, self, shown, body, SlideshowOptions{Every: time.Second}).OnChange(func() { changed++ })
	}, 500, 400)
	tt.Frame()
	if !stirs(tt) {
		t.Error("progress bar does not run")
	}
	for i, want := range []int{1, 2, 0} {
		tt.Advance(1050 * time.Millisecond)
		if shown.Peek() != want {
			t.Fatalf("step %d: at %d, want %d", i, shown.Peek(), want)
		}
	}
	shown.Set(2)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	if shown.Peek() != 2 {
		t.Errorf("a set slide moved on early: %d", shown.Peek())
	}
	if changed != 3 {
		t.Errorf("changed %d times, want 3", changed)
	}
}

func TestThumbStrip(t *testing.T) {
	shown := ui.NewSignal("1")
	tt := uitest.Open(t, func() { ThumbStrip("Strip", shots(red, green, blue), shown, ThumbStripOptions{}) }, 500, 400)
	tt.Frame()
	root := uitest.Find(t, tt, "Strip")
	before := uitest.Baseline()
	click(t, tt, "Photo 3")
	if shown.Peek() != "3" {
		t.Fatalf("at %q, want 3", shown.Peek())
	}
	uitest.Rests(t, tt, "strip")
	if !at(tt, root.X+root.W/2, root.Y+60, blueInk) {
		t.Error("main image is not photo 3")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if shown.Peek() != "2" {
		t.Errorf("at %q after Left, want 2", shown.Peek())
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
}

func TestZoomImage(t *testing.T) {
	z, img := ui.NewSignal(1.0), halves()
	tt := uitest.Open(t, func() { ZoomImage("Map", img, z, ZoomImageOptions{}) }, 500, 400)
	tt.Frame()
	r := uitest.Find(t, tt, "Map")
	mid := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	before := uitest.Baseline()
	tt.Scroll(mid, 0, -40)
	tt.Frame()
	if z.Peek() != 1.25 {
		t.Fatalf("zoom %v after a wheel notch, want 1.25", z.Peek())
	}
	click(t, tt, "Zoom in")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEqual)
	tt.Frame()
	if z.Peek() != 1.75 {
		t.Fatalf("zoom %v, want 1.75", z.Peek())
	}
	tt.Key(0, ui.Key0)
	tt.Key(0, ui.Key0)
	tt.Frame()
	if z.Peek() != 1 {
		t.Errorf("zoom %v after 0, want 1", z.Peek())
	}
	tt.Scroll(mid, 0, 40)
	tt.Frame()
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	z.Set(2)
	tt.Frame()
	uitest.Rests(t, tt, "zoom")
	if !at(tt, mid.X+12, mid.Y, blueInk) {
		t.Fatal("right of center is not blue at zoom 2")
	}
	before = uitest.Baseline()
	pull(tt, mid.X, mid.Y, 20, 40, 60)
	uitest.Rests(t, tt, "pan")
	if !at(tt, mid.X+12, mid.Y, redInk) {
		t.Error("a drag right did not pan the red half under center")
	}
	uitest.Cues(t, before, sound.Tick)
	bad := `media: ZoomImage "x" needs a finite max above 1 and a zoom from 1 to max`
	rejects(t, bad, func() { ZoomImage("x", red, z, ZoomImageOptions{Max: 1}) })
	rejects(t, bad, func() { ZoomImage("x", red, ui.NewSignal(9.0), ZoomImageOptions{}) })
}

func TestCompare(t *testing.T) {
	split := ui.NewSignal(0.5)
	tt := uitest.Open(t, uitest.Padded(func() { Compare("Edit", red, blue, split, CompareOptions{}) }), 420, 400)
	uitest.Rests(t, tt, "compare")
	r := uitest.Find(t, tt, "Edit")
	y := r.Y + r.H*0.75
	if !at(tt, r.X+r.W*0.2, y, redInk) || !at(tt, r.X+r.W*0.8, y, blueInk) {
		t.Fatal("before should be left, after right")
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if math.Abs(split.Peek()-0.51) > 1e-9 {
		t.Errorf("split %v after Right, want 0.51", split.Peek())
	}
	p := ui.Point{X: r.X + r.W*0.25, Y: y}
	tt.Press(p, 0)
	tt.Frame()
	tt.Release(p)
	uitest.Rests(t, tt, "compare")
	if math.Abs(split.Peek()-0.25) > 0.03 {
		t.Errorf("split %v after a press at a quarter", split.Peek())
	}
	if !at(tt, r.X+r.W*0.4, y, blueInk) {
		t.Error("after not shown right of a quarter")
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	rejects(t, `media: Compare "x" needs a split from 0 to 1`, func() { Compare("x", red, blue, ui.NewSignal(2.0), CompareOptions{}) })
}

func TestCompareMirrors(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() { Compare("Edit", red, blue, ui.NewSignal(0.3), CompareOptions{}) }), 420, 400)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	uitest.Rests(t, tt, "compare")
	r := uitest.Find(t, tt, "Edit")
	y := r.Y + r.H*0.75
	if !at(tt, r.X+r.W*0.85, y, redInk) || !at(tt, r.X+r.W*0.4, y, blueInk) {
		t.Error("before should be right, after left")
	}
}

func TestCropper(t *testing.T) {
	crop, sq := ui.NewSignal(Crop{0.2, 0.2, 0.4, 0.4}), photo(220, 40, 40, 100, 100)
	tt := uitest.Open(t, uitest.Padded(func() { Cropper("Avatar", sq, crop, CropperOptions{}) }), 320, 340)
	uitest.Rests(t, tt, "cropper")
	r := uitest.Find(t, tt, "Avatar")
	if !at(tt, r.X+r.W*0.4, r.Y+r.H*0.4, redInk) || at(tt, r.X+r.W*0.9, r.Y+r.H*0.9, redInk) {
		t.Error("outside the crop should be shaded, inside clear")
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Frame()
	if k := crop.Peek(); math.Abs(k.X-0.21) > 1e-9 || math.Abs(k.W-0.41) > 1e-9 {
		t.Errorf("crop %+v after Right and Shift+Right", k)
	}
	// The tooltip bears the same name, so compute it.
	k := crop.Peek()
	pull(tt, r.X+r.W*float32(k.X+k.W/2), r.Y+r.H*float32(k.Y+k.H/2), 10, 20, 30)
	if want := 0.21 + 30/float64(r.W); math.Abs(crop.Peek().X-want) > 0.01 {
		t.Errorf("x %v after a 30 DIP drag, want %v", crop.Peek().X, want)
	}
	g := uitest.Find(t, tt, "Bottom right corner")
	from := ui.Point{X: g.X + g.W/2, Y: g.Y + g.H/2}
	tt.Drag(from, ui.Point{X: from.X + 500, Y: from.Y + 500})
	if k := crop.Peek(); k.X+k.W > 1+1e-9 || k.Y+k.H > 1+1e-9 || math.Abs(k.X+k.W-1) > 1e-6 {
		t.Errorf("crop %+v did not stop at the image edge", k)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	bad := `media: Cropper "x" needs a min side in (0, 1] and a crop inside the image`
	rejects(t, bad, func() { Cropper("x", sq, ui.NewSignal(Crop{0, 0, 0.05, 0.5}), CropperOptions{}) })
	rejects(t, bad, func() { Cropper("x", sq, ui.NewSignal(Crop{0.8, 0, 0.5, 0.5}), CropperOptions{}) })
}

func TestImageFilters(t *testing.T) {
	f := ui.NewSignal(Original)
	tt := uitest.Open(t, func() { ImageFilters("Looks", red, f, ImageFiltersOptions{}) }, 520, 420)
	uitest.Rests(t, tt, "filters")
	r := uitest.Find(t, tt, "Looks")
	plain := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+60))
	before := uitest.Baseline()
	click(t, tt, "Mono")
	if f.Peek() != Mono {
		t.Fatalf("filter %v, want Mono", f.Peek())
	}
	uitest.Rests(t, tt, "filters")
	p := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+60))
	if max(p.R, p.G, p.B)-min(p.R, p.G, p.B) > 8 {
		t.Errorf("Mono preview is not gray: %v", p)
	}
	click(t, tt, "Warm")
	uitest.Rests(t, tt, "filters")
	p = tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+60))
	if d := absDiff(p.R, plain.R) + absDiff(p.G, plain.G) + absDiff(p.B, plain.B); d < 15 {
		t.Errorf("Warm preview %v barely differs from the original %v", p, plain)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	bad := `media: ImageFilters "x" needs a known filter and a name for each or none`
	rejects(t, bad, func() { ImageFilters("x", red, f, ImageFiltersOptions{Names: []string{"a", "b"}}) })
	rejects(t, bad, func() { ImageFilters("x", red, ui.NewSignal(Filter(9)), ImageFiltersOptions{}) })
}
