package sim

import "math"

// swingType is csmash/Player.h::swingType. Values are copied from Player::Init.
type swingType struct {
	toss, backswing, hitStart, hitEnd, swingEnd, swingLength int
	hitX, hitY, tossV                                        float64
}

var swingTable = map[int]swingType{
	SwingNormal: {-1, 10, 20, 20, 30, 50, .3, 0, 0},
	SwingPoke:   {-1, 10, 20, 20, 30, 50, .3, 0, 0},
	SwingSmash:  {-1, 10, 20, 20, 30, 50, .3, 0, 0},
	SwingDrive:  {-1, 10, 20, 20, 30, 50, .3, 0, 0},
	SwingCut:    {-1, 10, 20, 20, 30, 50, .3, 0, 0},
	SwingBlock:  {-1, 10, 20, 20, 30, 50, .3, 0, 0},
	ServeNormal: {1, 10, 20, 20, 30, 50, .3, 0, 2.5},
	ServePoke:   {20, 85, 100, 100, 115, 200, 0, 0, 4},
	ServeSide1:  {20, 60, 80, 80, 95, 150, 0, 0, 3.2},
	ServeSide2:  {20, 80, 100, 100, 120, 200, 0, 0, 4},
}

var serveParam = map[int][6]float64{
	ServeNormal: {0, 0, 0, .1, 0, .2},
	ServePoke:   {0, 0, 0, -.3, 0, -.6},
	ServeSide1:  {-.6, .2, -.8, 0, -.6, -.2},
	ServeSide2:  {.6, .2, .8, 0, .6, -.2},
}

var accelLimit = [...]float64{.8, .7, .6, .5}
var maxForehandSpeed = [...]float64{15, 15, 25, 15, 15, 15}
var maxBackhandSpeed = [...]float64{12, 12, 18, 12, 12, 12}
var diffCoeff = [...]float64{1, 1, 1, 1, 1, 1}

type player struct {
	side                   int
	x, v                   Vec3
	status, statusMax      int
	swing, swingType       int
	forehand               bool
	afterSwing, swingError int
	target                 Vec2
	power                  int
	spin                   Vec2
	stamina                float64
	cpu                    *cpuController
}

func newPlayer(side int) *player {
	p := &player{side: side, x: Vec3{Y: -TableLength/2 - .2, Z: 1.4},
		target: Vec2{Y: TableLength / 16 * 5}, status: 200, statusMax: 200,
		swingType: SwingNormal, swingError: SwingPerfect, stamina: 80}
	if side < 0 {
		p.x.Y = -p.x.Y
		p.target.Y = -p.target.Y
	}
	return p
}
func (p *player) table() swingType { return swingTable[p.swingType] }
func (p *player) canHit(b *ball) bool {
	return (b.status == 3 && p.side == 1) || (b.status == 1 && p.side == -1)
}
func (p *player) canServe(b *ball) bool {
	return (b.status == 6 && p.side == 1) || (b.status == 7 && p.side == -1)
}

func (p *player) addStatus(diff int, human bool, level Level) {
	p.status += diff
	if p.status > p.statusMax {
		p.status = p.statusMax
	}
	if p.status < 1 {
		p.stamina += float64(p.status-1) / 10
		p.status = 1
	}
	// C++ integer division truncates toward zero; Go integer division agrees.
	if human {
		switch level {
		case LevelEasy:
			p.statusMax += diff / 5
		case LevelNormal:
			p.statusMax += diff / 4
		case LevelHard, LevelTsuborish:
			p.statusMax += diff / 3
		}
	} else {
		switch level {
		case LevelEasy:
			p.statusMax += diff / 3
		case LevelNormal:
			p.statusMax += diff / 4
		case LevelHard, LevelTsuborish:
			p.statusMax += diff / 5
		}
	}
}
func (p *player) resetStatus() { p.statusMax, p.status = 200, 200 }

