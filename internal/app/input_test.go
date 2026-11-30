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

func TestPointerTrackerPreservesVirtualHistoryAcrossBatch(t *testing.T) {
	var p pointerTracker
	x, y := p.sample(1104, 400, 1280, 800) // virtual (690,300)
	if x != 690 || y != 300 {
		t.Fatalf("initial virtual pointer=(%v,%v)", x, y)
	}
	p.recenter()
	p.recenter()
	if p.x != 654 || p.y != 300 {
		t.Fatalf("two virtual recenters=(%v,%v), want 654,300", p.x, p.y)
	}
	nativeX, nativeY := p.warp(1280, 800)
	if nativeX != 1046 || nativeY != 400 {
		t.Fatalf("single native warp=(%d,%d), want 1046,400", nativeX, nativeY)
	}
	// The OS reports the warp destination, not a new relative movement.
	vx, vy := p.sample(float64(nativeX), float64(nativeY), 1280, 800)
	if vx != 654 || vy != 300 {
		t.Fatalf("warp reconciliation moved virtual history: %v,%v", vx, vy)
	}
	// Subsequent physical motion is scaled once from native pixels, without
	// repeatedly truncating virtual/native coordinates every tick.
	x, _ = p.sample(1066, 400, 1280, 800)
	if x != 666.5 {
		t.Fatalf("scaled motion=%v, want 666.5", x)
	}
}

func TestPointerTrackerResizeAndResetDoNotCreatePhantomMotion(t *testing.T) {
	var p pointerTracker
	p.sample(1100, 400, 1280, 800)
	p.recenter()
	p.sample(400, 300, 800, 600)
	if p.x != 400 || p.y != 300 {
		t.Fatalf("resize inherited stale offset: %v,%v", p.x, p.y)
	}
	p.reset()
	p.sample(640, 400, 1280, 800)
	if p.x != 400 || p.y != 300 {
		t.Fatalf("new match inherited pointer history: %v,%v", p.x, p.y)
	}
}

func TestButtonBatchKeepsHeldPressThroughCatchUp(t *testing.T) {
	var b buttonBatch
	down := [3]bool{true, false, false}
	for tick := 0; tick < 8; tick++ {
		held := b.begin(down, [3]bool{})
		if !held[0] || held[1] || held[2] {
			t.Fatalf("tick %d lost held press: %v", tick, held)
		}
	}
	b.end([3]bool{})
	// A normal long hold is sampled again at the next frame poll.
	if !b.begin(down, [3]bool{})[0] {
		t.Fatal("normal hold lost state at next poll")
	}
	b.end([3]bool{})
}

func TestButtonBatchSamePollReleaseIsNotStretched(t *testing.T) {
	var b buttonBatch
	// Win32 keeps a press+release down for the event frame, but SDL's
	// ButtonFunc release clears the current history slot before all ticks.
	down, released := [3]bool{true, false, false}, [3]bool{true, false, false}
	if got := b.begin(down, released); got[0] {
		t.Fatal("same-poll press+release was stretched into gameplay")
	}
	b.end(released)
}

func TestButtonBatchResetBetweenMatches(t *testing.T) {
	b := buttonBatch{held: [3]bool{true, true, true}, active: true}
	b.reset()
	if got := b.begin([3]bool{}, [3]bool{}); got != [3]bool{} {
		t.Fatalf("new match inherited click state: %v", got)
	}
}

func TestButtonBatchDefersClickWhenRenderFrameHasNoTick(t *testing.T) {
	var b buttonBatch
	down := [3]bool{false, false, true}
	released := [3]bool{false, false, true}
	b.begin(down, released) // render-only frame; no Match.Step
	b.end(released)
	b.deferWithoutTick(down)
	if got := b.begin([3]bool{}, [3]bool{}); !got[2] {
		t.Fatal("press on a render-only frame was lost before the next tick")
	}
	b.end([3]bool{})
	if got := b.begin([3]bool{}, [3]bool{}); got[2] {
		t.Fatal("deferred one-shot click was delivered more than once")
	}
}

func TestPointerResetPreventsPauseMotionJump(t *testing.T) {
	var p pointerTracker
	p.sample(640, 400, 1280, 800)
	p.recenter()
	p.reset() // updatePlay's paused branch
	x, y := p.sample(900, 400, 1280, 800)
	if x != 562.5 || y != 300 {
		t.Fatalf("resume did not resync pointer: %v,%v", x, y)
	}
	if x == 725 {
		t.Fatal("stale pre-pause native motion was injected")
	}
}

func TestButtonBatchNoTickHoldDoesNotDuplicatePendingPress(t *testing.T) {
	var b buttonBatch
	down := [3]bool{true, false, false}
	b.begin(down, [3]bool{})
	b.end([3]bool{})
	b.deferWithoutTick(down)
	if b.pending[0] {
		t.Fatal("held press was incorrectly queued as another click")
	}
	b.begin(down, [3]bool{})
	b.end([3]bool{})
	b.deferWithoutTick(down)
	if b.pending[0] {
		t.Fatal("consecutive render-only frame duplicated held press")
	}
}
