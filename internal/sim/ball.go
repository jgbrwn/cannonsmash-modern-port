// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

import "math"

func sqrt(x float64) float64     { return math.Sqrt(x) }
func hypot(x, y float64) float64 { return math.Hypot(x, y) }
func gravity(spin float64) float64 {
	// csmash/ttinc.h: #define GRAVITY(spin) ((float)(9.8+spin*5)).
	return float64(float32(9.8 + spin*5))
}
func safeLog(x float64) float64 {
	// Ball.cpp's LOG returns -10e10 for non-positive input.
	if x <= 0 {
		return -10e10
	}
	return math.Log(x)
}

type ball struct {
	x, v   Vec3
	spin   Vec2
	status int
}

type ballStep struct {
	dead       bool
	deadStatus int
	reset      bool
	bounce     bool
	net        bool
}

func (b ball) clone() ball { return b }

// advance is Ball::Move plus CollisionCheck from csmash/Ball.cpp. reset is
// non-nil only for the live match ball; prediction copies never score points.
func (b *ball) advance(reset func(*ball)) (out ballStep) {
	if b.status < 0 {
		b.status--
	}
	if b.status < -100 || b.status == 8 {
		if reset != nil {
			reset(b)
		} else {
			// A cloned Ball::Reset still observes global players. The caller's
			// prediction reset supplies identical coordinates through reset.
			b.status = 8
			b.v = Vec3{}
		}
		out.reset = true
		return out
	}

	oldX, oldV, oldSpin := b.x, b.v, b.spin
	rot := oldSpin.X/PHY - oldSpin.X/PHY*math.Exp(-PHY*Tick)
	b.v.X = (oldV.X*math.Cos(rot) - oldV.Y*math.Sin(rot)) * math.Exp(-PHY*Tick)
	b.v.Y = (oldV.X*math.Sin(rot) + oldV.Y*math.Cos(rot)) * math.Exp(-PHY*Tick)
	b.v.Z = (oldV.Z+gravity(oldSpin.Y)/PHY)*math.Exp(-PHY*Tick) - gravity(oldSpin.Y)/PHY
	if oldSpin.X == 0 {
		b.x.X = oldX.X + oldV.X/PHY - oldV.X/PHY*math.Exp(-PHY*Tick)
		b.x.Y = oldX.Y + oldV.Y/PHY - oldV.Y/PHY*math.Exp(-PHY*Tick)
	} else {
		theta := oldSpin.X/PHY - oldSpin.X/PHY*math.Exp(-PHY*Tick)
		b.x.X = oldV.Y/oldSpin.X*math.Cos(theta) - (-oldV.X/oldSpin.X)*math.Sin(theta) + oldX.X - oldV.Y/oldSpin.X
		b.x.Y = oldV.Y/oldSpin.X*math.Sin(theta) + (-oldV.X/oldSpin.X)*math.Cos(theta) + oldX.Y + oldV.X/oldSpin.X
	}
	b.x.Z = (PHY*oldV.Z+gravity(oldSpin.Y))/(PHY*PHY) -
		(PHY*oldV.Z+gravity(oldSpin.Y))/(PHY*PHY)*math.Exp(-PHY*Tick) -
		gravity(oldSpin.Y)/PHY*Tick + oldX.Z
	b.spin.X = oldSpin.X * math.Exp(-PHY*Tick)
	b.collision(oldX, oldV, oldSpin, &out)
	return out
}

func (b *ball) kill(out *ballStep) {
	if b.status >= 0 {
		out.dead = true
		out.deadStatus = b.status
		b.status = -1
	}
}

