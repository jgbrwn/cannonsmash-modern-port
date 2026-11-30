// Source-derived CannonSmash 0.6.6 ruleset tests.
package sim

import (
	"math"
	"reflect"
	"testing"
)

func classicConfig() Config {
	cfg := DefaultConfig()
	cfg.Ruleset = RulesetClassic066
	return cfg
}

func TestClassicRulesetSelectionAndValidation(t *testing.T) {
	if NewMatch(Config{}).Snapshot().Ruleset != Ruleset07 {
		t.Fatal("zero Config did not select 0.7")
	}
	m := NewMatch(classicConfig())
	if m.Snapshot().Ruleset != RulesetClassic066 || !m.human.classic || !m.cpu.classic {
		t.Fatalf("Classic was not propagated to match players: %+v", m.Snapshot())
	}
	defer func() {
		if recover() == nil {
			t.Error("invalid ruleset did not panic")
		}
	}()
	NewMatch(Config{Ruleset: Ruleset(2)})
}

func TestClassicBallMoveGoldenNoSpin(t *testing.T) {
	// Independently evaluated from 0.6.6 Ball::Move's three Euler position
	// updates, followed by gravity and then linear drag on each velocity.
	b := ball{x: Vec3{.1, -1, .9}, v: Vec3{1, 4, 2}, status: 0}
	b.advanceClassic(nil)
	g := gravity(0)
	wantX := Vec3{.1 + (2-PHY*Tick)/2*Tick, -1 + (8-PHY*4*Tick)/2*Tick, .9 + (4-g*Tick-PHY*2*Tick)/2*Tick}
	requireVec3Close(t, b.x, wantX, 1e-14)
	wantV := Vec3{1, 4, 2}
	wantV.Z -= g * Tick
	wantV.X += -PHY * wantV.X * Tick
	wantV.Y += -PHY * wantV.Y * Tick
	wantV.Z += -PHY * wantV.Z * Tick
	requireVec3Close(t, b.v, wantV, 1e-14)
	if b.spin != (Vec2{}) || b.status != 0 {
		t.Fatalf("unexpected spin/status: %+v %d", b.spin, b.status)
	}
}

func TestClassicBallMoveGoldenScalarSpin(t *testing.T) {
	b := ball{x: Vec3{.2, -.8, 1}, v: Vec3{2, 3, 1}, spin: Vec2{Y: -.2}, status: 0}
	b.advanceClassic(nil)
	g := gravity(-.2)
	wantX := Vec3{.2 + (4-PHY*2*Tick)/2*Tick, -.8 + (6-PHY*3*Tick)/2*Tick, 1 + (2-g*Tick-PHY*Tick)/2*Tick}
	requireVec3Close(t, b.x, wantX, 1e-15)
	wantV := Vec3{2 - PHY*2*Tick, 3 - PHY*3*Tick, (1 - g*Tick) * (1 - PHY*Tick)}
	requireVec3Close(t, b.v, wantV, 1e-15)
	if b.spin.Y != -.2 || b.spin.X != 0 {
		t.Fatalf("0.6.6 scalar spin must not decay or rotate: %+v", b.spin)
	}
}

func TestClassicTableBounceSourceResponse(t *testing.T) {
	b := ball{x: Vec3{.1, .6, TableHeight + .0005}, v: Vec3{1, 3, -.2}, spin: Vec2{Y: .5}, status: 0}
	out := b.advanceClassic(nil)
	if !out.bounce || out.dead || b.status != 1 {
		t.Fatalf("bounce result: %+v status=%d", out, b.status)
	}
	if b.spin != (Vec2{Y: .4}) || b.v.Z <= 0 || b.x.Z < TableHeight {
		t.Fatalf("invalid 0.6.6 bounce response: %+v", b)
	}
	// X/Y positions retain the pre-bounce Euler estimate, while Z and all
	// velocities are recomputed around tableT exactly as in old Ball.cpp.
	if b.x.Y != .6+(6-PHY*3*Tick)/2*Tick {
		t.Fatalf("classic bounce unexpectedly re-integrated XY: %.16g", b.x.Y)
	}
}

