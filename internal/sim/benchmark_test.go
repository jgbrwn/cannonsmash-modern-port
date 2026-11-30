// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

import "testing"

// BenchmarkOriginalRally measures simulation without raylib, audio or rendering.
func BenchmarkOriginalRally(b *testing.B) {
	m := NewMatch(DefaultConfig())
	m.score = Score{Far: 2} // CPU begins with service.
	in := neutralInput()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Step(in)
		if m.gameOver || i%2000 == 1999 {
			m = NewMatch(DefaultConfig())
			m.score = Score{Far: 2}
		}
	}
}
