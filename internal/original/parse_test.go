// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package original

import (
	"math"
	"strings"
	"testing"
)

func closeEnough(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
func vecEqual(t *testing.T, got, want Vec3) {
	t.Helper()
	if !closeEnough(got.X, want.X) || !closeEnough(got.Y, want.Y) || !closeEnough(got.Z, want.Z) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseDATColorsUVAndNormals(t *testing.T) {
	data := []byte("# test\n" +
		"point 0,(0,0,0); 0.25 0.75\n" +
		"point 1,(1,0,0); 0 1\n" +
		"point 2,(0,1,0); 1 1\n" +
		"point 3,(0,0,1); 1 0\n" +
		"plane 0,1,2; C4 # top\n" +
		"plane 0,3,1; C7 # side\n")
	m, err := ParseDAT(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Points) != 4 || len(m.Faces) != 2 {
		t.Fatalf("unexpected sizes: %+v", m)
	}
	if m.Faces[0].ColorIndex != 4 || m.Faces[1].ColorIndex != 7 {
		t.Fatalf("colors not retained: %+v", m.Faces)
	}
	if m.Texcoords[0] != [2]float64{.25, .25} {
		t.Fatalf("V flip wrong: %v", m.Texcoords[0])
	}
	// cross(next-current, previous-current) points up for this winding.
	vecEqual(t, m.Faces[0].Normal, Vec3{Z: 1})
	vecEqual(t, m.Faces[1].Normal, Vec3{Y: 1})
	// 90 degrees is outside MERGELIMIT, so each shared corner stays flat.
	vecEqual(t, m.Faces[0].Normals[0], Vec3{Z: 1})
	vecEqual(t, m.Faces[0].Normals[1], Vec3{Z: 1})
}

func TestParseDATQuadAndValidation(t *testing.T) {
	m, err := ParseDAT([]byte("point 0,(0,0,0);\npoint 1,(1,0,0);\npoint 2,(1,1,0);\npoint 3,(0,1,0);\nplane 0,1,2,3;\n"))
	if err != nil {
		t.Fatal(err)
	}
	if m.Faces[0].Count != 4 || m.Faces[0].Indices[3] != 3 {
		t.Fatalf("quad not preserved: %+v", m.Faces[0])
	}
	bad := []string{
		"point 1,(0,0,0);\nplane 0,0,0;\n",
		"point 0,(0,0,0);\npoint 1,(1,0,0);\npoint 2,(0,1,0);\nplane 0,1,9;\n",
		"point 0,(0,0);\n",
		"point 0,(0,0,0);\npoint 1,(1,0,0);\npoint 2,(0,1,0);\nplane 0,1,2,2;\n",
	}
	for _, data := range bad {
		if _, err := ParseDAT([]byte(data)); err == nil {
			t.Errorf("expected error for %q", data)
		}
	}
}

func TestParseAffineMapping(t *testing.T) {
	frames, err := ParseAffine([]byte("Frame 1\nAffine3((1,2,3)(4,5,6)(7,8,9)(0.021946,-0.159459,1.010000))\n"))
	if err != nil {
		t.Fatal(err)
	}
	m := frames[0]
	// affine4F's storage is transposed into mathematical M*v form. Translation
	// comes from file row 3 and must not create a projective bottom row.
	if m.V[0] != [4]float64{1, 4, 7, .021946} || m.V[1] != [4]float64{2, 5, 8, -.159459} || m.V[3] != [4]float64{0, 0, 0, 1} {
		t.Fatalf("wrong matrix: %+v", m)
	}
	vecEqual(t, m.TransformPoint(Vec3{1, 1, 1}), Vec3{12.021946, 14.840541, 19.01})
}

func TestParseQuaternionAndOriginalInterpolation(t *testing.T) {
	track, err := ParseQuaternion([]byte("Origin(-0.021945,0.159462,0.540)\nFrame 1\nQuaternion(1,(2.47013e-07,0,0))\nFrame 2\nQuaternion(0,(0,1,0))\n"))
	if err != nil {
		t.Fatal(err)
	}
	vecEqual(t, track.Origin, Vec3{-.021945, .159462, .540})
	if track.Frames[0].W != -1 || !closeEnough(track.Frames[0].X, 2.47013e-7) {
		t.Fatalf("parser sign/value: %+v", track.Frames[0])
	}
	q, err := track.sample(.5)
	if err != nil {
		t.Fatal(err)
	}
	if q.W != -.5 || q.X != 1.235065e-7 || q.Y != .5 {
		t.Fatalf("wrong component lerp: %+v", q)
	}
	// Hemisphere selection intentionally ignores W.
	a := Quaternion{W: 1, X: 1}
	b := Quaternion{W: 2, X: -1}
	q = lerpQuaternion(a, b, .25)
	if q.W != .25 || q.X != 1 {
		t.Fatalf("original hemisphere behavior changed: %+v", q)
	}
	if _, err := track.sample(2); err == nil {
		t.Fatal("expected frame bounds error")
	}
}

func TestParserRejectsTruncatedAnimation(t *testing.T) {
	if _, err := ParseAffine([]byte("Affine3((1,0,0))")); err == nil || !strings.Contains(err.Error(), "12 values") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := ParseQuaternion([]byte("Quaternion(1,(0,0,0))")); err == nil {
		t.Fatal("expected missing origin error")
	}
	if _, err := ParseQuaternion([]byte("Origin(0,0,0)")); err == nil {
		t.Fatal("expected no frames error")
	}
}
