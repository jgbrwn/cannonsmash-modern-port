// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash 0.6.6: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE and NOTICE.

package sim

import "math"

func (p *player) addStatusClassic(diff int, human bool, level Level) {
	if diff == 200 {
		p.statusMax, p.status = 200, 200
		return
	}
	p.status += diff
	if p.status > p.statusMax {
		p.status = p.statusMax
	}
	if p.status < 1 {
		p.stamina += float64(p.status-1) / 10
		p.status = 1
	}
	if diff < -3 {
		if human {
			switch level {
			case LevelEasy:
				p.statusMax += diff / 4
			case LevelNormal:
				p.statusMax += diff / 3
			case LevelHard, LevelTsuborish:
				p.statusMax += diff / 2
			}
		} else {
			p.statusMax += diff / 4
		}
	}
}

func (m *Match) doSwingClassic(p *player, spin int) {
	if m.ball.status == 6 || m.ball.status == 7 || (p.swing > 10 && p.swing < 30) {
		return
	}
	if p.swing >= 30 {
		p.addStatusClassic(-(50-p.swing)*2, p.side == 1, m.cfg.Level)
	}
	p.swing, p.power = 11, 8
	tmp := m.ball.clone()
	for i := 0; i < 10; i++ {
		m.predict(&tmp)
	}
	p.forehand = spin >= 3
	p.swingDecision(&tmp, spin)
}

func (p *player) classicPenDriveSwingType(b *ball) {
	p.penDriveSwingType(b)
	if p.swingType == SwingDrive && p.forehand {
		p.spin = Vec2{Y: 1}
	}
}

func (p *player) startSwingClassic(m *Match, spin int) {
	if p.swing > 10 || p.swing != 0 {
		return
	}
	p.swing, p.power = 1, 0
	p.spin = Vec2{}
	if p.canServe(&m.ball) {
		switch spin - 1 {
		case 0:
			p.spin.Y, p.swingType = .2, SwingNormal
		case 1:
			p.spin.Y, p.swingType = -.1, SwingPoke
		case 2:
			p.swingType = SwingPoke
			if p.style == StyleShakeCut {
				p.spin.Y = -1
			} else {
				p.spin.Y = -.6
			}
		}
		p.forehand = true
		return
	}
	tmp := m.ball.clone()
	for i := 0; i < 20; i++ {
		m.predict(&tmp)
	}
	p.forehand = (p.x.X-tmp.x.X)*float64(p.side) <= 0
	p.swingDecision(&tmp, spin)
}

// calcLevelClassic ports the three distinct 0.6.6 CalcLevel implementations.
// In particular, the target-distance baseline predates 0.7, Drive and cut
// returns treat incoming spin differently, and ShakeCut has its own maxima.
func (p *player) calcLevelClassic(b *ball) (diff, level, maxVy float64) {
	if (p.x.Y-b.x.Y)*float64(p.side) < 0 {
		diff = math.Abs(p.x.Y-b.x.Y) * .1
	} else {
		diff = math.Abs(p.x.Y-b.x.Y) * .15
	}
	diff *= math.Abs(b.spin.Y) + 1
	p.swingErrorAt(b)
	targetScale := math.Abs(p.target.Y) / (TableLength / 16)
	coeff := 1.0
	baselineDivisor := 40.0
	switch p.style {
	case StylePenDrive:
		switch p.swingType {
		case SwingDrive:
			coeff = .8
		case SwingNormal, SwingSmash:
			coeff = 1
		default:
			coeff = 1.2
		}
	case StyleShakeCut:
		if p.swingType == SwingCut || p.swingType == SwingPoke {
			coeff, baselineDivisor = .5, 80
		} else {
			coeff = 1.2
		}
	}
	level = 1 - targetScale/baselineDivisor - diff*targetScale*coeff
	level *= float64(p.power)/20 + .5

	speed := hypot(b.v.X, b.v.Y)
	ownSpin, incomingSpin := math.Abs(p.spin.Y), math.Abs(b.spin.Y)
	switch p.style {
	case StylePenDrive:
		bounce := .4
		if p.forehand {
			switch p.swingType {
			case SwingDrive:
				maxVy = speed*bounce + 15 - (ownSpin+incomingSpin/2)*3
			case SwingSmash:
				maxVy = speed*bounce + 20 - (ownSpin+incomingSpin)*3
			default:
				maxVy = speed*bounce + 12 - (ownSpin+incomingSpin)*3
			}
		} else {
			maxVy = speed*bounce + p.params.maxBackhand[p.swingType] - (ownSpin+incomingSpin)*4
		}
	case StyleShakeCut:
		bounce := .4
		if p.swingType == SwingCut || p.swingType == SwingPoke {
			if p.forehand {
				maxVy = speed*bounce + 8 - (ownSpin+incomingSpin/3)*2
			} else {
				maxVy = speed*bounce + 7 - (ownSpin+incomingSpin/3)*3
			}
		} else if p.forehand {
			maximum, spinCost := 10.0, 4.0
			if p.swingType == SwingSmash {
				maximum = 15
			}
			maxVy = speed*bounce + maximum - (ownSpin+incomingSpin)*spinCost
		} else {
			maximum := 8.0
			if p.swingType == SwingSmash {
				maximum = 12
			}
			maxVy = speed*bounce + maximum - (ownSpin+incomingSpin)*5
		}
	default:
		if p.forehand {
			maxVy = speed*p.params.foreBounce + p.params.maxForehand[p.swingType] - (ownSpin+incomingSpin)*p.params.foreSpin
		} else {
			maxVy = speed*p.params.backBounce + p.params.maxBackhand[p.swingType] - (ownSpin+incomingSpin)*p.params.backSpin
		}
	}
	if level > 1 {
		level = 1
	}
	return
}