// collision is a deliberate line-for-line port of Ball::CollisionCheck,
// including its net-position and pre/post-bounce spin quirks.
func (b *ball) collision(x, v Vec3, spin Vec2, out *ballStep) {
	netT, tableT := Tick*100, Tick*100
	if x.Y*b.x.Y <= 0 {
		netT = math.Abs(x.Y / ((b.x.Y - x.Y) / Tick))
		if x.Z+(b.x.Z-x.Z)*netT/Tick < TableHeight ||
			x.Z+(b.x.Z-x.Z)*netT/Tick > TableHeight+NetHeight ||
			x.X+(b.x.X-x.X)*netT/Tick < -TableWidth/2-NetHeight ||
			x.X+(b.x.X-x.X)*netT/Tick > TableWidth/2+NetHeight {
			netT = Tick * 100
		}
	}
	if (x.Z-TableHeight)*(b.x.Z-TableHeight) <= 0 {
		tableT = math.Abs((x.Z - TableHeight) / ((b.x.Z - x.Z) / Tick))
		if tableT <= 0 ||
			x.Y+(b.x.Y-x.Y)*tableT/Tick < -TableLength/2 ||
			x.Y+(b.x.Y-x.Y)*tableT/Tick > TableLength/2 ||
			x.X+(b.x.X-x.X)*tableT/Tick < -TableWidth/2 ||
			x.X+(b.x.X-x.X)*tableT/Tick > TableWidth/2 {
			tableT = Tick * 100
		}
	}
	if netT < tableT {
		out.net = true
		b.v.X *= 0.5
		b.v.Y *= -0.2
		b.spin = b.spin.Scale(-0.8)
		b.x.Y = b.v.Y * (Tick - netT)
	}
	if tableT < netT {
		out.bounce = true
		tableY := x.Y + b.v.Y*tableT
		if tableY < 0 {
			switch b.status {
			case 2:
				b.status = 3
			case 4:
				b.status = 0
			default:
				b.kill(out)
			}
		} else {
			switch b.status {
			case 0:
				b.status = 1
			case 5:
				b.status = 2
			default:
				b.kill(out)
			}
		}

		var bv Vec3
		rot := spin.X/PHY - spin.X/PHY*math.Exp(-PHY*tableT)
		bv.X = (v.X*math.Cos(rot) - v.Y*math.Sin(rot)) * math.Exp(-PHY*tableT)
		bv.Y = (v.X*math.Sin(rot) + v.Y*math.Cos(rot)) * math.Exp(-PHY*tableT)
		bv.Z = (v.Z+gravity(spin.Y)/PHY)*math.Exp(-PHY*tableT) - gravity(spin.Y)/PHY
		if spin.X == 0 {
			b.x.X = x.X + v.X/PHY - v.X/PHY*math.Exp(-PHY*tableT)
			b.x.Y = x.Y + v.Y/PHY - v.Y/PHY*math.Exp(-PHY*tableT)
		} else {
			theta := spin.X/PHY - spin.X/PHY*math.Exp(-PHY*tableT)
			b.x.X = v.Y/spin.X*math.Cos(theta) - (-v.X/spin.X)*math.Sin(theta) + x.X - v.Y/spin.X
			b.x.Y = v.Y/spin.X*math.Sin(theta) + (-v.X/spin.X)*math.Cos(theta) + x.Y + v.X/spin.X
		}
		b.x.Z = (PHY*v.Z+gravity(spin.Y))/(PHY*PHY) -
			(PHY*v.Z+gravity(spin.Y))/(PHY*PHY)*math.Exp(-PHY*tableT) -
			gravity(spin.Y)/PHY*tableT + x.Z
		b.spin.X = spin.X * math.Exp(-PHY*tableT)

		// These apparently redundant assignments are in the original.
		b.spin.X = spin.X * 0.95
		b.spin.Y = spin.Y * 0.8
		vXY := hypot(bv.X, bv.Y)
		bv.X += bv.X / vXY * b.spin.Y
		bv.Y += bv.Y / vXY * b.spin.Y
		bv.Z *= -TableE

		remaining := Tick - tableT
		rot = b.spin.X/PHY - b.spin.X/PHY*math.Exp(-PHY*remaining)
		b.v.X = (bv.X*math.Cos(rot) - bv.Y*math.Sin(rot)) * math.Exp(-PHY*remaining)
		b.v.Y = (bv.X*math.Sin(rot) + bv.Y*math.Cos(rot)) * math.Exp(-PHY*remaining)
		b.v.Z = (bv.Z+gravity(b.spin.Y)/PHY)*math.Exp(-PHY*remaining) - gravity(b.spin.Y)/PHY
		if b.spin.X == 0 {
			b.x.X = b.x.X + bv.X/PHY - bv.X/PHY*math.Exp(-PHY*remaining)
			b.x.Y = b.x.Y + bv.Y/PHY - bv.Y/PHY*math.Exp(-PHY*remaining)
		} else {
			theta := b.spin.X/PHY - b.spin.X/PHY*math.Exp(-PHY*remaining)
			b.x.X = bv.Y/b.spin.X*math.Cos(theta) - (-bv.X/b.spin.X)*math.Sin(theta) + b.x.X - bv.Y/b.spin.X
			b.x.Y = bv.Y/b.spin.X*math.Sin(theta) + (-bv.X/b.spin.X)*math.Cos(theta) + b.x.Y + bv.X/b.spin.X
		}
		b.x.Z = (PHY*bv.Z+gravity(b.spin.Y))/(PHY*PHY) -
			(PHY*bv.Z+gravity(b.spin.Y))/(PHY*PHY)*math.Exp(-PHY*remaining) -
			gravity(b.spin.Y)/PHY*remaining + b.x.Z
		b.spin.X = b.spin.X * math.Exp(-PHY*remaining)
		return
	}

	if b.x.X < -AreaXSize/2 {
		b.x.X = -AreaXSize / 2
		b.v.X = -b.v.X * TableE / 2
		b.kill(out)
	} else if b.x.X > AreaXSize/2 {
		b.x.X = AreaXSize / 2
		b.v.X = -b.v.X * TableE / 2
		b.kill(out)
	}
	if b.x.Y < -AreaYSize/2 {
		b.x.Y = -AreaYSize / 2
		b.v.Y = -b.v.Y * TableE / 2
		b.kill(out)
	} else if b.x.Y > AreaYSize/2 {
		b.x.Y = AreaYSize / 2
		b.v.Y = -b.v.Y * TableE / 2
		b.kill(out)
	}
	if b.x.Z < 0 {
		b.x.Z = 0
		b.v.Z = -b.v.Z * TableE
		if b.v.Y > 0 {
			b.v.Y += b.spin.Y * 0.8
		} else {
			b.v.Y -= b.spin.Y * 0.8
		}
		b.kill(out)
	} else if b.x.Z > AreaZSize {
		b.x.Z = AreaZSize
		b.v.Z = -b.v.Z * 0.1
		b.kill(out)
	}
}

