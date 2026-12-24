package media

// fits reports whether a crop lies inside the image.
func fits(k Crop, least float64) bool {
	const eps = 1e-9
	return k.X >= -eps && k.Y >= -eps && k.W >= least-eps && k.H >= least-eps && k.X+k.W <= 1+eps && k.Y+k.H <= 1+eps
}

// shift moves a crop, kept inside the image.
func shift(k Crop, dx, dy float64) Crop {
	k.X = max(0, min(1-k.W, k.X+dx))
	k.Y = max(0, min(1-k.H, k.Y+dy))
	return k
}

// resize drags crop corner i, top left first.
func resize(k Crop, i int, dx, dy, least float64) Crop {
	if i%2 == 0 {
		x := max(0, min(k.X+k.W-least, k.X+dx))
		k.W, k.X = k.W+k.X-x, x
	} else {
		k.W = max(least, min(1-k.X, k.W+dx))
	}
	if i < 2 {
		y := max(0, min(k.Y+k.H-least, k.Y+dy))
		k.H, k.Y = k.H+k.Y-y, y
	} else {
		k.H = max(least, min(1-k.Y, k.H+dy))
	}
	return k
}