// swingDecision is PenAttack::SwingType.
func (p *player) swingDecision(b *ball, spin int) {
	p.spin.X = 0
	if p.canHit(b) {
		if math.Abs(b.x.X) < TableWidth/2 && math.Abs(b.x.Y) < TableLength/2 &&
			(b.x.Z-TableHeight-NetHeight)/math.Abs(b.x.Y) < NetHeight/(TableLength/2)*.5 {
			if b.spin.Y < 0 {
				p.swingType, p.spin.Y = SwingPoke, -.8
			} else {
				p.swingType, p.spin.Y = SwingNormal, .4
			}
		} else if b.x.Z < TableHeight+NetHeight {
			if p.forehand {
				p.swingType, p.spin.Y = SwingDrive, .8
			} else if b.spin.Y < 0 {
				p.swingType, p.spin.Y = SwingPoke, -.8
			} else {
				p.swingType, p.spin.Y = SwingNormal, .4
			}
		} else if math.Abs(b.x.Y) < TableLength/2+1 && b.x.Z > TableHeight+NetHeight {
			p.swingType, p.spin.Y = SwingSmash, .2
		} else {
			p.swingType, p.spin.Y = SwingNormal, .4
		}
	} else {
		p.swingType, p.spin.Y = SwingNormal, .4
	}
}

func (p *player) swingErrorAt(b *ball) {
	diff := math.Abs(p.x.Y - b.x.Y)
	if (p.x.Y-b.x.Y)*float64(p.side) < 0 {
		diff /= 2
	}
	switch {
	case diff < .03:
		p.swingError = SwingPerfect
	case diff < .1:
		p.swingError = SwingGreat
	case diff < .2:
		p.swingError = SwingGood
	default:
		p.swingError = SwingBoo
	}
}

func (p *player) calcLevel(b *ball) (diff, level, maxVy float64) {
	if p.forehand {
		diff = math.Abs(p.x.Y-b.x.Y) * .15
	} else {
		diff = math.Abs(p.x.Y-b.x.Y) * .1
	}
	diff *= math.Abs(b.spin.Y) + 1
	p.swingErrorAt(b)
	level = 1 - math.Abs(p.target.Y)/(TableLength/16)*diff*diffCoeff[p.swingType]
	level *= float64(p.power)/20 + .5
	if p.forehand {
		maxVy = hypot(b.v.X, b.v.Y)*.6 + maxForehandSpeed[p.swingType] - (math.Abs(p.spin.Y)+math.Abs(b.spin.Y))*3
	} else {
		maxVy = hypot(b.v.X, b.v.Y)*.6 + maxBackhandSpeed[p.swingType] - (math.Abs(p.spin.Y)+math.Abs(b.spin.Y))*4
	}
	if level > 1 {
		level = 1
	}
	return
}

// doSwing is Player::Swing (spin 1/2 means backhand, 3 means forehand).
func (m *Match) doSwing(p *player, spin int) {
	if m.ball.status == 6 || m.ball.status == 7 {
		return
	}
	if p.swing > p.table().backswing && p.swing < p.table().swingEnd {
		return
	}
	if p.swing >= p.table().swingEnd {
		p.addStatus(-(p.table().swingLength-p.swing)*2, p.side == 1, m.cfg.Level)
	}
	p.swing = p.table().backswing + 1
	p.power = 8
	tmp := m.ball.clone()
	for i := 0; i < 10; i++ {
		m.predict(&tmp)
	}
	p.forehand = spin >= 3
	p.swingDecision(&tmp, spin)
}

func (m *Match) startSwing(p *player, spin int) {
	if p.swing > p.table().backswing {
		return
	}
	if p.swing == 0 {
		p.swing, p.power = 1, 0
		tmp := m.ball.clone()
		for i := 0; i < 20; i++ {
			m.predict(&tmp)
		}
		p.forehand = (p.x.X-tmp.x.X)*float64(p.side) <= 0
		p.swingDecision(&tmp, spin)
	}
}

func (m *Match) startServe(p *player, spin int) {
	if p.swing > p.table().backswing {
		return
	}
	if p.swing == 0 {
		p.swing, p.power = 1, 0
		if param, ok := serveParam[p.swingType]; ok {
			// HumanController supplies spin 1, 2 or 3.
			p.spin.X = param[(spin-1)*2]
			p.spin.Y = param[(spin-1)*2+1]
		}
		p.forehand = true
	}
}

