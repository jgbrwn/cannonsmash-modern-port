// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package original

import (
	"math"
	"testing"
)

func TestMatrixCompositionAndQuaternion(t *testing.T) {
	q := Quaternion{W: -math.Cos(math.Pi / 4), Z: math.Sin(math.Pi / 4)}
	m := q.Matrix(Vec3{X: .021946, Y: -.159459, Z: 1.01})
	vecEqual(t, m.TransformPoint(Vec3{}), Vec3{.021946, -.159459, 1.01})
	vecEqual(t, m.TransformDirection(Vec3{X: 1}), Vec3{Y: 1})
	composed := Translation(Vec3{X: 2}).Mul(rotateZ(math.Pi / 2))
	vecEqual(t, composed.TransformPoint(Vec3{X: 1}), Vec3{X: 2, Y: 1})
}

func TestToRaylibIsFullCoordinateConjugation(t *testing.T) {
	original := Translation(Vec3{X: .021946, Y: -.159459, Z: 1.01}).Mul(rotateZ(math.Pi / 2))
	a := ToRaylib(original)
	// Decode raylib's column-major storage back to mathematical rows.
	var ray Matrix
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			ray.V[row][col] = float64(a[col*4+row])
		}
	}
	// The caller supplies C*v because the uploaded DAT mesh is converted by
	// the same C at upload. Then C*M*C^-1 yields C*(M*v).
	originalInput := Vec3{X: .2, Y: .3, Z: .4}
	input := Vec3{X: originalInput.X, Y: originalInput.Z, Z: -originalInput.Y}
	wantOriginal := original.TransformPoint(originalInput)
	want := Vec3{X: wantOriginal.X, Y: wantOriginal.Z, Z: -wantOriginal.Y}
	got := ray.TransformPoint(input)
	if math.Abs(got.X-want.X) > 1e-6 || math.Abs(got.Y-want.Y) > 1e-6 || math.Abs(got.Z-want.Z) > 1e-6 {
		t.Fatalf("raylib conjugation got %+v want %+v", got, want)
	}
	// A rotation about original Z becomes a rotation about raylib Y.
	vecEqual(t, ray.TransformDirection(Vec3{X: 1}), Vec3{Z: -1})
}

func TestQuaternionMatrixMatchesOpenGLStorage(t *testing.T) {
	q := Quaternion{W: -.8, X: .1, Y: .2, Z: .3}
	m := q.Matrix(Vec3{X: 1, Y: 2, Z: 3})
	a := ToRaylib(m)
	// Translation is C*t=(1,3,-2).
	if a[12] != 1 || a[13] != 3 || a[14] != -2 || a[15] != 1 {
		t.Fatalf("translation layout: %v", a)
	}
	// Original m00 remains upper-left. Original m01 (row 0 col 1) becomes
	// -m01 at raylib row 0 col 2 under the Z-up -> Y-up permutation.
	want := -m.V[0][1]
	if math.Abs(float64(a[8])-want) > 1e-6 {
		t.Fatalf("basis conjugation: got %v want %v", a[8], want)
	}
}
