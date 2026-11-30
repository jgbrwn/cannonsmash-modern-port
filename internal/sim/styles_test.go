// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

import (
	"reflect"
	"testing"
)

// These tests cite the original C++ at each behavior rather than treating the
// web/TypeScript implementation as an oracle.

func TestDefaultStylesAndValidation(t *testing.T) {
	m := NewMatch(DefaultConfig())
	if m.human.style != StylePenAttack || m.cpu.style != StylePenAttack ||
		m.Snapshot().Human.Style != StylePenAttack || m.Snapshot().CPU.Style != StylePenAttack {
		t.Fatal("zero-value styles must preserve PenAttack defaults")
	}
	for _, near := range []Style{StylePenAttack, StylePenDrive, StyleShakeCut} {
		for _, far := range []Style{StylePenAttack, StylePenDrive, StyleShakeCut} {
			cfg := DefaultConfig()
			cfg.NearStyle, cfg.FarStyle = near, far
			m := NewMatch(cfg)
			if m.human.style != near || m.cpu.style != far || m.cpu.cpu.style != far {
				t.Fatalf("selected near=%v far=%v, got human=%v cpu=%v controller=%v", near, far, m.human.style, m.cpu.style, m.cpu.cpu.style)
			}
		}
	}
	for _, cfg := range []Config{{NearStyle: -1}, {FarStyle: Style(3)}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("invalid style did not panic: %+v", cfg)
				}
			}()
			NewMatch(cfg)
		}()
	}
}

func TestOriginalStyleParameters(t *testing.T) {
	tests := []struct {
		style                 Style
		maxFore, maxBack      [6]float64
		diff                  [6]float64
		bounceF, bounceB      float64
		spinF, spinB          float64
		walkSpeed, afterSwing float64
		walkBonus             int
		pokeServe             [6]float64
	}{
		{StylePenAttack, [6]float64{15, 15, 25, 15, 15, 15}, [6]float64{12, 12, 18, 12, 12, 12}, [6]float64{1, 1, 1, 1, 1, 1}, .6, .6, 3, 4, 1, 1, 1, [6]float64{0, 0, 0, -.3, 0, -.6}},
		{StylePenDrive, [6]float64{12, 12, 20, 13, 12, 12}, [6]float64{8, 8, 10, 8, 8, 8}, [6]float64{1, 1.2, 1, .8, 1.2, 1.2}, .4, .4, 3, 4, 1.5, 1, 2, [6]float64{0, 0, 0, -.3, 0, -.6}},
		{StyleShakeCut, [6]float64{10, 9, 15, 10, 9, 10}, [6]float64{9, 8, 12, 9, 8, 9}, [6]float64{1.2, .5, 1.2, 1.2, .5, 1.2}, .4, .4, 4, 5, 2, .95, 1, [6]float64{0, 0, 0, -.4, 0, -1}},
	}
	for _, tc := range tests {
		p := newPlayer(1, tc.style)
		got := p.params
		if got.maxForehand != tc.maxFore || got.maxBackhand != tc.maxBack || got.diffCoeff != tc.diff ||
			got.foreBounce != tc.bounceF || got.backBounce != tc.bounceB || got.foreSpin != tc.spinF || got.backSpin != tc.spinB ||
			got.walkSpeed != tc.walkSpeed || got.walkBonus != tc.walkBonus || got.afterSwingPenalty != tc.afterSwing ||
			got.serveParam[ServePoke] != tc.pokeServe {
			t.Errorf("style %v params differ from constructor: %+v", tc.style, got)
		}
		if p.table() != swingTable[SwingNormal] {
			t.Errorf("style %v did not retain shared Player::stype", tc.style)
		}
	}
}

func swingCase(style Style, b ball, forehand bool) (int, Vec2) {
	p := newPlayer(-1, style)
	p.forehand = forehand
	p.swingDecision(&b, 3)
	return p.swingType, p.spin
}