func TestClassicRallySolverReachesTargetAndClearsNet(t *testing.T) {
	for _, spin := range []float64{.4, -.6} {
		b := ball{x: Vec3{.2, -1.6, .95}, status: 3}
		target := Vec2{-.25, 1}
		v := b.classicTargetToV(target, .8, spin, .1, 15)
		b.v, b.spin, b.status = v, Vec2{Y: spin}, 0
		landed, netChecked := false, false
		for i := 0; i < 500; i++ {
			oldY, oldZ := b.x.Y, b.x.Z
			b.advanceClassic(nil)
			if !netChecked && oldY*b.x.Y <= 0 {
				netChecked = true
				if math.Min(oldZ, b.x.Z) < TableHeight+NetHeight-4e-3 {
					t.Fatalf("spin %g did not clear net: z %.8f -> %.8f", spin, oldZ, b.x.Z)
				}
			}
			if b.status == 1 {
				landed = true
				if math.Abs(b.x.X-target.X) > .08 || math.Abs(b.x.Y-target.Y) > .08 {
					t.Fatalf("spin %g landing (%f,%f), target %+v", spin, b.x.X, b.x.Y, target)
				}
				break
			}
		}
		if !landed {
			t.Fatalf("spin %g: no legal opponent bounce, final %+v", spin, b)
		}
	}
}

func TestClassicServeSolverProducesTwoLegalBounces(t *testing.T) {
	b := ball{x: Vec3{.3, -TableLength/2 - .2, TableHeight + .15}, status: 6}
	target := Vec2{0, TableLength / 6}
	v := b.classicTargetToVS(target, .9, .2)
	if v == (Vec3{}) {
		t.Fatal("no classic serve solution")
	}
	b.v, b.spin, b.status = v, Vec2{Y: .2}, 4
	first, second := false, false
	for i := 0; i < 500; i++ {
		b.advanceClassic(nil)
		if b.status == 0 {
			first = true
		}
		if first && b.status == 1 {
			second = true
			break
		}
		if b.status < 0 {
			t.Fatalf("classic serve died before second bounce: %+v", b)
		}
	}
	if !first || !second {
		t.Fatalf("wanted serve statuses 4 -> 0 -> 1, got %+v", b)
	}
	if math.Abs(b.x.X-target.X) > .08 || math.Abs(b.x.Y-target.Y) > .08 {
		t.Fatalf("second bounce (%f,%f), target %+v", b.x.X, b.x.Y, target)
	}
}

func TestClassicCalcLevelBaselineAndPerStyleDrive(t *testing.T) {
	b := ball{x: Vec3{Y: .3}, v: Vec3{X: 3, Y: 4}, spin: Vec2{Y: .5}, status: 1}
	for _, style := range []Style{StylePenAttack, StylePenDrive, StyleShakeCut} {
		p := newPlayerRuleset(-1, style, RulesetClassic066)
		p.x.Y, p.target.Y, p.power, p.forehand, p.swingType = .3, -TableLength/16, 10, true, SwingNormal
		diff, level, maxVy := p.calcLevelClassic(&b)
		if diff != 0 {
			t.Fatalf("style %v zero-distance diff=%g", style, diff)
		}
		wantLevel := 1.0 - 1.0/40
		if style == StyleShakeCut {
			wantLevel = 1 - 1.0/40
		}
		if level != wantLevel {
			t.Errorf("style %v target baseline level=%g want %g", style, level, wantLevel)
		}
		if style == StylePenDrive && maxVy != 2+12-1.5 {
			t.Errorf("PenDrive normal maxVy=%g, want 12.5", maxVy)
		}
	}
	p := newPlayerRuleset(-1, StylePenDrive, RulesetClassic066)
	p.x.Y, p.target.Y, p.power, p.forehand, p.swingType = .3, -TableLength/16, 10, true, SwingDrive
	_, level, maxVy := p.calcLevelClassic(&b)
	if level != 1-1.0/40 || maxVy != 2+15-(.5/2)*3 {
		t.Fatalf("PenDrive drive baseline/max: level=%g max=%g", level, maxVy)
	}
	p.style = StyleShakeCut
	p.swingType = SwingCut
	_, level, maxVy = p.calcLevelClassic(&b)
	if level != 1-1.0/80 || maxVy != 2+8-(.5/3)*2 {
		t.Fatalf("ShakeCut cut baseline/max: level=%g max=%g", level, maxVy)
	}
}

