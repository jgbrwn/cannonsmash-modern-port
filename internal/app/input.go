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

// pointerTracker keeps the original virtual pointer history independent of
// native-pixel rounding. SDL polls once before a tick batch, recenters history
// after every tick, then physically warps once after the batch. The frontend
// mirrors that ordering instead of scaling/truncating the pointer every tick.
type pointerTracker struct {
	x, y                     float64
	lastNativeX, lastNativeY float64
	width, height            int
	synced                   bool
}

func (p *pointerTracker) reset() { *p = pointerTracker{} }

func (p *pointerTracker) sample(nativeX, nativeY float64, width, height int) (float64, float64) {
	if !p.synced || p.width != width || p.height != height {
		p.x, p.y = mapMouse(nativeX, nativeY, width, height)
		p.width, p.height = width, height
		p.synced = true
	} else {
		p.x += (nativeX - p.lastNativeX) * 800 / float64(width)
		p.y += (nativeY - p.lastNativeY) * 600 / float64(height)
	}
	p.lastNativeX, p.lastNativeY = nativeX, nativeY
	return p.x, p.y
}

func (p *pointerTracker) recenter() (float64, float64) {
	p.x, p.y = recenterMouse(p.x, p.y)
	return p.x, p.y
}

func (p *pointerTracker) warp(width, height int) (int, int) {
	x := int(p.x * float64(width) / 800)
	y := int(p.y * float64(height) / 600)
	p.lastNativeX, p.lastNativeY = float64(x), float64(y)
	return x, y
}

// buttonBatch reproduces SDL's current history-slot semantics across a
// render-frame catch-up batch. A press already held at the poll stays down;
// a release observed at that same poll clears it before any ticks. A separate
// pending path retains a press on a render-only frame for the next tick.
type buttonBatch struct {
	held    [3]bool
	pending [3]bool
	active  bool
}

func (b *buttonBatch) begin(down, released [3]bool) [3]bool {
	if !b.active {
		for i, isDown := range down {
			// raylib Win32 reports a press+release in one event frame as both
			// down and released. SDL ButtonFunc clears that current history
			// slot before the batch, so do not stretch this short click.
			b.held[i] = (isDown && !released[i]) || b.pending[i]
			b.pending[i] = false
		}
		b.active = true
	}
	return b.held
}

// deferWithoutTick carries a press to the next frame that actually advances
// the 100 Hz simulation. Otherwise a render-only frame at 120/144 Hz can erase
// a click before the game sees it. This is frontend event delivery, not extra
// swing time in either simulation ruleset.
func (b *buttonBatch) deferWithoutTick(down [3]bool) {
	for i, isDown := range down {
		// begin() consumed the current frame's press into held. Only a press
		// not already represented there is new and needs next-tick delivery.
		b.pending[i] = b.pending[i] || (isDown && !b.held[i])
	}
}

func (b *buttonBatch) end(released [3]bool) {
	for i, up := range released {
		if up {
			b.held[i] = false
		}
	}
	b.active = false
}

func (b *buttonBatch) reset() { *b = buttonBatch{} }