func TestPenDriveSwingTypeSourceBranches(t *testing.T) {
	base := ball{x: Vec3{Y: TableLength/2 + .3, Z: TableHeight + NetHeight + .01}, status: 1, spin: Vec2{Y: .2}}
	// PenDrive.cpp: forehand under TABLEHEIGHT+NETHEIGHT*2 has side spin 1.
	kind, spin := swingCase(StylePenDrive, base, true)
	if kind != SwingDrive || spin != (Vec2{X: 1, Y: 1}) {
		t.Fatalf("PenDrive drive got (%d,%+v)", kind, spin)
	}
	// At the same high-but-not-smash location, a backhand is normal, not smash.
	base.x.Z = TableHeight + NetHeight + .02
	kind, spin = swingCase(StylePenDrive, base, false)
	if kind != SwingNormal || spin != (Vec2{Y: .4}) {
		t.Fatalf("PenDrive backhand high-ball rule got (%d,%+v)", kind, spin)
	}
	base.x.Z = TableHeight + .5*NetHeight
	base.spin.Y = -.1
	kind, spin = swingCase(StylePenDrive, base, false)
	if kind != SwingPoke || spin != (Vec2{Y: -.7}) {
		t.Fatalf("PenDrive backspin poke got (%d,%+v)", kind, spin)
	}
}

func TestStyleSwingDecisionMatrix(t *testing.T) {
	tests := []struct {
		name     string
		style    Style
		ball     ball
		forehand bool
		kind     int
		spin     Vec2
	}{
		{"PenDrive table poke", StylePenDrive, ball{x: Vec3{X: .1, Y: 1, Z: TableHeight + NetHeight - .001}, spin: Vec2{Y: -.01}, status: 1}, false, SwingPoke, Vec2{Y: -.7}},
		{"PenDrive forehand smash", StylePenDrive, ball{x: Vec3{Y: 1.5, Z: TableHeight + 2*NetHeight + .01}, status: 1}, true, SwingSmash, Vec2{Y: .2}},
		{"ShakeCut table poke threshold", StyleShakeCut, ball{x: Vec3{X: .1, Y: 1, Z: TableHeight + NetHeight - .001}, spin: Vec2{Y: -.2}, status: 1}, true, SwingPoke, Vec2{Y: -.8}},
		{"ShakeCut falling cut", StyleShakeCut, ball{x: Vec3{Y: TableLength/2 + .1, Z: TableHeight + NetHeight}, v: Vec3{Z: -.01}, status: 1}, true, SwingCut, Vec2{Y: -1}},
		{"ShakeCut rising backhand drive", StyleShakeCut, ball{x: Vec3{Y: -TableLength/2 - .1, Z: TableHeight + NetHeight}, v: Vec3{Z: .01}, status: 1}, false, SwingDrive, Vec2{Y: .6}},
		{"ShakeCut high backhand smash", StyleShakeCut, ball{x: Vec3{Y: TableLength/2 + .1, Z: TableHeight + 2*NetHeight + .01}, status: 1}, false, SwingSmash, Vec2{Y: .2}},
		{"ShakeCut not hittable normal", StyleShakeCut, ball{x: Vec3{Y: -1, Z: 1}, status: 0}, false, SwingNormal, Vec2{Y: .2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			kind, spin := swingCase(tc.style, tc.ball, tc.forehand)
			if kind != tc.kind || spin != tc.spin {
				t.Fatalf("got kind=%d spin=%+v, want kind=%d spin=%+v", kind, spin, tc.kind, tc.spin)
			}
		})
	}
}

