// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash 0.6.6: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE and NOTICE.

package sim

import "math"

// thinkClassic uses the 0.6.6 ComPlayer prediction plus the small, verified
// differences in comPenAttack.cpp, comPenDrive.cpp and comShakeCut.cpp.
func (c *cpuController) thinkClassic(m *Match, p *player) {
	if c.style == StylePenDrive {
		c.updateVelocityClassic(m, p, true, false, 1.5, 1.5)
	} else if c.style == StyleShakeCut {
		c.updateVelocityClassic(m, p, false, true, 2, 1.99)
	} else {
		c.updateVelocityClassic(m, p, false, false, 1, 1)
	}
	if c.tossAndServeClassic(m, p) {
		return
	}
	c.planReturnClassic(m, p)
}

func (c *cpuController) updateVelocityClassic(m *Match, p *player, penDrive, shakeCut bool, idleThreshold, idleScale float64) {
	if c.prevBallStatus != m.ball.status && m.ball.status >= 0 {
		m.hitArea(c, p)
		c.prevBallStatus = m.ball.status
	}
	hitT := -1.0
	if m.ball.v.Y != 0 {
		hitT = (c.hitX.Y - m.ball.x.Y) / m.ball.v.Y
		if !penDrive {
			hitT -= Tick
		}
	}
	mx := p.x.X + float64(p.side)*.3
	if !penDrive {
		if !(m.ball.status == 8 || (shakeCut && c.hitX.X*float64(p.side) > 0) ||
			math.Abs(c.hitX.X-(p.x.X+float64(p.side)*.3)) < math.Abs(c.hitX.X-(p.x.X-float64(p.side)*.3))) {
			mx = p.x.X - float64(p.side)*.3
		}
	}
	v := p.v
	if !(p.swing > 10 && p.swing <= 20) {
		if hitT > 0 {
			vx := (c.hitX.X - mx) / hitT
			if vx > v.X+.1 {
				v.X += .1
			} else if vx < v.X-.1 {
				v.X -= .1
			} else {
				v.X = vx
			}
		} else if v.X*math.Abs(v.X*.1)/2 < c.hitX.X-mx {
			v.X += .1
		} else {
			v.X -= .1
		}
	}
	if !(p.swing > 10 && p.swing <= 20) {
		if hitT > 0 {
			vy := (c.hitX.Y - p.x.Y) / hitT
			if vy > v.Y+.1 {
				v.Y += .1
			} else if vy < v.Y-.1 {
				v.Y -= .1
			} else {
				v.Y = vy
			}
		} else if v.Y*math.Abs(v.Y*.1)/2 < c.hitX.Y-p.x.Y {
			v.Y += .1
		} else {
			v.Y -= .1
		}
	}
	if p.swing == 19 {
		m.setTargetXClassic(p, m.opponent(p))
	}
	if (m.ball.status == 0 && p.side == -1) || (m.ball.status == 1 && p.side == -1) ||
		(m.ball.status == 2 && p.side == 1) || (m.ball.status == 3 && p.side == 1) ||
		(m.ball.status == 4 && p.side == -1) || (m.ball.status == 5 && p.side == 1) {
		v.X = math.Max(-5, math.Min(5, v.X))
		v.Y = math.Max(-5, math.Min(5, v.Y))
	} else if v.Len() >= idleThreshold {
		v = v.Scale(idleScale / v.Len())
	}
	p.v = v
}

