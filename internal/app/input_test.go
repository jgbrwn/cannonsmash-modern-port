package app

import "testing"

func TestMouseUsesOriginalCoordinateSpace(t *testing.T) {
	for _, size := range [][2]int{{800, 600}, {1280, 800}, {640, 400}, {1920, 1080}} {
		x, y := mapMouse(float64(size[0])*3/4, float64(size[1])/2, size[0], size[1])
		if x != 600 || y != 300 {
			t.Fatalf("%v: got %v,%v", size, x, y)
		}
	}
}

func TestOriginalMouseRecenterUsesTicksAndIntegerTruncation(t *testing.T) {
	x, y := recenterMouse(440, 280)
	if x != 437 || y != 282 {
		t.Fatalf("got %v,%v; want 437,282", x, y)
	}
	x, y = recenterMouse(400, 300)
	if x != 400 || y != 300 {
		t.Fatal("center moved")
	}
	x, y = recenterMouse(0, 0)
	if x != 25 || y != 19 {
		t.Fatalf("edge got %v,%v", x, y)
	}
}