func TestStyleCalcLevelCoefficients(t *testing.T) {
	b := ball{v: Vec3{X: 3, Y: 4}, spin: Vec2{Y: .5}, status: 1}
	for _, tc := range []struct {
		style          Style
		forehand       bool
		wantMax, level float64
	}{
		{StylePenAttack, true, 16.5, 1},
		{StylePenDrive, true, 12.5, 1},
		{StyleShakeCut, true, 10, 1},
		{StylePenAttack, false, 13, 1},
		{StylePenDrive, false, 8, 1},
		{StyleShakeCut, false, 8.5, 1},
	} {
		p := newPlayer(-1, tc.style)
		p.x.Y = 1.1
		p.forehand = tc.forehand
		p.swingType, p.power = SwingNormal, 10
		p.target = Vec2{}
		p.spin = Vec2{}
		diff, level, max := p.calcLevel(&b)
		wantDiff := .2475
		if !tc.forehand {
			wantDiff = .165
		}
		if !closeTo(diff, wantDiff, 1e-15) || level != tc.level || max != tc.wantMax {
			t.Errorf("style=%v fore=%v got diff=%g level=%g max=%g; want %g %g %g", tc.style, tc.forehand, diff, level, max, wantDiff, tc.level, tc.wantMax)
		}
	}
	// DIFF_COEFF is visible only with a nonzero target. Set backhand explicitly
	// and use a target so the expected 1.2 coefficient is independent of setup.
	p := newPlayer(-1, StylePenDrive)
	p.x.Y, b.x.Y = 1.1, 1.1
	p.forehand = false
	p.swingType, p.power = SwingPoke, 10
	p.target.Y = -TableLength / 16
	diff, level, _ := p.calcLevel(&b)
	if diff != 0 || level != 1 {
		t.Fatalf("PenDrive DIFF_COEFF zero-distance baseline diff=%g level=%g", diff, level)
	}
	b.x.Y = 0
	diff, level, _ = p.calcLevel(&b)
	want := 1 - diff*1.2 // power 10 gives the original factor 10/20 + .5 = 1.
	if !closeTo(level, want, 1e-15) {
		t.Fatalf("PenDrive DIFF_COEFF level %.16g want %.16g", level, want)
	}
}

func TestShakeCutServeSpinOverride(t *testing.T) {
	for _, style := range []Style{StylePenAttack, StylePenDrive, StyleShakeCut} {
		p := newPlayer(1, style)
		p.swingType = ServePoke
		m := NewMatch(DefaultConfig())
		m.startServe(p, 2)
		want := p.params.serveParam[ServePoke]
		if p.spin != (Vec2{X: want[2], Y: want[3]}) || !p.forehand || p.swing != 1 || p.power != 0 {
			t.Errorf("style %v serve got spin=%+v fore=%v swing=%d power=%d", style, p.spin, p.forehand, p.swing, p.power)
		}
	}
}

func TestStyleWalkRecoveryInPlayerMove(t *testing.T) {
	for _, tc := range []struct {
		style               Style
		velocity            float64
		wantStatus, wantMax int
	}{{StylePenAttack, .8, 191, 200}, {StylePenDrive, 1.2, 192, 200}, {StyleShakeCut, 1.2, 191, 200}} {
		m := NewMatch(DefaultConfig())
		p := newPlayer(1, tc.style)
		p.status, p.statusMax = 190, 200
		p.v = Vec3{X: tc.velocity}
		// Isolate the status tail while keeping velocity below RUNSPEED.
		// movePlayer would replace human velocity from Input before this point.
		if p.v.Len() < p.params.walkSpeed {
			p.addStatus(p.params.walkBonus, true, m.cfg.Level)
		}
		if p.status != tc.wantStatus || p.statusMax != tc.wantMax {
			t.Errorf("style %v recovery status=(%d,%d), want (%d,%d)", tc.style, p.status, p.statusMax, tc.wantStatus, tc.wantMax)
		}
	}
}

func TestAfterSwingPenaltyAssignmentExamples(t *testing.T) {
	// Direct C++ long compound-assignment boundary cases: the multiplication
	// happens in double, then conversion back to long truncates toward zero.
	for _, raw := range []int{1, 2, 19, 20, 21, 100, 101} {
		p := newPlayer(1, StyleShakeCut)
		p.afterSwing = raw
		p.afterSwing = int(float64(p.afterSwing) * p.params.afterSwingPenalty)
		if want := int(float64(raw) * .95); p.afterSwing != want {
			t.Errorf("raw=%d got=%d want=%d", raw, p.afterSwing, want)
		}
	}
}

