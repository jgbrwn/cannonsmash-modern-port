// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package original

import (
	"math"
	"testing"
)

// The original parts.cpp renderer was run directly with its Fnormal frame 0,
// zero m_diff and identity modelview. These are its right-leg GL_MODELVIEW
// matrices converted from OpenGL column-major storage to mathematical rows.
// In particular, the original keeps the foot upright at floor level. Do not
// replace these with values from a reimplementation of the legacy affine ops.
func TestLegIKMatchesOriginalOpenGLMatrices(t *testing.T) {
	got := legIK(Identity(), Vec3{X: .1, Y: -.16, Z: .77}, Vec3{X: .25})
	want := [3][4][4]float64{
		{{-.981548965, -.064627953, .179957807, .100000001}, {0, .941148520, .337993145, -.159999996}, {-.191210836, .331756800, -.923783362, .769999981}, {0, 0, 0, 1}},
		{{-.981548965, .055071089, .183108613, .171263292}, {0, .957626700, -.288012356, -.026154712}, {-.191210836, -.282698244, -.939957500, .404181778}, {0, 0, 0, 1}},
		{{-.981548905, -.191210851, .000000056, .249999985}, {0, .000000268, 1.000000000, -.149999991}, {-.191210821, .981549025, -.000000298, .000000089}, {0, 0, 0, 1}},
	}
	for part := range got {
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				if math.Abs(got[part].V[i][j]-want[part][i][j]) > 2e-6 {
					t.Errorf("part %d M[%d][%d]=%.9f want %.9f\nfull=%+v", part, i, j, got[part].V[i][j], want[part][i][j], got[part].V)
				}
			}
		}
	}
}

// Also recorded by running the original drawleg with m_diff X=.1 and identity
// parent. The toe origin is fixed; the source legitimately rotates the shoe.
// This prevents a future "planted foot" cleanup from replacing source IK.
func TestLegIKLateralReachMatchesOriginalOpenGLFoot(t *testing.T) {
	got := legIK(Identity(), Vec3{X: .2, Y: -.16, Z: .77}, Vec3{X: .25})[2]
	want := [4][4]float64{
		{-.997898340, -.064798608, -.000000004, .25},
		{0, -.000000060, 1, -.149999991},
		{-.064798608, .997898340, .000000089, .000000030},
		{0, 0, 0, 1},
	}
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if math.Abs(got.V[i][j]-want[i][j]) > 2e-6 {
				t.Errorf("M[%d][%d]=%.9f want %.9f\nfull=%+v", i, j, got.V[i][j], want[i][j], got.V)
			}
		}
	}
}
