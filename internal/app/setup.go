package app

import "github.com/jgbrwn/cannonsmash-modern-port/internal/sim"

type matchSetup struct {
	points              int
	level               sim.Level
	nearStyle, farStyle sim.Style
}

func defaultMatchSetup() matchSetup {
	return matchSetup{points: 11, level: sim.LevelEasy, nearStyle: sim.StylePenAttack, farStyle: sim.StylePenAttack}
}

func (s *matchSetup) change(row, direction int) {
	if direction == 0 {
		direction = 1
	}
	switch row {
	case 0:
		choices := [...]int{5, 11, 21}
		for i, points := range choices {
			if s.points == points {
				s.points = choices[(i+direction+len(choices))%len(choices)]
				return
			}
		}
		s.points = 11
	case 1:
		s.level = sim.Level((int(s.level) + direction + 4) % 4)
	case 2:
		s.nearStyle = sim.Style((int(s.nearStyle) + direction + 3) % 3)
	case 3:
		s.farStyle = sim.Style((int(s.farStyle) + direction + 3) % 3)
	}
}

func styleName(style sim.Style) string {
	return [...]string{"PEN ATTACK", "PEN DRIVE", "SHAKE CUT"}[style]
}