func TestStyleDeterministicReplay(t *testing.T) {
	for _, style := range []Style{StylePenDrive, StyleShakeCut} {
		t.Run(string(rune('0'+style)), func(t *testing.T) {
			run := func() []Snapshot {
				cfg := DefaultConfig()
				cfg.Seed = 0x12345
				cfg.NearStyle, cfg.FarStyle = style, style
				cfg.Points = 21
				m := NewMatch(cfg)
				out := make([]Snapshot, 0, 1600)
				for i := 0; i < 1600; i++ {
					in := neutralInput()
					if i%100 < 5 {
						in.TargetKey = 'w'
					}
					if i%200 == 0 {
						in.Swing3 = true
					}
					m.Step(in)
					out = append(out, m.Snapshot())
				}
				return out
			}
			a, b := run(), run()
			if !reflect.DeepEqual(a, b) {
				for i := range a {
					if !reflect.DeepEqual(a[i], b[i]) {
						t.Fatalf("style %v replay diverged at tick %d\nA=%+v\nB=%+v", style, i, a[i], b[i])
					}
				}
			}
		})
	}
}

func TestAllFarStylesServeAndReturn(t *testing.T) {
	for _, style := range []Style{StylePenAttack, StylePenDrive, StyleShakeCut} {
		cfg := DefaultConfig()
		cfg.FarStyle = style
		m := NewMatch(cfg)
		m.score = Score{Far: 2}
		served := false
		for i := 0; i < 350 && !served; i++ {
			m.Step(neutralInput())
			for _, e := range m.events {
				if e.Kind == EventServe && e.Side == -1 {
					served = true
				}
			}
		}
		if !served {
			t.Errorf("far style %v did not serve: %+v", style, m.Snapshot())
		}
		m = NewMatch(cfg)
		// Give PenDrive the forehand its controller always prepares for; the
		// original PenAttack fixture happens to start on a backhand.
		m.ball = ball{x: Vec3{X: .35, Y: 1.2, Z: 1.05}, v: Vec3{Y: 2}, spin: Vec2{Y: .32}, status: 1}
		returned := false
		for i := 0; i < 180 && !returned; i++ {
			m.Step(neutralInput())
			for _, e := range m.events {
				if e.Kind == EventHit && e.Side == -1 {
					returned = true
					if m.cpu.afterSwing < 0 {
						t.Errorf("style %v negative afterSwing on real return: %d", style, m.cpu.afterSwing)
					}
				}
			}
		}
		if !returned {
			t.Errorf("far style %v did not return controllable ball: %+v", style, m.Snapshot())
		}
	}
}

func TestControllerHomePositions(t *testing.T) {
	for _, tc := range []struct {
		style Style
		home  float64
	}{{StylePenAttack, TableLength/2 + .5}, {StylePenDrive, TableLength/2 + 1}, {StyleShakeCut, TableLength/2 + 1}} {
		m := NewMatch(DefaultConfig())
		p := newPlayer(-1, tc.style)
		c := newCPU(tc.style)
		m.ball.status = 2
		c.hitX = Vec2{X: .123, Y: .456}
		m.hitArea(c, p)
		if c.hitX != (Vec2{Y: tc.home}) {
			t.Errorf("style %v home=%+v want Y=%g", tc.style, c.hitX, tc.home)
		}
	}
}

func TestControllerForehandSelectionDifferences(t *testing.T) {
	// ComPenDriveController always uses x+side*.3. ComPenAttack chooses the
	// nearer racket side; ComShakeCut first forces forehand for hitX*side>0.
	tests := []struct {
		style             Style
		hitX, x, velocity float64
		wantV             float64
	}{
		{StylePenAttack, -.1, 0, 0, .1}, // nearest is forehand mx=-.3 at zero hitX
		{StylePenDrive, -.1, 0, 0, .1},  // forehand mx=-.3; target distance=+.2
		{StyleShakeCut, .1, 0, 0, .1},   // hitX*side<0, nearest side still applies
		{StyleShakeCut, -.1, 0, 0, .1},  // hitX*side>0 forces forehand
	}
	for _, tc := range tests {
		m := NewMatch(DefaultConfig())
		p := newPlayer(-1, tc.style)
		p.x.X = tc.x
		p.v = Vec3{X: tc.velocity}
		c := newCPU(tc.style)
		c.prevBallStatus = 8
		c.hitX = Vec2{X: tc.hitX, Y: p.x.Y}
		m.ball.status = 8
		c.updateVelocity(m, p, tc.style == StylePenDrive, tc.style == StyleShakeCut, 3, 3)
		if p.v.X != tc.wantV {
			t.Errorf("style %v hitX=%g vx=%g want %g", tc.style, tc.hitX, p.v.X, tc.wantV)
		}
	}
}

