package app

// mapMouse converts any window to the original 800x600 coordinate space.
// The renderer/window size must not change simulation movement sensitivity.
func mapMouse(x, y float64, width, height int) (float64, float64) {
	if width <= 0 || height <= 0 {
		return 400, 300
	}
	return x * 800 / float64(width), y * 600 / float64(height)
}

// recenterMouse is Event::SetNextMousePointer's exact integer arithmetic.
// It is applied once per 100 Hz tick, not once per render frame.
func recenterMouse(x, y float64) (float64, float64) {
	ix, iy := int(x), int(y)
	ix = 400 + (ix-400)*15/16
	iy = 300 + (iy-300)*15/16
	return float64(ix), float64(iy)
}
