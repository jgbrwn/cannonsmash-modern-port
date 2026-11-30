// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

import "math"

// cpuController is ComController plus the selected Com*Controller. The style
// dispatch mirrors Player::Create; its fields retain the base constructor.
type cpuController struct {
	prevBallStatus int
	hitX           Vec2
	style          Style
	homeY          float64 // negative; multiplied by side in Hitarea.
}

func newCPU(styles ...Style) *cpuController {
	style := StylePenAttack
	if len(styles) != 0 {
		style = styles[0]
	}
	homeY := -(TableLength/2 + .5)
	if style != StylePenAttack {
		// Both PenDrive and ShakeCut constructors set HOMEPOSITIONY to this.
		homeY = -(TableLength/2 + 1)
	}
	return &cpuController{hitX: Vec2{Y: -TableLength / 3}, style: style, homeY: homeY}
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
	if c.style == StyleShakeCut {
		m.shakeCutHitArea(c, p)
		return
	}
	// ComController::Hitarea, inherited unchanged by ComPenDriveController.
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
		c.hitX = Vec2{Y: c.homeY * float64(p.side)}
	}
}

// shakeCutHitArea is ComShakeCutController::Hitarea, including its unusual
// max-height selection: every new height updates max, but bestX/bestY only
// update while the ball is still over the table. A descending outside-table
// point can subsequently replace them. Sentinels prevent an invalid update.
func (m *Match) shakeCutHitArea(c *cpuController, p *player) {
	if c.isOpponentHit(&m.ball, p.side) {
		max := -1.0
		bestX, bestY := AreaXSize, AreaYSize
		tmp := m.ball.clone()
		for tmp.status != -1 {
			if (tmp.status == 3 && p.side == 1) || (tmp.status == 1 && p.side == -1) {
				if tmp.x.Z > max {
					max = tmp.x.Z
					if tmp.x.Y < TableLength/2 {
						bestX, bestY = tmp.x.X, tmp.x.Y
					}
				}
				if tmp.v.Z < 0 && tmp.x.Y > TableLength/2 && tmp.x.Z > TableHeight {
					bestX, bestY = tmp.x.X, tmp.x.Y
				}
			}
			m.predict(&tmp)
		}
		if bestX != AreaXSize && bestY != AreaYSize {
			c.hitX = Vec2{X: bestX, Y: bestY}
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
		c.hitX = Vec2{Y: c.homeY * float64(p.side)}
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
	// All three Com*Controller::SetTargetX implementations key this branch off
	// the OPPONENT's class. Preserve the PenDrive RAND(4) distribution and the
	// original negative sign at case 1 of the otherwise shared RAND(8) branch.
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
	if m.cfg.Ruleset == RulesetClassic066 {
		c.thinkClassic(m, p)
		return
	}
	switch c.style {
	case StylePenDrive:
		c.thinkPenDrive(m, p)
	case StyleShakeCut:
		c.thinkShakeCut(m, p)
	default:
		c.thinkPenAttack(m, p)
	}
}

// thinkPenAttack is an unchanged extraction of ComPenAttackController::Think.
func (c *cpuController) thinkPenAttack(m *Match, p *player) {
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

// thinkPenDrive is ComPenDriveController.cpp::Think. Unlike PenAttack it always
// aims from the forehand-side mx and uses a 1.5 rather than 1.0 idle speed cap.
func (c *cpuController) thinkPenDrive(m *Match, p *player) {
	c.updateVelocity(m, p, true, false, 1.5, 1.5)
	if c.tossAndServe(m, p) {
		return
	}
	c.planReturn(m, p)
}

// thinkShakeCut is ComShakeCutController.cpp::Think. Its extra _hitX side test
// and 1.99 scaling at the 2.0 threshold are intentional original quirks.
func (c *cpuController) thinkShakeCut(m *Match, p *player) {
	c.updateVelocity(m, p, false, true, 2, 1.99)
	if c.tossAndServe(m, p) {
		return
	}
	c.planReturn(m, p)
}

// updateVelocity is the common prefix of all three Com* Think methods. The
// boolean switches select only source-present differences; PenAttack passes
// neither through this helper so its established operation order stays intact.
func (c *cpuController) updateVelocity(m *Match, p *player, penDrive, shakeCut bool, idleThreshold, idleScale float64) {
	if c.prevBallStatus != m.ball.status && m.ball.status >= 0 {
		m.hitArea(c, p)
		c.prevBallStatus = m.ball.status
	}
	hitT := -1.0
	if m.ball.v.Y != 0 {
		hitT = (c.hitX.Y-m.ball.x.Y)/m.ball.v.Y - Tick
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
		m.setTargetX(p, m.opponent(p))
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

func (m *Match) opponent(p *player) *player {
	if p == m.human {
		return m.cpu
	}
	return m.human
}

// tossAndServe is the common original CPU toss condition. SoloPlay always has
// IsPlaying true, so no non-playing-side special case is needed.
func (c *cpuController) tossAndServe(m *Match, p *player) bool {
	if m.ball.status == 8 && m.service() == p.side && math.Abs(p.v.X) < .2 && math.Abs(p.v.Y) < .2 &&
		math.Abs(p.x.X+float64(p.side)*.3-c.hitX.X) < .1 && math.Abs(p.x.Y-c.hitX.Y) < .1 && p.swing == 0 {
		if m.cfg.Ruleset == RulesetClassic066 {
			m.ball.tossClassic(p.side)
		} else {
			m.ball.toss(p.side, 2)
		}
		m.startServe(p, 3)
		p.target.Y = TableLength / 6 * float64(p.side)
		return true
	}
	return false
}

// planReturn is the identical prediction/wait/target/swing suffix in
// ComPenDriveController::Think and ComShakeCutController::Think.
func (c *cpuController) planReturn(m *Match, p *player) {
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