func TestClassicErrorGateAndStatusOnlyCone(t *testing.T) {
	m := NewMatch(classicConfig())
	p := m.human
	p.target = Vec2{TableWidth / 2, TableLength / 4}
	p.status = 200
	if got := p.statusBorderClassic(); got != 77 {
		t.Fatalf("edge status border=%d, want 77", got)
	}
	// At the center, nearEdge is the table half-width; source gives 50.
	p.target = Vec2{0, TableLength / 4}
	if got := p.statusBorderClassic(); got != 50 {
		t.Fatalf("center status border=%d, want 50", got)
	}

	p.status = 100
	m.ball.x = Vec3{X: .1, Y: -.2}
	p.x = Vec3{X: .5, Y: -1}
	v := Vec3{X: 2, Y: 8, Z: 3}
	withoutError := v
	rad := float64(200-p.status) / 200 * 3.141592 / 12
	m.rng.state = 1
	m.addErrorClassic(p, &v)
	if v == withoutError || math.IsNaN(v.Len()) {
		t.Fatalf("classic status cone not applied: %+v", v)
	}
	// Cone half-angle is independent of racket displacement in 0.6.6.
	if got := math.Atan2((Vec3{X: v.X - withoutError.X, Y: v.Y - withoutError.Y, Z: v.Z - withoutError.Z}).Len(), withoutError.Len()); got <= 0 || got > 2*rad {
		t.Fatalf("unexpected error displacement angle=%g cone=%g", got, rad)
	}
	p.status = 200
	v = withoutError
	m.addErrorClassic(p, &v)
	if v != withoutError {
		t.Fatalf("full-status error must be zero: %+v -> %+v", withoutError, v)
	}
}

func TestClassicStatusErosionAndReset(t *testing.T) {
	p := newPlayerRuleset(1, StylePenAttack, RulesetClassic066)
	p.addStatusClassic(-1, true, LevelEasy)
	if p.status != 199 || p.statusMax != 200 {
		t.Fatalf("small movement penalty eroded max: %+v", p)
	}
	p.addStatusClassic(-8, true, LevelEasy)
	if p.status != 191 || p.statusMax != 198 {
		t.Fatalf("easy large penalty got status=(%d,%d), want (191,198)", p.status, p.statusMax)
	}
	p.addStatusClassic(200, true, LevelEasy)
	if p.status != 200 || p.statusMax != 200 {
		t.Fatalf("status reset did not restore both values: %+v", p)
	}
	p = newPlayerRuleset(-1, StylePenAttack, RulesetClassic066)
	p.addStatusClassic(-8, false, LevelTsuborish)
	if p.statusMax != 198 {
		t.Fatalf("CPU erosion must always be diff/4: %d", p.statusMax)
	}
}

func TestClassicHumanServeUsesOldTossTimingAndMouseSpin(t *testing.T) {
	for _, tc := range []struct {
		style Style
		spin  float64
	}{{StylePenAttack, .2}, {StylePenDrive, -.1}, {StylePenDrive, -.6}, {StyleShakeCut, -1}} {
		cfg := classicConfig()
		cfg.NearStyle = tc.style
		m := NewMatch(cfg)
		in := neutralInput()
		switch tc.spin {
		case .2:
			in.Swing1 = true
		case -.1:
			in.Swing2 = true
		default:
			in.Swing3 = true
		}
		m.Step(in)
		if m.ball.status != 6 || m.ball.v.Z != 2.5 || m.human.swing != 1 || m.human.swingType >= ServeMin || m.human.spin.Y != tc.spin {
			t.Fatalf("style=%v spin=%g old toss/start failed: ball=%+v player=%+v", tc.style, tc.spin, m.ball, m.human)
		}
		m.Step(neutralInput())
		if m.human.swing != 1 {
			t.Fatalf("rising old toss advanced swing prematurely: %d", m.human.swing)
		}
	}
}

func TestClassicIgnoresModernServeCycleAndButtonSwap(t *testing.T) {
	cfg := classicConfig()
	cfg.SwitchButtons = true
	m := NewMatch(cfg)
	in := neutralInput()
	in.ServeType = true
	m.Step(in)
	if m.human.swingType != SwingNormal {
		t.Fatalf("Classic waiting player acquired a 0.7 serve table entry: %d", m.human.swingType)
	}
	in.ServeType = false
	in.Swing1 = true
	m.Step(in)
	if m.human.spin.Y != .2 {
		t.Fatalf("Classic applied modern button swap: %+v", m.human.spin)
	}
}

