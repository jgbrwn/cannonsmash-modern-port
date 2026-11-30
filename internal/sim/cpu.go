package sim

import "math"

// cpuController is ComController + ComPenAttackController, including the
// original acceleration increments, target timing and LEVELMARGIN wait rule.
type cpuController struct {
	prevBallStatus int
	hitX           Vec2
}

func newCPU() *cpuController {
	return &cpuController{hitX: Vec2{Y: -TableLength / 3}}
}

func (c *cpuController) isOpponentHit(b *ball, side int) bool {
	return (b.status == 3 && side == 1) || (b.status == 2 && side == 1) ||
		(b.status == 0 && side == -1) || (b.status == 1 && side == -1) ||
		(b.status == 4 && side == -1) || (b.status == 5 && side == 1)
}

func (m *Match) getBallTop(p *player) (float64, Vec2) {
	max := -1.0
	maxX := Vec2{}
	tmp := m.ball.clone()
	for tmp.status != -1 {
		if (tmp.status == 3 && p.side == 1) || (tmp.status == 1 && p.side == -1) {
			if tmp.x.Z > max && math.Abs(tmp.x.Y) < TableLength/2+1 && math.Abs(tmp.x.Y) > TableLength/2-.5 {
				maxX = Vec2{tmp.x.X, tmp.x.Y}
				max = tmp.x.Z
			}
		}
		m.predict(&tmp)
	}
	return max, maxX
}

func (m *Match) hitArea(c *cpuController, p *player) {
	if c.isOpponentHit(&m.ball, p.side) {
		max, maxX := m.getBallTop(p)
		if max > 0 {
			c.hitX = maxX
		}
	} else if m.ball.status == 8 {
		if m.service() == p.side {
			if m.rng.rand(2) != 0 {
				c.hitX.X = p.target.X
			} else {
				c.hitX.X = -p.target.X
			}
		} else {
			c.hitX.X = 0
		}
		c.hitX.Y = -(TableLength/2 + .2) * float64(p.side)
	} else if m.ball.status < 6 {
		c.hitX = Vec2{Y: -(TableLength/2 + .5) * float64(p.side)}
	}
}

func (m *Match) setTargetX(p, opponent *player) {
	var width float64
	switch m.cfg.Level {
	case LevelEasy:
		width = TableWidth / 4
	case LevelNormal:
		width = TableWidth / 2
	case LevelHard, LevelTsuborish:
		width = TableWidth
	default:
		return
	}
	target := p.target
	// Both supported players are PenAttack, so this is the non-PenDrive RAND(8) branch.
	switch m.rng.rand(8) {
	case 0:
		target.X = -width * 7 / 16
	case 1:
		target.X = -width * 5 / 16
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

func (c *cpuController) think(m *Match, p *player) {
	if c.prevBallStatus != m.ball.status && m.ball.status >= 0 {
		m.hitArea(c, p)
		c.prevBallStatus = m.ball.status
	}
	var hitT float64
	if m.ball.v.Y != 0 {
		hitT = (c.hitX.Y-m.ball.x.Y)/m.ball.v.Y - Tick
	} else {
		hitT = -1
	}
	var mx float64
	if m.ball.status == 8 || math.Abs(c.hitX.X-(p.x.X+float64(p.side)*.3)) < math.Abs(c.hitX.X-(p.x.X-float64(p.side)*.3)) {
		mx = p.x.X + float64(p.side)*.3
	} else {
		mx = p.x.X - float64(p.side)*.3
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
		m.setTargetX(p, m.human)
	}
	if (m.ball.status == 0 && p.side == -1) || (m.ball.status == 1 && p.side == -1) ||
		(m.ball.status == 2 && p.side == 1) || (m.ball.status == 3 && p.side == 1) ||
		(m.ball.status == 4 && p.side == -1) || (m.ball.status == 5 && p.side == 1) {
		v.X = math.Max(-5, math.Min(5, v.X))
		v.Y = math.Max(-5, math.Min(5, v.Y))
	} else if v.Len() >= 1 {
		v = v.Scale(1 / v.Len())
	}
	p.v = v

	if m.ball.status == 8 && m.service() == p.side && math.Abs(p.v.X) < .2 && math.Abs(p.v.Y) < .2 &&
		math.Abs(p.x.X+float64(p.side)*.3-c.hitX.X) < .1 && math.Abs(p.x.Y-c.hitX.Y) < .1 && p.swing == 0 {
		m.ball.toss(p.side, 2)
		m.startServe(p, 3)
		p.target.Y = TableLength / 6 * float64(p.side)
		return
	}
	if math.Abs(m.ball.x.Y+m.ball.v.Y*.1-c.hitX.Y) < .2 {
		tmp := m.ball.clone()
		for i := 0; i < 9; i++ {
			m.predict(&tmp)
		}
		tmpX := Vec2{p.x.X + p.v.X*.08, p.x.Y + p.v.Y*.08}
		if p.canHit(&tmp) && (tmpX.Y-tmp.x.Y)*float64(p.side) < .3 && (tmpX.Y-tmp.x.Y)*float64(p.side) > -.6 && p.swing <= 10 {
			tmpBallX := tmp.x
			m.predict(&tmp)
			levelMargin := .30 / (float64(m.cfg.Level*m.cfg.Level)*2 + 1)
			if math.Abs(tmpX.Y+p.v.Y*.01-tmp.x.Y) < math.Abs(tmpX.Y-tmpBallX.Y) && math.Abs(tmpX.Y-tmpBallX.Y) > levelMargin {
				return
			}
			c.hitX = Vec2{tmpBallX.X, tmpBallX.Y}
			target := p.target
			if (tmpBallX.Z-TableHeight)/math.Abs(tmpBallX.Y-target.Y) < 0 {
				target.Y = TableLength / 4 * float64(p.side)
			} else if (tmpBallX.Z-TableHeight)/math.Abs(tmpBallX.Y-target.Y) < .1 {
				target.Y = TableLength / 3 * float64(p.side)
			} else {
				target.Y = TableLength / 16 * 6 * float64(p.side)
			}
			p.target = target
			if (p.x.X-tmpBallX.X)*float64(p.side) < 0 {
				m.doSwing(p, 3)
			} else {
				m.doSwing(p, 1)
			}
		}
	}
}