func (p *player) statusBorderClassic() int {
	nearEdge := TableWidth/2 - math.Abs(p.target.X)
	if other := TableLength/4 - math.Abs(math.Abs(p.target.Y)-TableLength/4); other < nearEdge {
		nearEdge = other
	}
	return int(50 + (TableLength/4-nearEdge)*40)
}

// addErrorClassic is the 0.6.6 status-only error cone. The disabled geometric
// cone in the C++ #if 0 block must not be mixed into this ruleset.
func (m *Match) addErrorClassic(p *player, v *Vec3) {
	radDiff := float64(200-p.status) / 200 * 3.141592 / 12
	vl := v.Len()
	xy := hypot(v.X, v.Y)
	n1 := Vec3{X: v.Y / xy * vl * math.Tan(radDiff), Y: -v.X / xy * vl * math.Tan(radDiff)}
	n2 := Vec3{X: v.X * v.Z / (vl * xy) * vl * math.Tan(radDiff), Y: v.Y * v.Z / (vl * xy) * vl * math.Tan(radDiff), Z: (v.X*v.X + v.Y*v.Y) / (vl * xy) * vl * math.Tan(radDiff)}
	var radRand float64
	if (p.x.Y-m.ball.x.Y)*float64(p.side) < 0 {
		radRand = float64(m.rng.rand(180)+180) * 3.141592 / 180
	} else {
		radRand = float64(m.rng.rand(180)) * 3.141592 / 180
	}
	v.X += n1.X*math.Cos(radRand) + n2.X*math.Sin(radRand)
	v.Y += n1.Y*math.Cos(radRand) + n2.Y*math.Sin(radRand)
	v.Z += n1.Z*math.Cos(radRand) + n2.Z*math.Sin(radRand)
}

func (m *Match) hitBallClassic(p *player) {
	if p.canServe(&m.ball) && math.Abs(p.x.X-m.ball.x.X) < .6 && math.Abs(p.x.Y-m.ball.x.Y) < .3 {
		offset := .3
		if p.style != StyleShakeCut {
			offset = float64(float32(.3))
		}
		p.addStatusClassic(-int(math.Abs(math.Abs(p.x.X-m.ball.x.X)-offset)*100), p.side == 1, m.cfg.Level)
		diff := math.Abs(p.x.Y-m.ball.x.Y) * .3
		p.swingErrorAt(&m.ball)
		level := .90 - diff*2
		if math.Abs(p.target.Y) < TableLength/16*2 {
			level = .95 - diff
		} else if math.Abs(p.target.Y) < TableLength/16*4 {
			level = .93 - diff*1.5
		}
		v := m.ball.classicTargetToVS(p.target, level, p.spin.Y)
		incoming, shotSpin := m.ball.v.Len(), m.ball.spin
		m.ball.hit(v, p.spin)
		m.event(Event{Kind: EventServe, Side: p.side, SwingType: p.swingType, Speed: m.ball.v.Len(), Incoming: incoming, Spin: shotSpin})
	} else if p.canHit(&m.ball) && math.Abs(p.x.X-m.ball.x.X) < .6 &&
		((p.forehand && (p.x.X-m.ball.x.X)*float64(p.side) < 0) ||
			(!p.forehand && (p.x.X-m.ball.x.X)*float64(p.side) > 0)) &&
		(p.x.Y-m.ball.x.Y)*float64(p.side) < .3 && (p.x.Y-m.ball.x.Y)*float64(p.side) > -.6 {
		diff, level, maxVy := p.calcLevelClassic(&m.ball)
		v := m.ball.classicTargetToV(p.target, level, p.spin.Y, .1, maxVy)
		if float64(p.status-p.statusBorderClassic())*3/2000 < math.Abs(math.Abs(p.x.X-m.ball.x.X)-.3) {
			m.addErrorClassic(p, &v)
		}
		oldV := m.ball.v
		ownCost, incomingCost := 5.0, 4.0
		if p.style == StyleShakeCut {
			ownCost, incomingCost = 3, 2
		}
		p.afterSwing = int(hypot(oldV.X*.8-v.X, oldV.Y*.8+v.Y)*(1+diff*10) + math.Abs(p.spin.Y)*ownCost + math.Abs(m.ball.spin.Y)*incomingCost)
		switch {
		case p.style == StyleShakeCut && (p.swingType == SwingPoke || p.swingType == SwingCut):
			p.addStatusClassic(-p.afterSwing, p.side == 1, m.cfg.Level)
		case p.forehand || p.swingType == SwingPoke:
			p.addStatusClassic(-p.afterSwing*2, p.side == 1, m.cfg.Level)
		default:
			p.addStatusClassic(-p.afterSwing*3, p.side == 1, m.cfg.Level)
		}
		if p.status == 1 {
			p.afterSwing *= 3
		}
		m.ball.hit(v, p.spin)
		m.event(Event{Kind: EventHit, Side: p.side, SwingType: p.swingType, Speed: m.ball.v.Len(), Incoming: oldV.Len(), Spin: p.spin})
	} else {
		p.swingError = SwingMiss
	}
	p.spin = Vec2{}
}

