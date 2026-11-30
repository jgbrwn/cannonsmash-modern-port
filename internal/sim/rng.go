// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

// cannonRNG is an explicit match-local rand() source. C's rand() sequence was
// libc-dependent, so the exact sequence cannot be portable; its RAND(N) float
// expression and inclusive 31-bit range are preserved (ttinc.h).
type cannonRNG struct{ state uint32 }

func newCannonRNG(seed int64) *cannonRNG {
	return &cannonRNG{state: uint32(uint64(seed) & 0x7fffffff)}
}
func (r *cannonRNG) next() int32 {
	r.state = (1103515245*r.state + 12345) & 0x7fffffff
	return int32(r.state)
}
func (r *cannonRNG) rand(n int) int {
	if n == 0 {
		return 0
	}
	// Original: (int)((float)(N)*rand()/RAND_MAX). Operations are float32.
	return int(float32(n) * float32(r.next()) / float32(2147483647))
}
