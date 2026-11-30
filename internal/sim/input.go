// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

// moveTarget is HumanController::MoveTarget. Only the held key for this tick
// is needed; target positions persist between ticks exactly as in the original.
func moveTarget(p *player, key rune) {
	switch key {
	case '1', 'q', 'a', 'z', '2', 'w', 's', 'x', '3':
		p.target.X = -TableWidth / 2 * .9 * float64(p.side)
	case 'e':
		p.target.X = -TableWidth / 2 * .75 * float64(p.side)
	case 'd':
		p.target.X = -TableWidth / 2 * .6 * float64(p.side)
	case '4', 'c':
		p.target.X = -TableWidth / 2 * .45 * float64(p.side)
	case 'r':
		p.target.X = -TableWidth / 2 * .3 * float64(p.side)
	case 'f':
		p.target.X = -TableWidth / 2 * .15 * float64(p.side)
	case '5', 'v':
		p.target.X = 0
	case 't':
		p.target.X = TableWidth / 2 * .15 * float64(p.side)
	case 'g':
		p.target.X = TableWidth / 2 * .3 * float64(p.side)
	case '6', 'b':
		p.target.X = TableWidth / 2 * .45 * float64(p.side)
	case 'y':
		p.target.X = TableWidth / 2 * .6 * float64(p.side)
	case 'h':
		p.target.X = TableWidth / 2 * .75 * float64(p.side)
	case '7', 'n', 'u', 'j', '8', 'm', 'i', 'k', '9', ',', 'o', 'l', '0', '.', 'p', ';':
		p.target.X = TableWidth / 2 * .9 * float64(p.side)
	}
	switch key {
	case '1', '2', '3', '4', '5', '6', '7', '8', '9', '0', '-', '^':
		p.target.Y = TableLength / 12 * 5 * float64(p.side)
	case 'q', 'w', 'e', 'r', 't', 'y', 'u', 'i', 'o', 'p', '@', '[':
		p.target.Y = TableLength / 12 * 4 * float64(p.side)
	case 'a', 's', 'd', 'f', 'g', 'h', 'j', 'k', 'l', ';', ':', ']':
		p.target.Y = TableLength / 12 * 3 * float64(p.side)
	case 'z', 'x', 'c', 'v', 'b', 'n', 'm', ',', '.', '/', '\\':
		p.target.Y = TableLength / 12 * 2 * float64(p.side)
	}
}

func (m *Match) changeServeType(p *player) {
	if m.ball.status == 8 && m.service() == p.side {
		if p.swingType < ServeMin {
			p.swingType = ServeMin
		} else {
			p.swingType++
		}
		if p.swingType > ServeMax {
			p.swingType = ServeMin
		}
	}
}

// humanInput is HumanController::KeyCheck for gameplay input (not camera).
func (m *Match) humanInput(p *player, in Input) {
	moveTarget(p, in.TargetKey)
	if in.ServeType && !m.previous.ServeType {
		m.changeServeType(p)
	}
	if p.swing > p.table().backswing && p.swing <= p.table().hitStart {
		// Mouse is intentionally frozen during this interval. The original's
		// m_dragX/m_dragY only drives rendering/history, not HitBall spin.
	} else {
		w, h := m.cfg.WindowWidth, m.cfg.WindowHeight
		// Both original releases store pointer coordinates and window sizes as
		// C++ long. Their division by (window/40) therefore truncates toward
		// zero before conversion to double, and vector3d::operator/=(4) does
		// the floating-point quarter afterward. Preserve both stages rather
		// than replacing the source expression with one continuous division.
		xDiv, yDiv := w/40, h/40
		v := Vec3{X: float64((int64(in.MouseX)-int64(w/2))/int64(xDiv)*int64(p.side)) / 4,
			Y: float64(-(int64(in.MouseY)-int64(h/2))/int64(yDiv)*int64(p.side)) / 4}
		p.v = v
	}
	buttons := [3]bool{in.Swing1, in.Swing2, in.Swing3}
	last := [3]bool{m.previous.Swing1, m.previous.Swing2, m.previous.Swing3}
	if m.cfg.SwitchButtons && m.cfg.Ruleset != RulesetClassic066 {
		buttons[0], buttons[2] = buttons[2], buttons[0]
		last[0], last[2] = last[2], last[0]
	}
	for i := 2; i >= 0; i-- {
		if buttons[i] && !last[i] {
			power := i + 1
			if m.ball.status == 8 && m.service() == p.side {
				if m.cfg.Ruleset == RulesetClassic066 {
					m.ball.tossClassic(p.side)
				} else {
					m.ball.toss(p.side, float64(power))
				}
				if m.cfg.Ruleset == RulesetClassic066 {
					p.startSwingClassic(m, power)
				} else {
					m.startServe(p, power)
				}
			} else {
				if m.cfg.Ruleset == RulesetClassic066 {
					p.addStatusClassic((p.swing-10)*10, true, m.cfg.Level)
				} else {
					p.addStatus((p.swing-10)*10, true, m.cfg.Level)
				}
				m.doSwing(p, power)
			}
			break
		}
	}
}