func (b *ball) hit(v Vec3, spin Vec2) {
	b.spin, b.v = spin, v
	switch b.status {
	case 6:
		b.status = 4
	case 7:
		b.status = 5
	case 3:
		b.status = 0
	case 1:
		b.status = 2
	}
}
func (b *ball) toss(side int, power float64) {
	b.v.Z = power
	b.spin = Vec2{}
	if side > 0 {
		b.status = 6
	} else {
		b.status = 7
	}
}

func timeToReachTarget(target Vec2, velocity float64, spin Vec2, v *Vec3) float64 {
	if spin.X == 0 {
		v.X = target.X / target.Len() * velocity
		v.Y = target.Y / target.Len() * velocity
		if 1-PHY*target.Len()/velocity < 0 {
			return 100000
		}
		return -safeLog(1-PHY*target.Len()/velocity) / PHY
	}
	theta := math.Asin(target.Len() * spin.X / (2 * velocity))
	v.X = target.X/target.Len()*velocity*math.Cos(-theta) - target.Y/target.Len()*velocity*math.Sin(-theta)
	v.Y = target.X/target.Len()*velocity*math.Sin(-theta) + target.Y/target.Len()*velocity*math.Cos(-theta)
	if 1-2*PHY/spin.X*theta < 0 {
		return 100000
	}
	return -safeLog(1-2*PHY/spin.X*theta) / PHY
}

