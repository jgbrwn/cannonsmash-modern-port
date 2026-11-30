package app

import (
	"testing"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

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

func TestViewOffsetsDecayAfterSwingAndRemainPerPlayer(t *testing.T) {
	offsets := [2]sim.BodyOffset{{X: .2, Y: -.1, Z: .4}, {X: -.1}}
	projected := sim.VisualState{Human: sim.BodyOffset{X: .1, Y: .2}, CPU: sim.BodyOffset{X: -.2, Y: .1}}
	snapshot := sim.Snapshot{Human: sim.PlayerState{Swing: 10}, CPU: sim.PlayerState{Swing: 30}}
	updateViewOffsets(&offsets, projected, snapshot, [2]int{20, 30})
	if offsets[0] != projected.Human {
		t.Fatalf("active human reach not projected: %+v", offsets[0])
	}
	if offsets[1] != (sim.BodyOffset{X: -.095}) {
		t.Fatalf("CPU after-swing did not decay independently: %+v", offsets[1])
	}
	snapshot.Human.Swing = 20
	updateViewOffsets(&offsets, sim.VisualState{}, snapshot, [2]int{20, 30})
	if offsets[0] != (sim.BodyOffset{X: .095, Y: .19}) {
		t.Fatalf("human after-swing did not decay: %+v", offsets[0])
	}
	offsets = [2]sim.BodyOffset{}
	updateViewOffsets(&offsets, sim.VisualState{}, snapshot, [2]int{20, 30})
	if offsets != ([2]sim.BodyOffset{}) {
		t.Fatal("new match view state not reset")
	}
}

func TestCursorVisibilityRestoresPointerOutsideActivePlay(t *testing.T) {
	for _, test := range []struct {
		name                    string
		active, focused, hidden bool
	}{
		{"active windowed play", true, true, true},
		{"active fullscreen play uses same rule", true, true, true},
		{"pause or menu", false, true, false},
		{"unfocused window", true, false, false},
		{"unfocused menu", false, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := cursorHiddenDuringPlay(test.active, test.focused); got != test.hidden {
				t.Fatalf("cursorHiddenDuringPlay(%t, %t) = %t, want %t", test.active, test.focused, got, test.hidden)
			}
		})
	}
}