func TestClassicPredictionUsesClassicIntegrator(t *testing.T) {
	m := NewMatch(classicConfig())
	m.ball = ball{x: Vec3{.1, -1, .9}, v: Vec3{1, 4, 2}, status: 0}
	tmp := m.ball.clone()
	m.predict(&tmp)
	want := m.ball.clone()
	want.advanceClassic(nil)
	if tmp != want {
		t.Fatalf("prediction used wrong ruleset\n got %+v\nwant %+v", tmp, want)
	}
}

func TestClassicPenDriveSpinAndCPUPower(t *testing.T) {
	p := newPlayerRuleset(-1, StylePenDrive, RulesetClassic066)
	p.forehand = true
	b := ball{x: Vec3{Y: 1.8, Z: TableHeight + NetHeight}, status: 1}
	p.swingDecision(&b, 3)
	if p.spin != (Vec2{Y: 1}) {
		t.Fatalf("0.6.6 PenDrive drive acquired 0.7 side spin: %+v", p.spin)
	}
	// Exercise the public match route to ensure the post-Swing power override
	// is not lost by a helper early return.
	m := NewMatch(classicConfig())
	m.cpu.style = StylePenDrive
	m.cpu.cpu = newCPU(StylePenDrive)
	m.ball = ball{x: Vec3{X: .35, Y: 1.2, Z: 1.05}, v: Vec3{Y: 2}, spin: Vec2{Y: .32}, status: 1}
	for i := 0; i < 180; i++ {
		m.Step(neutralInput())
		if m.cpu.swing == 11 {
			if m.cpu.power != 7 {
				t.Fatalf("CPU power after Swing=%d, want 7", m.cpu.power)
			}
			return
		}
	}
	t.Fatal("Classic CPU did not initiate a return swing")
}

func TestClassicDeterministicReplay(t *testing.T) {
	run := func() []Snapshot {
		m := NewMatch(classicConfig())
		out := make([]Snapshot, 0, 1000)
		for i := 0; i < 1000; i++ {
			in := neutralInput()
			if i%150 == 0 {
				in.Swing3 = true
			}
			if i%100 < 3 {
				in.TargetKey = 'w'
			}
			m.Step(in)
			out = append(out, m.Snapshot())
		}
		return out
	}
	if a, b := run(), run(); !reflect.DeepEqual(a, b) {
		t.Fatal("Classic replay is not deterministic")
	}
}

func TestClassicPublicSolversAndDefaultCompatibility(t *testing.T) {
	from := BallState{X: Vec3{.2, -1.6, .95}, Status: 3}
	target, spin := Vec2{-.25, 1}, Vec2{X: .9, Y: .4}
	vClassic, ok := SolveRally(from, target, .8, spin, .1, 15, RulesetClassic066)
	if !ok {
		t.Fatal("Classic SolveRally returned false")
	}
	b := ball{x: from.X, v: from.V, spin: from.Spin, status: from.Status}
	if want := b.classicTargetToV(target, .8, spin.Y, .1, 15); vClassic != want {
		t.Fatalf("Classic public rally solver got %+v want %+v", vClassic, want)
	}
	// Cross-net targets use the bisection branch whose source minimum is
	// hard-coded 0.1; the same-side shortcut above would not test vMin.
	vDifferentMin, _ := SolveRally(from, Vec2{-.25, 1.2}, .8, spin, 4.25, 15, RulesetClassic066)
	vSourceMin, _ := SolveRally(from, Vec2{-.25, 1.2}, .8, spin, .1, 15, RulesetClassic066)
	if vDifferentMin != vSourceMin {
		t.Fatal("0.6.6 TargetToV must ignore its vMin argument and use 0.1")
	}
	vDifferentMin, _ = SolveRally(from, target, .8, spin, 4.25, 15, RulesetClassic066)
	if vDifferentMin != vClassic {
		t.Fatal("0.6.6 TargetToV must ignore its vMin argument and use 0.1")
	}
	vDefault, _ := SolveRally(from, target, .8, spin, .1, 15)
	vExplicit, _ := SolveRally(from, target, .8, spin, .1, 15, Ruleset07)
	if vDefault != vExplicit || vDefault != b.targetToV(target, .8, spin, .1, 15) {
		t.Fatal("optional ruleset changed default 0.7 rally solver")
	}
	serveFrom := BallState{X: Vec3{.3, -TableLength/2 - .2, TableHeight + .15}, Status: 6}
	serveClassic, ok := SolveServe(serveFrom, Vec2{0, TableLength / 6}, .9, Vec2{X: 8, Y: .2}, RulesetClassic066)
	if !ok || serveClassic == (Vec3{}) {
		t.Fatalf("Classic public serve solver failed: %+v %v", serveClassic, ok)
	}
	serveDefault, _ := SolveServe(serveFrom, Vec2{0, TableLength / 6}, .9, Vec2{Y: .2})
	serveExplicit, _ := SolveServe(serveFrom, Vec2{0, TableLength / 6}, .9, Vec2{Y: .2}, Ruleset07)
	if serveDefault != serveExplicit {
		t.Fatal("optional ruleset changed default 0.7 serve solver")
	}
}