// addError is Player::AddError; only the libc RNG itself is abstracted.
func (m *Match) addError(p *player, v *Vec3) {
	xDiff := (math.Abs(p.x.X-m.ball.x.X) - .3) / .3
	yDiff := (p.x.Y - m.ball.x.Y) / .3
	radDiff := hypot(xDiff*(1+math.Abs(m.ball.spin.X)), yDiff*(1+math.Abs(m.ball.spin.Y)))
	radDiff *= float64(200-p.status) / 200 * 3.141592 / 12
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

func (m *Match) hitBall(p *player) {
	if p.canServe(&m.ball) && math.Abs(p.x.X-m.ball.x.X) < .6 && math.Abs(p.x.Y-m.ball.x.Y) < .3 {
		p.addStatus(-int(math.Abs(math.Abs(p.x.X-m.ball.x.X)-float64(float32(.3)))*100), p.side == 1, m.cfg.Level)
		diff := math.Abs(p.x.Y-m.ball.x.Y) * .3
		p.swingErrorAt(&m.ball)
		var level float64
		if math.Abs(p.target.Y) < TableLength/16*2 {
			level = .95 - diff
		} else if math.Abs(p.target.Y) < TableLength/16*4 {
			level = .93 - diff*1.5
		} else {
			level = .90 - diff*2
		}
		v := m.ball.targetToVS(p.target, level, p.spin)
		m.ball.hit(v, p.spin)
		m.event(Event{Kind: EventServe, Side: p.side})
	} else if p.canHit(&m.ball) && math.Abs(p.x.X-m.ball.x.X) < .6 &&
		((p.forehand && (p.x.X-m.ball.x.X)*float64(p.side) < 0) ||
			(!p.forehand && (p.x.X-m.ball.x.X)*float64(p.side) > 0)) &&
		(p.x.Y-m.ball.x.Y)*float64(p.side) < .3 && (p.x.Y-m.ball.x.Y)*float64(p.side) > -.6 {
		diff, level, maxVy := p.calcLevel(&m.ball)
		v := m.ball.targetToV(p.target, level, p.spin, .1, maxVy)
		m.addError(p, &v)
		oldV := m.ball.v
		p.afterSwing = int(hypot(oldV.X*.8-v.X, oldV.Y*.8+v.Y)*(1+diff*10) + p.spin.Len()*5 + math.Abs(m.ball.spin.Y)*4)
		if p.forehand || p.swingType == SwingPoke {
			p.addStatus(-p.afterSwing*2, p.side == 1, m.cfg.Level)
		} else {
			p.addStatus(-p.afterSwing*3, p.side == 1, m.cfg.Level)
		}
		if p.status == 1 {
			p.afterSwing *= 3
		}
		m.ball.hit(v, p.spin)
		m.event(Event{Kind: EventHit, Side: p.side})
	} else {
		p.swingError = SwingMiss
	}
	p.spin = Vec2{}
}

// autoMove is the original human positioning assist (Player::AutoMove).
func (m *Match) autoMove(p *player) {
	if p.swing > p.table().backswing && p.swing < p.table().hitStart {
		tmp := m.ball.clone()
		for i := 0; i < p.table().hitStart-p.swing; i++ {
			m.predict(&tmp)
		}
		if (tmp.status == 3 && p.side == 1) || (tmp.status == 1 && p.side == -1) {
			hitpointX := p.x.X - .3*float64(p.side)
			if p.forehand {
				hitpointX = p.x.X + .3*float64(p.side)
			}
			n := p.table().hitStart - p.swing
			xdiff := tmp.x.X - (hitpointX + p.v.X*float64(n)*Tick)
			ydiff := tmp.x.Y - (p.x.Y + p.v.Y*float64(n)*Tick)
			vxdiff := xdiff / Tick / float64(n)
			vxdiff = math.Max(-2, math.Min(2, vxdiff)) / float64(m.cfg.Level+1)
			p.v.X += vxdiff
			if math.Abs(ydiff) > .3 {
				vydiff := math.Max(-2, math.Min(2, ydiff/Tick/float64(n))) / float64(m.cfg.Level+1)
				p.v.Y += vydiff
			}
		}
	}
}

// movePlayer is Player::Move in SoloPlay mode, excluding camera and view work.
func (m *Match) movePlayer(p *player, in *Input) {
	prevV := p.v
	if p.swing > 0 {
		if p.swing > p.table().swingEnd && p.afterSwing > 0 {
			p.afterSwing--
		} else if p.canServe(&m.ball) {
			if m.ball.v.Z < 0 {
				p.swing++
			}
		} else if p.swing == p.table().backswing {
			if m.ball.status == -1 {
				p.swing = 0
			} else if (p.side > 0 && m.ball.status == 0) || (p.side < 0 && m.ball.status == 2) {
				p.swing++
			}
		} else {
			p.swing++
		}
	}
	if p.swing >= p.table().hitStart && p.swing <= p.table().hitEnd {
		m.hitBall(p)
	}
	if p.swing == p.table().swingLength {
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
		if p.swingType < ServeMin {
			p.swingType = ServeMin
		}
	}
	if p.swing == 0 {
		tmp := m.ball.clone()
		for i := 0; i < 30; i++ {
			m.predict(&tmp)
			if ((tmp.status == 3 && p.side == 1) || (tmp.status == 1 && p.side == -1)) &&
				(p.x.Y-tmp.x.Y)*float64(p.side) < .3 && (p.x.Y-tmp.x.Y)*float64(p.side) > -.05 {
				m.startSwing(p, 3)
				break
			}
		}
	}
	if in != nil {
		m.humanInput(p, *in)
	} else {
		p.cpu.think(m, p)
		dv := Vec3{X: p.v.X - prevV.X, Y: p.v.Y - prevV.Y, Z: p.v.Z - prevV.Z}
		if dv.Len() > .8-float64(m.cfg.Level)*.1 {
			p.addStatus(-1, false, m.cfg.Level)
		}
	}

	if p.v.Len() > 2 {
		p.addStatus(-1, p.side == 1, m.cfg.Level)
	}
	if p.swing > p.table().backswing {
		p.addStatus(-1, p.side == 1, m.cfg.Level)
	}
	if p.v.Len() < 1 {
		p.addStatus(1, p.side == 1, m.cfg.Level)
	}
	if (Vec3{X: p.v.X - prevV.X, Y: p.v.Y - prevV.Y, Z: p.v.Z - prevV.Z}).Len() > accelLimit[m.cfg.Level] {
		p.addStatus(-1, p.side == 1, m.cfg.Level)
	}
	if m.ball.status == 8 || m.ball.status == -1 {
		p.resetStatus()
	}
}

func (m *Match) movePosition(p *player) {
	xNext := Vec3{X: p.x.X + p.v.X*Tick, Y: p.x.Y + p.v.Y*Tick, Z: p.x.Z + p.v.Z*Tick}
	if xNext.X < -AreaXSize/2 {
		p.x.X = -AreaXSize / 2
		p.v.X = 0
	} else if xNext.X > AreaXSize/2 {
		p.x.X = AreaXSize / 2
		p.v.X = 0
	} else if p.x.X <= -TableWidth/2 && xNext.X >= -TableWidth/2 && p.x.Y > -TableLength/2+.5 && p.x.Y < TableLength/2-.5 {
		p.x.X = -TableWidth / 2
		p.v.X = 0
	} else if p.x.X >= TableWidth/2 && xNext.X <= TableWidth/2 && p.x.Y > -TableLength/2+.5 && p.x.Y < TableLength/2-.5 {
		p.x.X = TableWidth / 2
		p.v.X = 0
	} else {
		p.x.X = xNext.X
	}
	if xNext.Y < -AreaYSize/2 {
		p.x.Y = -AreaYSize / 2
		p.v.Y = 0
	} else if xNext.Y > AreaYSize/2 {
		p.x.Y = AreaYSize / 2
		p.v.Y = 0
	} else if p.x.Y <= -TableLength/2+.5 && xNext.Y >= -TableLength/2+.5 && p.x.X > -TableWidth/2 && p.x.X < TableWidth/2 {
		p.x.Y = -TableLength/2 + .5
		p.v.Y = 0
	} else if p.x.Y >= TableLength/2-.5 && xNext.Y <= TableLength/2-.5 && p.x.X > -TableWidth/2 && p.x.X < TableWidth/2 {
		p.x.Y = TableLength/2 - .5
		p.v.Y = 0
	} else {
		p.x.Y = xNext.Y
	}
}
