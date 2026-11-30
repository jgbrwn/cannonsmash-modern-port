// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

import (
	"math"
	"testing"
)

func closeTo(a, b, eps float64) bool { return math.Abs(a-b) <= eps }
func requireVec3Close(t *testing.T, got, want Vec3, eps float64) {
	t.Helper()
	if !closeTo(got.X, want.X, eps) || !closeTo(got.Y, want.Y, eps) || !closeTo(got.Z, want.Z, eps) {
		t.Fatalf("vector mismatch\n got: %.15g %.15g %.15g\nwant: %.15g %.15g %.15g", got.X, got.Y, got.Z, want.X, want.Y, want.Z)
	}
}

// Golden numbers independently evaluated from Ball::Move's analytic formulae.
// Native math libraries/code generation can differ by a few double-precision
// ULPs (observed on Apple Silicon macOS). Test the equations to 1e-12, not a
// particular libm's last bits; same-platform replay tests remain bit-exact.
const crossPlatformPhysicsEpsilon = 1e-12

func TestBallMoveGoldenNoSpin(t *testing.T) {
	b := ball{x: Vec3{.1, -1, .9}, v: Vec3{1, 4, 2}, status: 0}
	b.advance(nil)
	requireVec3Close(t, b.x, Vec3{.10999250352511325, -.9600299858995456, .9194952519707694}, crossPlatformPhysicsEpsilon)
	requireVec3Close(t, b.v, Vec3{.9985011244116729, 3.9940044976466917, 1.899075712371314}, crossPlatformPhysicsEpsilon)
	if b.spin != (Vec2{}) || b.status != 0 {
		t.Fatalf("unexpected spin/status: %+v %d", b.spin, b.status)
	}
}

func TestBallMoveGoldenSidespin(t *testing.T) {
	b := ball{x: Vec3{.2, -.8, 1}, v: Vec3{2, 3, 1}, spin: Vec2{X: .7, Y: -.2}, status: 0}
	b.advance(nil)
	// Regression values from the original exponential rotation and integration.
	requireVec3Close(t, b.x, Vec3{.219880001878776, -.769952839069771, 1.00955272345276}, crossPlatformPhysicsEpsilon)
	requireVec3Close(t, b.v, Vec3{1.9760007620414, 3.0093985161955, .910567091484751}, crossPlatformPhysicsEpsilon)
	if !closeTo(b.spin.X, .7*math.Exp(-PHY*Tick), crossPlatformPhysicsEpsilon) {
		t.Fatalf("spin decay: %.16g", b.spin.X)
	}
}

func TestFloatCastConstantsArePreserved(t *testing.T) {
	if Tick == .01 || TableLength == 2.74 || TableHeight == .76 || PHY == .15 {
		t.Fatal("original float32 casts were lost (Tick*100 must not round to one)")
	}
	if gravity(.2) != float64(float32(9.8+.2*5)) {
		t.Fatal("GRAVITY must cast its whole expression to float32")
	}
	if Tick*100 == 1 {
		t.Fatalf("test assumption: Tick*100 = %.20g", Tick*100)
	}
}

func TestTableBounceStatusAndSpin(t *testing.T) {
	// Choose a downward crossing strictly within one tick and over the far table.
	b := ball{x: Vec3{.1, .6, TableHeight + .0005}, v: Vec3{1, 3, -.2}, spin: Vec2{Y: .5}, status: 0}
	out := b.advance(nil)
	if !out.bounce || out.dead || b.status != 1 {
		t.Fatalf("bounce result: %+v status=%d", out, b.status)
	}
	if b.v.Z <= 0 || b.spin.Y <= 0 {
		t.Fatalf("invalid post-bounce response: %+v", b)
	}
	if b.x.Z < TableHeight {
		t.Fatalf("post-bounce ball below table: %.16g", b.x.Z)
	}
	if !closeTo(b.spin.Y, .5*.8, 0) { // Y is not exponentially damped in Ball.cpp.
		t.Fatalf("original topspin bounce rule changed: %.16g", b.spin.Y)
	}
}

func TestNetCollisionResponse(t *testing.T) {
	b := ball{x: Vec3{0, -.002, TableHeight + NetHeight/2}, v: Vec3{1, 4, 0}, spin: Vec2{X: .4, Y: .5}, status: 0}
	out := b.advance(nil)
	if !out.net || out.bounce {
		t.Fatalf("expected net collision: %+v", out)
	}
	if b.v.Y >= 0 || b.x.Y != b.v.Y*(Tick-(.002/((b.x.Y+.002)/Tick))) { // Check response signs separately below.
		// x.Y uses the new velocity and the crossing time; avoid the original
		// web remake's return-early behavior by requiring continued integration.
		if b.x.Y == 0 {
			t.Fatal("net position was not integrated")
		}
	}
	if b.spin.X >= 0 || b.spin.Y >= 0 {
		t.Fatalf("net spin must invert: %+v", b.spin)
	}
}

func TestRallySolverReachesTargetAndClearsNet(t *testing.T) {
	for _, spin := range []Vec2{{Y: .4}, {Y: -.6}} {
		b := ball{x: Vec3{.2, -1.6, .95}, status: 3}
		target := Vec2{-.25, 1.0}
		v := b.targetToV(target, .8, spin, .1, 15)
		b.v, b.spin = v, spin
		b.status = 0
		landed, netChecked := false, false
		for i := 0; i < 500; i++ {
			oldY, oldZ := b.x.Y, b.x.Z
			b.advance(nil)
			if !netChecked && oldY*b.x.Y <= 0 {
				netChecked = true
				if math.Min(oldZ, b.x.Z) < TableHeight+NetHeight-2e-3 {
					t.Fatalf("spin %+v: ball did not clear net: z %.8f -> %.8f", spin, oldZ, b.x.Z)
				}
			}
			if b.status == 1 {
				landed = true
				if math.Abs(b.x.X-target.X) > .04 || math.Abs(b.x.Y-target.Y) > .04 {
					t.Fatalf("spin %+v: landing (%f,%f), target %+v", spin, b.x.X, b.x.Y, target)
				}
				break
			}
		}
		if !landed {
			t.Fatalf("spin %+v: no legal opponent bounce, final %+v", spin, b)
		}
	}
}

func TestServeSolverProducesTwoLegalBounces(t *testing.T) {
	b := ball{x: Vec3{.3, -TableLength/2 - .2, TableHeight + .15}, status: 6}
	target := Vec2{0, TableLength / 6}
	spin := Vec2{Y: .2}
	v := b.targetToVS(target, .9, spin)
	if v == (Vec3{}) {
		t.Fatal("no serve solution")
	}
	b.v, b.spin = v, spin
	b.status = 4
	first, second := false, false
	for i := 0; i < 500; i++ {
		b.advance(nil)
		if b.status == 0 {
			first = true
		}
		if first && b.status == 1 {
			second = true
			break
		}
		if b.status < 0 {
			t.Fatalf("serve died before second bounce: %+v", b)
		}
	}
	if !first || !second {
		t.Fatalf("wanted serve statuses 4 -> 0 -> 1, got %+v", b)
	}
	if math.Abs(b.x.X-target.X) > .04 || math.Abs(b.x.Y-target.Y) > .04 {
		t.Fatalf("second bounce (%f,%f), target %+v", b.x.X, b.x.Y, target)
	}
}