func timeToReachY(targetY float64, x Vec2, spin Vec2, v Vec3) (float64, float64) {
	v.Z = 0
	var target Vec2
	if spin.X == 0 {
		target = Vec2{x.X + v.X/v.Y*(targetY-x.Y), targetY}
		return timeToReachTarget(target.Sub(x), v.Len(), spin, &v), target.X
	}
	centerX := Vec2{x.X - v.Y/spin.X, x.Y + v.X/spin.X}
	rad := -(targetY-centerX.Y)*(targetY-centerX.Y) + (v.X*v.X+v.Y*v.Y)/(spin.X*spin.X)
	yTarget := Vec2{centerX.X + sqrt(rad), targetY}
	ip := (x.X-centerX.X)*(yTarget.X-centerX.X) + (x.Y-centerX.Y)*(yTarget.Y-centerX.Y)
	yTarget.X = centerX.X - sqrt(rad)
	ip2 := (x.X-centerX.X)*(yTarget.X-centerX.X) + (x.Y-centerX.Y)*(yTarget.Y-centerX.Y)
	if ip > ip2 {
		yTarget.X = centerX.X + sqrt(rad)
	}
	return timeToReachTarget(yTarget.Sub(x), v.Len(), spin, &v), yTarget.X
}

func vz0ToReachTarget(targetHeight float64, spin Vec2, t float64) float64 {
	if t != 0 {
		return (PHY*targetHeight+gravity(spin.Y)*t)/(1-math.Exp(-PHY*t)) - gravity(spin.Y)/PHY
	}
	return -targetHeight
}

// targetToV is Ball::TargetToV. In particular, the same-side early return and
// the final multiplication by level (after bisection) are original behavior.
func (b *ball) targetToV(target Vec2, level float64, spin Vec2, vMin, vMax float64) Vec3 {
	x := Vec2{b.x.X, b.x.Y}
	var v Vec3
	if target.Y*b.x.Y >= 0 {
		t2 := timeToReachTarget(target.Sub(x), vMax*level*0.5, spin, &v)
		v.Z = vz0ToReachTarget(TableHeight-b.x.Z, spin, t2)
		return v
	}
	var t1, t2, vCurrent float64
	for vMax-vMin > 0.001 {
		vCurrent = (vMin + vMax) / 2
		t2 = timeToReachTarget(target.Sub(x), vCurrent, spin, &v)
		t1, _ = timeToReachY(0, x, spin, v)
		v.Z = vz0ToReachTarget(TableHeight-b.x.Z, spin, t2)
		z1 := -(v.Z+gravity(spin.Y)/PHY)*math.Exp(-PHY*t1)/PHY - gravity(spin.Y)*t1/PHY + (v.Z+gravity(spin.Y)/PHY)/PHY
		if z1 < TableHeight+NetHeight-b.x.Z {
			vMax = vCurrent
		} else {
			vMin = vCurrent
		}
	}
	vCurrent *= level
	t2 = timeToReachTarget(target.Sub(x), vCurrent, spin, &v)
	v.Z = vz0ToReachTarget(TableHeight-b.x.Z, spin, t2)
	return v
}

