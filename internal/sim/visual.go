// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

import "math"

// BodyOffset is PlayerView's visual-only body translation in original Z-up
// coordinates. It is not part of collision, player movement or AI state.
type BodyOffset struct{ X, Y, Z float64 }

// VisualState exposes immutable presentation data computed from a completed
// simulation tick. Rendering must never advance Match or mutate these values.
type VisualState struct {
	Human, CPU BodyOffset
}

// Visual computes PlayerView::DrawPlayer's m_diff for the current tick.
// It projects a cloned ball only. No RNG, scoring, players or live ball state
// is changed. The original PlayerView's post-swing m_diff *= .95 belongs to
// its per-view persistent state and is therefore intentionally handled by
// the presentation layer rather than this read-only projection.
func (m *Match) Visual() VisualState {
	return VisualState{Human: m.bodyOffset(m.human), CPU: m.bodyOffset(m.cpu)}
}

// SwingEnd exposes the original timing boundary for the view's m_diff decay.
// playerIndex 0 is the near/human player; 1 is the far/CPU player.
func (m *Match) SwingEnd(playerIndex int) int {
	if playerIndex == 0 {
		return m.human.table().swingEnd
	}
	return m.cpu.table().swingEnd
}

func (m *Match) bodyOffset(p *player) (diff BodyOffset) {
	t := p.table()
	if p.swing <= t.backswing || p.swing >= t.hitStart {
		return
	}
	tmp := m.ball.clone()
	for i := p.swing; i < t.hitStart; i++ {
		m.predict(&tmp)
	}
	if (tmp.status == 3 && p.side == 1) || (tmp.status == 1 && p.side == -1) {
		hitpointX := p.x.X - t.hitX*float64(p.side)
		if p.forehand {
			hitpointX = p.x.X + t.hitX*float64(p.side)
		}
		n := float64(t.hitStart - p.swing)
		diff.X = tmp.x.X - (hitpointX + p.v.X*n*Tick)
		diff.Y = (tmp.x.Y - (p.x.Y + p.v.Y*n*Tick)) * float64(p.side)
		diff.Z = tmp.x.Z - .85
	}
	diff.X = math.Max(-.3, math.Min(.3, diff.X))
	diff.Y = math.Max(-.3, math.Min(.3, diff.Y))
	return
}
