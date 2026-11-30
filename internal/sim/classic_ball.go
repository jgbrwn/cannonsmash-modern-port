// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash 0.6.6: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE and NOTICE.

package sim

import "math"

// The 0.6.6 Ball stores one scalar m_spin. Vec2.Y is that scalar throughout
// the classic path; Vec2.X stays zero. Unlike 0.7 there is no sidespin vector,
// spin decay, exponential flight solution, or curved horizontal trajectory.

// advanceClassic is Ball::Move from the official 0.6.6 Ball.cpp. reset must be
// non-nil for the live ball and for match prediction, nil only for isolated
// solver/unit-test balls. Its presence distinguishes Control::IsPlaying; the
// match callback makes cloned BallDead side-effect free.
func (b *ball) advanceClassic(reset func(*ball)) (out ballStep) {
	if b.status < 0 {
		b.status--
	}
	if b.status < -100 || b.status == 8 {
		if reset != nil {
			reset(b)
		} else {
			b.status = 8
			b.v = Vec3{}
		}
		out.reset = true
		return out
	}

	x, y, z := b.x.X, b.x.Y, b.x.Z
	b.x.X += (b.v.X*2 - PHY*b.v.X*Tick) / 2 * Tick
	b.x.Y += (b.v.Y*2 - PHY*b.v.Y*Tick) / 2 * Tick
	b.x.Z += (b.v.Z*2 - gravity(b.spin.Y)*Tick - PHY*b.v.Z*Tick) / 2 * Tick

	netT, tableT := Tick*100, Tick*100
	if y*b.x.Y <= 0 {
		netT = math.Abs(y / ((b.x.Y - y) / Tick))
		if z+(b.x.Z-z)*netT/Tick < TableHeight ||
			z+(b.x.Z-z)*netT/Tick > TableHeight+NetHeight ||
			x+(b.x.X-x)*netT/Tick < -TableWidth/2-NetHeight ||
			x+(b.x.X-x)*netT/Tick > TableWidth/2+NetHeight {
			netT = Tick * 100
		}
	}
	if (z-TableHeight)*(b.x.Z-TableHeight) <= 0 {
		tableT = math.Abs((z - TableHeight) / ((b.x.Z - z) / Tick))
		if tableT <= 0 || y+(b.x.Y-y)*tableT/Tick < -TableLength/2 ||
			y+(b.x.Y-y)*tableT/Tick > TableLength/2 ||
			x+(b.x.X-x)*tableT/Tick < -TableWidth/2 ||
			x+(b.x.X-x)*tableT/Tick > TableWidth/2 {
			tableT = Tick * 100
		}
	}
	if netT < tableT {
		out.net = true
		b.v.X *= .5
		b.v.Y = -b.v.Y * .2
		b.spin.Y = -b.spin.Y * .8
		b.x.Y = b.v.Y * (Tick - netT)
	}
	if tableT < netT {
		out.bounce = true
		tableY := y + b.v.Y*tableT
		if tableY < 0 {
			switch b.status {
			case 2:
				b.status = 3
			case 4:
				b.status = 0
			default:
				classicBallDead(b, reset != nil, &out)
			}
		} else {
			switch b.status {
			case 0:
				b.status = 1
			case 5:
				b.status = 2
			default:
				classicBallDead(b, reset != nil, &out)
			}
		}

		b.v.Z -= gravity(b.spin.Y) * tableT
		b.v.Z += -PHY * b.v.Z * tableT
		b.v.Z *= -TableE
		b.x.Z = TableHeight + (Tick-tableT)*b.v.Z
		b.v.Z -= gravity(b.spin.Y) * (Tick - tableT)
		b.v.Z += -PHY * b.v.Z * (Tick - tableT)
		b.v.Y += -PHY * b.v.Y * tableT
		if b.v.Y > 0 {
			b.v.Y += b.spin.Y * .8
		} else {
			b.v.Y -= b.spin.Y * .8
		}
		b.v.Y += -PHY * b.v.Y * (Tick - tableT)
		b.v.X += -PHY * b.v.X * Tick
		b.spin.Y *= .8
		return out
	}

	if b.x.X < -AreaXSize/2 {
		b.x.X = -AreaXSize / 2
		b.v.X = -b.v.X * TableE / 2
		classicBallDead(b, reset != nil, &out)
	} else if b.x.X > AreaXSize/2 {
		b.x.X = AreaXSize / 2
		b.v.X = -b.v.X * TableE / 2
		classicBallDead(b, reset != nil, &out)
	}
	if b.x.Y < -AreaYSize/2 {
		b.x.Y = -AreaYSize / 2
		b.v.Y = -b.v.Y * TableE / 2
		classicBallDead(b, reset != nil, &out)
	} else if b.x.Y > AreaYSize/2 {
		b.x.Y = AreaYSize / 2
		b.v.Y = -b.v.Y * TableE / 2
		classicBallDead(b, reset != nil, &out)
	}
	if b.x.Z < 0 {
		b.x.Z = 0
		b.v.Z = -b.v.Z * TableE
		if b.v.Y > 0 {
			b.v.Y += b.spin.Y * .8
		} else {
			b.v.Y -= b.spin.Y * .8
		}
		classicBallDead(b, reset != nil, &out)
	} else if b.x.Z > AreaZSize {
		b.x.Z = AreaZSize
		b.v.Z = -b.v.Z * .1
		classicBallDead(b, reset != nil, &out)
	}

	b.v.Z -= gravity(b.spin.Y) * Tick
	b.v.X += -PHY * b.v.X * Tick
	b.v.Y += -PHY * b.v.Y * Tick
	b.v.Z += -PHY * b.v.Z * Tick
	return out
}