func TestTargetXDependsOnOpponentPenDrive(t *testing.T) {
	for _, style := range []Style{StylePenAttack, StylePenDrive, StyleShakeCut} {
		m := NewMatch(DefaultConfig())
		m.rng.state = 1
		p := newPlayer(-1, style)
		opponent := newPlayer(1, StylePenDrive)
		p.v = Vec3{}
		m.setTargetX(p, opponent)
		// RAND(4), seed 1: case 3 selects -width*3/16 at LEVEL_EASY.
		want := -(TableWidth / 4) * 3 / 16
		if p.target.X != want {
			t.Errorf("controller %v vs PenDrive target %.16g want %.16g", style, p.target.X, want)
		}
	}
}

func TestShakeCutHitAreaPrediction(t *testing.T) {
	m := NewMatch(DefaultConfig())
	p := newPlayer(-1, StyleShakeCut)
	c := newCPU(StyleShakeCut)
	// A far-side status-1 ball rises while approaching the endline, then falls
	// beyond it. This exercises both max-height and descending fallback terms.
	m.ball = ball{x: Vec3{X: .1, Y: 1.05, Z: .85}, v: Vec3{X: .05, Y: 1.1, Z: 1.5}, spin: Vec2{Y: .2}, status: 1}
	tmp := m.ball.clone()
	max := -1.0
	bestX, bestY := AreaXSize, AreaYSize
	found := false
	for tmp.status != -1 {
		if tmp.status == 1 {
			if tmp.x.Z > max {
				max = tmp.x.Z
				if tmp.x.Y < TableLength/2 {
					bestX, bestY = tmp.x.X, tmp.x.Y
					found = true
				}
			}
			if tmp.v.Z < 0 && tmp.x.Y > TableLength/2 && tmp.x.Z > TableHeight {
				bestX, bestY = tmp.x.X, tmp.x.Y
				found = true
			}
		}
		m.predict(&tmp)
	}
	if !found {
		t.Fatal("fixture did not reach ShakeCut hit-area terms")
	}
	c.hitX = Vec2{X: 99, Y: 99}
	m.shakeCutHitArea(c, p)
	if c.hitX != (Vec2{X: bestX, Y: bestY}) {
		t.Fatalf("ShakeCut Hitarea got %+v want %+v", c.hitX, Vec2{X: bestX, Y: bestY})
	}
}

func TestShakeCutIdleSpeedCap(t *testing.T) {
	m := NewMatch(DefaultConfig())
	p := newPlayer(-1, StyleShakeCut)
	p.cpu = newCPU(StyleShakeCut)
	p.cpu.prevBallStatus = -1
	p.cpu.hitX = Vec2{Y: p.x.Y}
	p.swing = 15 // freeze both acceleration axes
	p.v = Vec3{X: 3}
	m.ball.status = -1
	p.cpu.updateVelocity(m, p, false, true, 2, 1.99)
	if p.v.Len() != 1.99 {
		t.Fatalf("ShakeCut idle cap got %.16g want 1.99", p.v.Len())
	}
}

func TestPenDriveIdleSpeedCap(t *testing.T) {
	m := NewMatch(DefaultConfig())
	p := newPlayer(-1, StylePenDrive)
	p.cpu = newCPU(StylePenDrive)
	p.cpu.prevBallStatus = -1
	p.cpu.hitX = Vec2{Y: p.x.Y}
	p.swing = 15
	p.v = Vec3{X: 3}
	m.ball.status = -1
	p.cpu.updateVelocity(m, p, true, false, 1.5, 1.5)
	if p.v.Len() != 1.5 {
		t.Fatalf("PenDrive idle cap got %.16g want 1.5", p.v.Len())
	}
}