func (m *Match) setTargetXClassic(p, opponent *player) {
	width := TableWidth
	switch m.cfg.Level {
	case LevelEasy:
		width = TableWidth / 4
	case LevelNormal:
		width = TableWidth / 2
	}
	target := p.target
	if opponent.style == StylePenDrive {
		switch m.rng.rand(4) {
		case 0:
			target.X = -width * 7 / 16
		case 1:
			target.X = -width * 5 / 16
		case 2:
			target.X = -width * 3 / 16
		case 3:
			target.X = -width * 1 / 16
		}
	} else {
		switch m.rng.rand(8) {
		case 0:
			target.X = -width * 7 / 16
		case 1:
			if p.style == StylePenAttack {
				target.X = -width * 5 / 16
			} else {
				target.X = width * 5 / 16
			}
		case 2:
			target.X = -width * 3 / 16
		case 3:
			target.X = -width * 1 / 16
		case 4:
			target.X = width * 1 / 16
		case 5:
			target.X = width * 3 / 16
		case 6:
			target.X = width * 5 / 16
		case 7:
			target.X = width * 7 / 16
		}
	}
	if m.cfg.Level == LevelTsuborish {
		if opponent.x.X+opponent.v.X*.5 < 0 {
			target.X = width * 7 / 16
		} else {
			target.X = -width * 7 / 16
		}
		if m.rng.rand(4) == 0 {
			target.X = -target.X
		}
	}
	if p.v.X > 1.5 {
		target.X += TableWidth / 2
	} else if p.v.X > .5 {
		target.X += TableWidth / 4
	} else if p.v.X < -1.5 {
		target.X -= TableWidth / 2
	} else if p.v.X < -.5 {
		target.X -= TableWidth / 4
	}
	if target.X > TableWidth/2 {
		target.X = TableWidth * 7 / 16
	}
	if target.X < -TableWidth/2 {
		target.X = -TableWidth * 7 / 16
	}
	p.target = target
}

func (c *cpuController) tossAndServeClassic(m *Match, p *player) bool {
	if m.ball.status == 8 && m.service() == p.side && math.Abs(p.v.X) < .1 && math.Abs(p.v.Y) < .1 &&
		math.Abs(p.x.X+float64(p.side)*.3-c.hitX.X) < .1 && math.Abs(p.x.Y-c.hitX.Y) < .1 && p.swing == 0 {
		m.ball.tossClassic(p.side)
		p.startSwingClassic(m, 3)
		p.target.Y = TableLength / 6 * float64(p.side)
		return true
	}
	return false
}

func (c *cpuController) planReturnClassic(m *Match, p *player) {
	if math.Abs(m.ball.x.Y+m.ball.v.Y*.1-c.hitX.Y) >= .2 {
		return
	}
	tmp := m.ball.clone()
	for i := 0; i < 9; i++ {
		m.predict(&tmp)
	}
	tmpX := Vec2{p.x.X + p.v.X*.08, p.x.Y + p.v.Y*.08}
	if !p.canHit(&tmp) || (tmpX.Y-tmp.x.Y)*float64(p.side) >= .3 ||
		(tmpX.Y-tmp.x.Y)*float64(p.side) <= -.6 || p.swing > 10 {
		return
	}
	tmpBallX := tmp.x
	m.predict(&tmp)
	levelMargin := .30 / (float64(m.cfg.Level*m.cfg.Level)*2 + 1)
	if math.Abs(tmpX.Y+p.v.Y*.01-tmp.x.Y) < math.Abs(tmpX.Y-tmpBallX.Y) && math.Abs(tmpX.Y-tmpBallX.Y) > levelMargin {
		return
	}
	c.hitX = Vec2{tmpBallX.X, tmpBallX.Y}
	target := p.target
	denominator := tmpBallX.Y - target.Y
	if c.style == StyleShakeCut {
		denominator = p.x.Y - target.Y
	}
	if (tmpBallX.Z-TableHeight)/math.Abs(denominator) < 0 {
		target.Y = TableLength / 4 * float64(p.side)
	} else if (tmpBallX.Z-TableHeight)/math.Abs(denominator) < .1 {
		target.Y = TableLength / 3 * float64(p.side)
	} else {
		target.Y = TableLength / 16 * 6 * float64(p.side)
	}
	p.target = target
	if (p.x.X-tmpBallX.X)*float64(p.side) < 0 {
		m.doSwingClassic(p, 3)
	} else {
		m.doSwingClassic(p, 1)
	}
	p.power = 7 + int(m.cfg.Level)
}