func classicBallDead(b *ball, live bool, out *ballStep) {
	if b.status >= 0 {
		if live {
			out.dead = true
			out.deadStatus = b.status
		}
		b.status = -1
	}
}

func (b *ball) tossClassic(side int) {
	// 0.6.6 ignored Toss's power argument and always used 2.5 m/s.
	b.v.Z = 2.5
	b.spin = Vec2{}
	if side > 0 {
		b.status = 6
	} else {
		b.status = 7
	}
}

func classicTimeToReachY(distance, velocity float64) float64 {
	return -safeLog(1-PHY*distance/velocity) / PHY
}

func classicVZ(targetHeight, spin, t, fallback float64) float64 {
	if t != 0 {
		return (PHY*targetHeight+gravity(spin)*t)/(1-math.Exp(-PHY*t)) - gravity(spin)/PHY
	}
	return fallback
}

// classicTargetToV is the 0.6.6 analytic TargetToV. It solves along Y and
// independently derives VX; it must not be replaced by 0.7's speed/direction
// timeToReachTarget solver, which assumes sidespin and exponential integration.
// vMin is accepted for source-signature parity but deliberately unused:
// official 0.6.6 TargetToV hard-codes vyMin = 0.1 despite its vMin argument.
func (b *ball) classicTargetToV(target Vec2, level, spin, vMin, vMax float64) Vec3 {
	x, y := b.x.X, b.x.Y
	targetY := target.Y
	vyMax := math.Abs(targetY-y) / hypot(target.X-x, targetY-y) * vMax
	if targetY < y {
		y = -y
		targetY = -targetY
	}
	var v Vec3
	if targetY*y >= 0 {
		v.Y = vyMax * level * .5
		t2 := classicTimeToReachY(targetY-y, v.Y)
		v.Z = classicVZ(TableHeight-b.x.Z, spin, t2, b.x.Z)
		v.X = PHY * (target.X - x) / (1 - math.Exp(-PHY*t2))
		if y != b.x.Y {
			v.Y = -v.Y
		}
		return v
	}
	vyMin := .1
	var t1, t2 float64
	for vyMax-vyMin > .001 {
		v.Y = (vyMin + vyMax) / 2
		t2 = classicTimeToReachY(targetY-y, v.Y)
		t1 = classicTimeToReachY(-y, v.Y)
		v.Z = classicVZ(TableHeight-b.x.Z, spin, t2, b.x.Z)
		z1 := -(v.Z+gravity(spin)/PHY)*math.Exp(-PHY*t1)/PHY - gravity(spin)*t1/PHY + (v.Z+gravity(spin)/PHY)/PHY
		if z1 < TableHeight+NetHeight-b.x.Z {
			vyMax = v.Y
		} else {
			vyMin = v.Y
		}
	}
	v.Y *= level
	t2 = classicTimeToReachY(targetY-y, v.Y)
	v.Z = classicVZ(TableHeight-b.x.Z, spin, t2, b.x.Z)
	if y != b.x.Y {
		v.Y = -v.Y
	}
	v.X = PHY * (target.X - x) / (1 - math.Exp(-PHY*t2))
	return v
}

// classicTargetToVS is the scalar-spin 0.6.6 two-bounce serve solver. Its
// first-bounce search, final X solution, fastest-Y preference, and Tick-sized
// height tolerance all differ from 0.7.
func (b *ball) classicTargetToVS(target Vec2, level, spin float64) Vec3 {
	x, y := b.x.X, b.x.Y
	targetY := target.Y
	if targetY < y {
		y = -y
		targetY = -targetY
	}
	var out Vec3
	for boundY := -TableLength / 2; boundY < 0; boundY += Tick {
		vyMin, vyMax := .1, 30.0
		var vy, vz, vyCurrent, vzCurrent, t1, z float64
		for vyMax-vyMin > .001 {
			vy = (vyMin + vyMax) / 2
			t2 := classicTimeToReachY(boundY-y, vy)
			vz = classicVZ(TableHeight-b.x.Z, spin, t2, b.x.Z)
			vyCurrent = vy * math.Exp(-PHY*t2)
			vzCurrent = (vz+gravity(spin)/PHY)*math.Exp(-PHY*t2) - gravity(spin)/PHY
			vyCurrent += spin * .8
			vzCurrent *= -TableE
			t1 = classicTimeToReachY(targetY-boundY, vyCurrent)
			z = -(vzCurrent+gravity(spin*.8)/PHY)*math.Exp(-PHY*t1)/PHY -
				gravity(spin*.8)/PHY*t1 + (vzCurrent+gravity(spin*.8)/PHY)/PHY
			if z > 0 {
				vyMax = vy
			} else {
				vyMin = vy
			}
		}
		if math.Abs(z) < Tick {
			t3 := classicTimeToReachY(-boundY, vyCurrent)
			z = -(vzCurrent+gravity(spin*.8)/PHY)*math.Exp(-PHY*t3)/PHY -
				gravity(spin*.8)/PHY*t3 + (vzCurrent+gravity(spin*.8)/PHY)/PHY
			if z > NetHeight+(1-level)*.1 && vy > out.Y {
				t2 := classicTimeToReachY(boundY-y, vy)
				out.X = PHY * (target.X - x) / (1 - math.Exp(-PHY*(t1+t2)))
				out.Y = vy
				out.Z = classicVZ(TableHeight-b.x.Z, spin, t2, b.x.Z)
			}
		}
	}
	if y != b.x.Y {
		out.Y = -out.Y
	}
	return out
}
