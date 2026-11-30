// Package original loads and renders the normal 20-part CannonSmash player.
//
// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations below.
// Geometry, animation and poses use the original right-handed, metre-scale
// Z-up coordinate system. Only the GPU boundary converts to raylib Y-up.
package original

import "math"

// Vec3 is an original CannonSmash coordinate (X/Y horizontal, Z up).
type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) sub(b Vec3) Vec3      { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) dot(b Vec3) float64   { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) cross(b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func (a Vec3) length() float64 { return math.Sqrt(a.dot(a)) }
func (a Vec3) normalized() Vec3 {
	l := a.length()
	if l == 0 {
		return Vec3{}
	}
	return a.scale(1 / l)
}

// Matrix is a conventional mathematical 4x4 matrix: V[row][column].
// Column vectors are transformed as M*v. This is deliberately independent
// of raylib's column-major storage, avoiding accidental double transposition.
type Matrix struct{ V [4][4]float64 }

func Identity() Matrix {
	var m Matrix
	for i := 0; i < 4; i++ {
		m.V[i][i] = 1
	}
	return m
}

func Translation(v Vec3) Matrix {
	m := Identity()
	m.V[0][3], m.V[1][3], m.V[2][3] = v.X, v.Y, v.Z
	return m
}

func (a Matrix) Mul(b Matrix) Matrix {
	var r Matrix
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			for k := 0; k < 4; k++ {
				r.V[i][j] += a.V[i][k] * b.V[k][j]
			}
		}
	}
	return r
}

func (m Matrix) TransformPoint(v Vec3) Vec3 {
	x := m.V[0][0]*v.X + m.V[0][1]*v.Y + m.V[0][2]*v.Z + m.V[0][3]
	y := m.V[1][0]*v.X + m.V[1][1]*v.Y + m.V[1][2]*v.Z + m.V[1][3]
	z := m.V[2][0]*v.X + m.V[2][1]*v.Y + m.V[2][2]*v.Z + m.V[2][3]
	w := m.V[3][0]*v.X + m.V[3][1]*v.Y + m.V[3][2]*v.Z + m.V[3][3]
	if w != 0 && w != 1 {
		x, y, z = x/w, y/w, z/w
	}
	return Vec3{x, y, z}
}

func (m Matrix) TransformDirection(v Vec3) Vec3 {
	return Vec3{
		m.V[0][0]*v.X + m.V[0][1]*v.Y + m.V[0][2]*v.Z,
		m.V[1][0]*v.X + m.V[1][1]*v.Y + m.V[1][2]*v.Z,
		m.V[2][0]*v.X + m.V[2][1]*v.Y + m.V[2][2]*v.Z,
	}
}

// These match rotateX/rotateY/rotateZ in csmash/affine after conversion from
// its row-vector helpers to this package's column-vector Matrix.
func rotateX(r float64) Matrix {
	m, c, s := Identity(), math.Cos(r), math.Sin(r)
	m.V[1][1], m.V[1][2] = c, -s
	m.V[2][1], m.V[2][2] = s, c
	return m
}
func rotateY(r float64) Matrix {
	m, c, s := Identity(), math.Cos(r), math.Sin(r)
	m.V[0][0], m.V[0][2] = c, s
	m.V[2][0], m.V[2][2] = -s, c
	return m
}
func rotateZ(r float64) Matrix {
	m, c, s := Identity(), math.Cos(r), math.Sin(r)
	m.V[0][0], m.V[0][1] = c, -s
	m.V[1][0], m.V[1][1] = s, c
	return m
}

// Quaternion stores the exact parser representation: W is the negation of
// the scalar in the source file, as in parts.cpp. XYZ are not negated.
type Quaternion struct{ W, X, Y, Z float64 }

// Matrix converts Quaternion2Affine's affine4F storage to mathematical M*v
// form (the same transpose convention used by ParseAffine), then places the
// track Origin in the translation column. Origin is not a pivot to subtract.
func (q Quaternion) Matrix(origin Vec3) Matrix {
	m := Identity()
	m.V[0][0] = 1 - 2*(q.Y*q.Y+q.Z*q.Z)
	m.V[0][1] = 2 * (q.X*q.Y + q.W*q.Z)
	m.V[0][2] = 2 * (q.X*q.Z - q.W*q.Y)
	m.V[1][0] = 2 * (q.X*q.Y - q.W*q.Z)
	m.V[1][1] = 1 - 2*(q.X*q.X+q.Z*q.Z)
	m.V[1][2] = 2 * (q.Y*q.Z + q.W*q.X)
	m.V[2][0] = 2 * (q.X*q.Z + q.W*q.Y)
	m.V[2][1] = 2 * (q.Y*q.Z - q.W*q.X)
	m.V[2][2] = 1 - 2*(q.X*q.X+q.Y*q.Y)
	m.V[0][3], m.V[1][3], m.V[2][3] = origin.X, origin.Y, origin.Z
	return m
}

func lerpQuaternion(a, b Quaternion, t float64) Quaternion {
	// Deliberately preserve parts.h: hemisphere test omits W and the result
	// is not renormalized. Integer simulation ticks normally do not use this.
	if a.X*b.X+a.Y*b.Y+a.Z*b.Z < 0 {
		b = Quaternion{-b.W, -b.X, -b.Y, -b.Z}
	}
	u := 1 - t
	return Quaternion{a.W*u + b.W*t, a.X*u + b.X*t, a.Y*u + b.Y*t, a.Z*u + b.Z*t}
}

// ToRaylib returns C*M*C^-1 where C(x,y,z)=(x,z,-y). GPU upload converts
// every local mesh position and normal by C first; pose evaluation stays Z-up.
func ToRaylib(m Matrix) [16]float32 {
	c := Matrix{V: [4][4]float64{{1, 0, 0, 0}, {0, 0, 1, 0}, {0, -1, 0, 0}, {0, 0, 0, 1}}}
	ci := Matrix{V: [4][4]float64{{1, 0, 0, 0}, {0, 0, -1, 0}, {0, 1, 0, 0}, {0, 0, 0, 1}}}
	r := c.Mul(m).Mul(ci)
	return [16]float32{
		float32(r.V[0][0]), float32(r.V[1][0]), float32(r.V[2][0]), float32(r.V[3][0]),
		float32(r.V[0][1]), float32(r.V[1][1]), float32(r.V[2][1]), float32(r.V[3][1]),
		float32(r.V[0][2]), float32(r.V[1][2]), float32(r.V[2][2]), float32(r.V[3][2]),
		float32(r.V[0][3]), float32(r.V[1][3]), float32(r.V[2][3]), float32(r.V[3][3]),
	}
}