func TestClassicVisualUsesClassicPrediction(t *testing.T) {
	m := NewMatch(classicConfig())
	m.human.swing, m.human.forehand = 15, true
	m.ball = ball{x: Vec3{.1, -1.8, 1}, v: Vec3{1, 4, 2}, spin: Vec2{Y: -.2}, status: 0}
	// The visual helper only reads status at projected impact, so use a legal
	// status-3 ball at the point the cloned projection is evaluated.
	m.ball.status = 3
	beforeBall, beforeHuman, beforeScore, beforeRNG := m.ball, playerState(m.human), m.score, *m.rng
	got := m.Visual().Human
	tmp := m.ball.clone()
	for i := 0; i < 5; i++ {
		tmp.advanceClassic(nil)
	}
	if got.Z != tmp.x.Z-.85 {
		t.Fatalf("Visual Z used non-Classic prediction: got %.16g want %.16g", got.Z, tmp.x.Z-.85)
	}
	if m.ball != beforeBall || !reflect.DeepEqual(playerState(m.human), beforeHuman) || m.score != beforeScore || *m.rng != beforeRNG {
		t.Fatal("Visual projection mutated match state")
	}
	m.human.x.X = .23
	got = m.Visual().Human
	wantX := tmp.x.X - (m.human.x.X + .3 + m.human.x.X*5*Tick)
	wantX = math.Max(-.3, math.Min(.3, wantX))
	if got.X != wantX {
		t.Fatalf("Classic PlayerView X source typo not preserved: got %.16g want %.16g", got.X, wantX)
	}
	if m.SwingEnd(0) != 30 || m.SwingEnd(1) != 30 {
		t.Fatal("Classic view decay must use fixed old follow-through boundary 30")
	}
	m.human.swingType = ServePoke
	if m.SwingEnd(0) != 30 {
		t.Fatal("Classic serve leaked 0.7 stype timing into Visual")
	}
}

func TestClassicPredictionCloneDeathAndReset(t *testing.T) {
	m := NewMatch(classicConfig())
	m.score = Score{}
	// An isolated 0.6.6 clone still performs BallDead's status transition,
	// unlike 0.7's prediction-only suppression, but cannot award a point.
	m.ball = ball{x: Vec3{.1, .6, TableHeight + .0005}, v: Vec3{1, 3, -.2}, status: 3}
	tmp := m.ball.clone()
	m.predict(&tmp)
	if tmp.status != -1 || m.score != (Score{}) || len(m.events) != 0 {
		t.Fatalf("clone death semantics/status side effect: tmp=%+v score=%+v events=%+v", tmp, m.score, m.events)
	}
	m.ball = ball{status: -101}
	tmp = m.ball.clone()
	m.predict(&tmp)
	if tmp.status != 8 || m.ball.status != -101 || m.score != (Score{}) {
		t.Fatalf("clone reset semantics wrong: tmp=%+v live=%+v", tmp, m.ball)
	}
}

func TestClassicTossStallIsGlobalToBothPlayers(t *testing.T) {
	for _, side := range []int{1, -1} {
		m := NewMatch(classicConfig())
		p := m.human
		if side < 0 {
			p = m.cpu
		}
		p.swing = 1
		// This is the other player's toss: p.canServe is false, but old
		// Player::Move nevertheless stalls every active swing until VZ<0.
		m.ball = ball{status: 6, v: Vec3{Z: 1}}
		if side > 0 {
			m.ball.status = 7
		}
		var in *Input
		if side > 0 {
			neutral := neutralInput()
			in = &neutral
		}
		m.movePlayerClassic(p, in)
		if p.swing != 1 {
			t.Fatalf("side %d: receiver swing advanced during opponent's rising toss", side)
		}
		m.ball.v.Z = -1
		m.movePlayerClassic(p, in)
		if p.swing != 2 {
			t.Fatalf("side %d: swing did not resume on falling toss: %d", side, p.swing)
		}
	}
}