// movePlayerClassic retains 0.6.6's derived Move ordering: base status/reset,
// then human input or style recovery, then CPU Think and its second
// acceleration check. This ordering is observably different from 0.7.
func (m *Match) movePlayerClassic(p *player, in *Input) {
	prevV := p.v
	if p.swing > 0 {
		if p.swing > 30 && p.afterSwing > 0 {
			p.afterSwing--
		} else if m.ball.status == 6 || m.ball.status == 7 {
			// 0.6.6 Player::Move stalls every player during either player's
			// toss, not just the player who owns the serve.
			if m.ball.v.Z < 0 {
				p.swing++
			}
		} else if p.swing == 10 {
			if m.ball.status == -1 {
				p.swing = 0
			} else if (p.side > 0 && m.ball.status == 0) || (p.side < 0 && m.ball.status == 2) {
				p.swing++
			}
		} else {
			p.swing++
		}
	}
	if p.swing == 20 {
		m.hitBallClassic(p)
	}
	if p.swing == 50 {
		p.swing = 0
		p.swingType = SwingNormal
	}
	if in != nil && m.cfg.Level != LevelTsuborish {
		m.autoMove(p)
	}
	m.movePosition(p)
	if m.ball.status == 8 && m.service() == p.side {
		if p.side > 0 && p.x.Y > -TableLength/2 {
			p.x.Y = -TableLength / 2
		}
		if p.side < 0 && p.x.Y < TableLength/2 {
			p.x.Y = TableLength / 2
		}
	}
	if p.swing == 0 {
		tmp := m.ball.clone()
		for i := 0; i < 30; i++ {
			m.predict(&tmp)
			if ((tmp.status == 3 && p.side == 1) || (tmp.status == 1 && p.side == -1)) &&
				(p.x.Y-tmp.x.Y)*float64(p.side) < .3 && (p.x.Y-tmp.x.Y)*float64(p.side) > -.05 {
				p.startSwingClassic(m, 3)
				break
			}
		}
	}

	if hypot(p.v.X, p.v.Y) > 2 {
		p.addStatusClassic(-1, p.side == 1, m.cfg.Level)
	}
	if p.swing > 10 {
		p.addStatusClassic(-1, p.side == 1, m.cfg.Level)
	}
	if m.ball.status == 8 || m.ball.status == -1 {
		p.addStatusClassic(200, p.side == 1, m.cfg.Level)
	}

	if in != nil {
		m.humanInput(p, *in)
	}
	if hypot(p.v.X, p.v.Y) < p.params.walkSpeed {
		p.addStatusClassic(p.params.walkBonus, p.side == 1, m.cfg.Level)
	}
	accel := .8 - float64(m.cfg.Level)*.1
	if hypot(p.v.X-prevV.X, p.v.Y-prevV.Y) > accel {
		p.addStatusClassic(-1, p.side == 1, m.cfg.Level)
	}
	if in == nil {
		p.cpu.think(m, p)
		if hypot(p.v.X-prevV.X, p.v.Y-prevV.Y) > accel {
			p.addStatusClassic(-1, p.side == 1, m.cfg.Level)
		}
	}
}