// targetToVS is Ball::TargetToVS, including its exhaustive 0.01-spaced search
// for a first-bounce Y and its preference for the fastest valid candidate.
func (b *ball) targetToVS(target Vec2, level float64, spin Vec2) Vec3 {
	var bound Vec2
	var boundX, vXY, t1, t2, z float64
	var tmpV Vec3
	var sCurrent Vec2
	x := Vec2{b.x.X, b.x.Y}
	for bound.Y = -TableLength / 2; bound.Y < TableLength/2; bound.Y += Tick {
		if bound.Y*b.x.Y <= 0 {
			continue
		}
		vMin, vMax := 0.1, 30.0
		vCurrent := Vec3{}
		for vMax-vMin > 0.001 {
			vXY = (vMin + vMax) / 2
			xMin, xMax := -TableWidth/2, TableWidth/2
			for xMax-xMin > 0.001 {
				bound.X = (xMin + xMax) / 2
				sCurrent = spin
				t2 = timeToReachTarget(bound.Sub(x), vXY, sCurrent, &vCurrent)
				rotVx := vCurrent.X*math.Cos(sCurrent.X*t2) - vCurrent.Y*math.Sin(sCurrent.X*t2)
				rotVy := vCurrent.X*math.Sin(sCurrent.X*t2) + vCurrent.Y*math.Cos(sCurrent.X*t2)
				vCurrent.X, vCurrent.Y = rotVx, rotVy
				vCurrent = vCurrent.Scale(math.Exp(-PHY * t2))
				sCurrent.X *= math.Exp(-PHY * t2)
				vCurrentXY := hypot(vCurrent.X, vCurrent.Y)
				vCurrent.X += vCurrent.X / vCurrentXY * sCurrent.Y * 0.8
				vCurrent.Y += vCurrent.Y / vCurrentXY * sCurrent.Y * 0.8
				sCurrent.X *= 0.95
				sCurrent.Y *= 0.8
				t1, boundX = timeToReachY(target.Y, bound, sCurrent, vCurrent)
				if boundX < target.X {
					xMin = bound.X
				} else {
					xMax = bound.X
				}
			}
			vCurrent.Z = vz0ToReachTarget(TableHeight-b.x.Z, spin, t2)
			vCurrent.Z = (vCurrent.Z+gravity(spin.Y)/PHY)*math.Exp(-PHY*t2) - gravity(spin.Y)/PHY
			vCurrent.Z *= -TableE
			z = -(vCurrent.Z+gravity(spin.Y*0.8)/PHY)*math.Exp(-PHY*t1)/PHY -
				gravity(spin.Y*0.8)/PHY*t1 + (vCurrent.Z+gravity(spin.Y*0.8)/PHY)/PHY
			if z > 0 {
				vMax = vXY
			} else {
				vMin = vXY
			}
		}
		if math.Abs(z) > 0.01 {
			continue
		}
		t3, _ := timeToReachY(0, bound, sCurrent, vCurrent)
		z = -(vCurrent.Z+gravity(spin.Y*0.8)/PHY)*math.Exp(-PHY*t3)/PHY -
			gravity(spin.Y*0.8)/PHY*t3 + (vCurrent.Z+gravity(spin.Y*0.8)/PHY)/PHY
		if z > NetHeight+(1-level)*0.1 && vXY > hypot(tmpV.X, tmpV.Y) {
			t2 = timeToReachTarget(bound.Sub(x), vXY, spin, &tmpV)
			tmpV.Z = vz0ToReachTarget(TableHeight-b.x.Z, spin, t2)
		}
	}
	return tmpV
}

// SolveRally exposes Ball::TargetToV for tooling and deterministic tests.
// Ruleset07 retains the original API and selects the 0.7 vector-spin solver;
// RulesetClassic066 selects the 0.6.6 scalar-spin solver (spin.Y is m_spin and
// spin.X is ignored). Its bool is true for parity with C++; invalid degenerate
// inputs can still produce NaNs or zero.
func SolveRally(from BallState, target Vec2, level float64, spin Vec2, vMin, vMax float64, rulesets ...Ruleset) (Vec3, bool) {
	ruleset := Ruleset07
	if len(rulesets) != 0 {
		ruleset = rulesets[0]
	}
	b := ball{x: from.X, v: from.V, spin: from.Spin, status: from.Status}
	if ruleset == RulesetClassic066 {
		return b.classicTargetToV(target, level, spin.Y, vMin, vMax), true
	}
	return b.targetToV(target, level, spin, vMin, vMax), true
}

// SolveServe exposes Ball::TargetToVS. The optional ruleset has the same
// zero/default 0.7 and explicit Classic scalar-spin meaning as SolveRally.
func SolveServe(from BallState, target Vec2, level float64, spin Vec2, rulesets ...Ruleset) (Vec3, bool) {
	ruleset := Ruleset07
	if len(rulesets) != 0 {
		ruleset = rulesets[0]
	}
	b := ball{x: from.X, v: from.V, spin: from.Spin, status: from.Status}
	if ruleset == RulesetClassic066 {
		return b.classicTargetToVS(target, level, spin.Y), true
	}
	return b.targetToVS(target, level, spin), true
}
