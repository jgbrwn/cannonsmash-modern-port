// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

import (
	"math"
	"reflect"
	"runtime"
	"testing"
)

func neutralInput() Input { return Input{MouseX: 400, MouseY: 300} }

func TestCPUServesFromServiceSide(t *testing.T) {
	m := NewMatch(DefaultConfig())
	m.score = Score{Near: 0, Far: 2} // 0+2: far side has original 11-point service.
	tossed, served := false, false
	for i := 0; i < 250; i++ {
		m.Step(neutralInput())
		s := m.Snapshot()
		if s.Ball.Status == 7 {
			tossed = true
		}
		for _, e := range s.Events {
			if e.Kind == EventServe && e.Side == -1 {
				served = true
			}
		}
		if served {
			break
		}
	}
	if !tossed || !served {
		t.Fatalf("CPU did not complete toss/serve: tossed=%v served=%v snapshot=%+v", tossed, served, m.Snapshot())
	}
}

func TestHumanServeDoesNotMakeCPUServe(t *testing.T) {
	m := NewMatch(DefaultConfig()) // Initial service is near side.
	m.Step(neutralInput())
	if m.Snapshot().Service != 1 || m.Snapshot().Ball.Status != 8 {
		t.Fatal("bad initial service")
	}
	in := neutralInput()
	in.Swing3 = true
	m.Step(in)
	if m.Snapshot().Ball.Status != 6 || m.Snapshot().Human.Swing != 1 {
		t.Fatalf("right-button toss not started: %+v", m.Snapshot())
	}
	in.Swing3 = false
	for i := 0; i < 50; i++ {
		m.Step(in)
		for _, e := range m.Snapshot().Events {
			if e.Kind == EventServe && e.Side == -1 {
				t.Fatal("CPU served during human service")
			}
		}
	}
}

func TestCPUReturnsControllablePostBounceBall(t *testing.T) {
	m := NewMatch(DefaultConfig())
	// A valid status-1 ball just after its far-table bounce. It is slow enough
	// to remain within the original controller's 20-tick backswing window.
	m.ball = ball{x: Vec3{Y: 1.2, Z: 1.05}, v: Vec3{Y: 2}, spin: Vec2{Y: .32}, status: 1}
	returned := false
	for i := 0; i < 120; i++ {
		m.Step(neutralInput())
		for _, e := range m.Snapshot().Events {
			if e.Kind == EventHit && e.Side == -1 {
				returned = true
				if math.Abs(e.Speed-m.ball.v.Len()) > 1e-12 {
					t.Fatalf("hit speed differs from completed ball: event=%+v ball=%+v", e, m.ball)
				}
				if e.Spin != m.ball.spin {
					t.Fatalf("hit spin differs from completed ball: event=%+v ball=%+v", e, m.ball.spin)
				}
				if e.SwingType != m.cpu.swingType || e.Incoming <= 0 {
					t.Fatalf("hit metadata is not populated: %+v", e)
				}
				if m.ball.status != 2 {
					t.Fatalf("CPU hit did not produce status 2: %d", m.ball.status)
				}
			}
		}
		if returned {
			break
		}
	}
	if !returned {
		t.Fatalf("CPU failed to return: %+v", m.Snapshot())
	}
}

func TestInputRisingEdgesServeCycleAndMouseVelocity(t *testing.T) {
	m := NewMatch(DefaultConfig())
	in := neutralInput()
	in.MouseX = 440
	in.MouseY = 280
	m.Step(in)
	if got, want := m.human.v, (Vec3{X: .5, Y: .25}); got != want {
		t.Fatalf("mouse velocity got %+v want %+v", got, want)
	}
	m.resetBall(&m.ball)
	in = neutralInput()
	in.ServeType = true
	m.Step(in)
	if m.human.swingType != ServePoke {
		t.Fatalf("cycle did not edge: %d", m.human.swingType)
	}
	m.Step(in)
	if m.human.swingType != ServePoke {
		t.Fatal("held cycle key repeated")
	}
	in.ServeType = false
	m.Step(in)
	in.ServeType = true
	m.Step(in)
	if m.human.swingType != ServeSide1 {
		t.Fatalf("second edge did not cycle: %d", m.human.swingType)
	}
}

func TestPauseFreezesSimulationAndHonorsEdges(t *testing.T) {
	m := NewMatch(DefaultConfig())
	m.Step(neutralInput())
	before := m.Snapshot()
	in := neutralInput()
	in.Pause = true
	m.Step(in)
	paused := m.Snapshot()
	if !paused.Paused || paused.Tick != before.Tick {
		t.Fatal("pause did not freeze")
	}
	in.Swing1 = true
	m.Step(in) // Held pause: no resume and no serve edge while paused.
	if !m.Snapshot().Paused || m.ball.status != 8 {
		t.Fatal("paused gameplay advanced")
	}
	in.Pause = false
	m.Step(in)
	in.Pause = true
	m.Step(in)
	if m.Snapshot().Paused || m.Snapshot().Tick != paused.Tick+1 {
		t.Fatal("second pause edge did not resume exactly once")
	}
}

func TestSnapshotEventsAreCopied(t *testing.T) {
	m := NewMatch(DefaultConfig())
	m.Step(neutralInput())
	s := m.Snapshot()
	if len(s.Events) == 0 {
		t.Fatal("expected initial reset event")
	}
	s.Events[0].Kind = EventGameEnd
	if m.Snapshot().Events[0].Kind == EventGameEnd {
		t.Fatal("snapshot aliases live events")
	}
}

func TestScoringDeuceAndGameOver(t *testing.T) {
	m := NewMatch(DefaultConfig())
	cases := []struct{ status, wantNear, wantFar int }{{0, 0, 1}, {3, 0, 1}, {4, 0, 1}, {6, 0, 1}, {1, 1, 0}, {2, 1, 0}, {5, 1, 0}, {7, 1, 0}}
	for _, tc := range cases {
		m.score = Score{}
		m.gameOver = false
		m.changeScore(tc.status)
		if m.score.Near != tc.wantNear || m.score.Far != tc.wantFar {
			t.Errorf("status %d scored %+v", tc.status, m.score)
		}
	}
	m.score = Score{Near: 10, Far: 10}
	if m.isGameEnd() {
		t.Fatal("10-all ended")
	}
	m.changeScore(1)
	if m.score.Near != 11 || m.isGameEnd() {
		t.Fatal("deuce one-point lead ended")
	}
	m.changeScore(0)
	if m.score.Far != 11 || m.service() != 1 {
		t.Fatalf("deuce service wrong: %+v service %d", m.score, m.service())
	}
	m.changeScore(0)
	m.changeScore(0)
	if !m.gameOver || m.winner != -1 {
		t.Fatalf("deuce two-point win not immediate: %+v", m.Snapshot())
	}
	tick := m.tick
	m.Step(neutralInput())
	if m.tick != tick {
		t.Fatal("game over advanced")
	}
}

func TestOriginalServiceBlocks(t *testing.T) {
	m := NewMatch(DefaultConfig())
	want := []int{1, 1, -1, -1, 1, 1, -1, -1, 1, 1, -1, -1}
	for i, w := range want {
		m.score = Score{Near: i / 2, Far: i - i/2}
		if got := m.service(); got != w {
			t.Errorf("total %d: service %d want %d", i, got, w)
		}
	}
	m.score = Score{Near: 10, Far: 10}
	if m.service() != 1 {
		t.Fatal("deuce first service")
	}
	m.score = Score{Near: 11, Far: 10}
	if m.service() != -1 {
		t.Fatal("deuce alternate service")
	}
}

func TestDeterministicReplay(t *testing.T) {
	inputs := make([]Input, 1200)
	for i := range inputs {
		inputs[i] = neutralInput()
		if i%120 < 4 {
			inputs[i].TargetKey = 'q'
		}
		if i%240 == 0 {
			inputs[i].ServeType = true
		}
		if i%180 == 0 {
			inputs[i].Swing3 = true
		}
	}
	run := func() []Snapshot {
		m := NewMatch(DefaultConfig())
		out := make([]Snapshot, 0, len(inputs))
		for _, in := range inputs {
			m.Step(in)
			out = append(out, m.Snapshot())
		}
		return out
	}
	a, b := run(), run()
	if !reflect.DeepEqual(a, b) {
		for i := range a {
			if !reflect.DeepEqual(a[i], b[i]) {
				t.Fatalf("first replay divergence at %d\nA=%+v\nB=%+v", i, a[i], b[i])
			}
		}
	}
}

// TestDefaultPenAttackReplayFingerprint guards the pre-style implementation on
// platforms whose native math behavior matches the original Linux capture.
// macOS arm64 differs by a few ULPs in analytic exp evaluations; those small
// differences eventually change contact/AI branches and thus the long hash.
// Same-platform determinism is tested independently below. Do not replace the
// fixed fingerprint with an arbitrary cross-platform hash or weaken it.
func TestDefaultPenAttackReplayFingerprint(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("Linux/Windows historical fingerprint; see docs/NUMERICS.md for measured macOS ULP divergence")
	}
	m := NewMatch(DefaultConfig())
	ballHash, playerHash := uint64(1469598103934665603), uint64(1469598103934665603)
	mix := func(h uint64, f float64) uint64 {
		var x uint64
		if f != 0 {
			x = uint64(f * 1e6)
		}
		return (h ^ x) * 1099511628211
	}
	for i := 0; i < 1200; i++ {
		in := neutralInput()
		if i%120 < 4 {
			in.TargetKey = 'q'
		}
		if i%240 == 0 {
			in.ServeType = true
		}
		if i%180 == 0 {
			in.Swing3 = true
		}
		m.Step(in)
		s := m.Snapshot()
		for _, f := range []float64{s.Ball.X.X, s.Ball.X.Y, s.Ball.X.Z, s.Ball.V.X, s.Ball.V.Y, s.Ball.V.Z} {
			ballHash = mix(ballHash, f)
		}
		for _, f := range []float64{s.Human.X.X, s.Human.X.Y, s.Human.V.X, s.Human.V.Y,
			s.CPU.X.X, s.CPU.X.Y, s.CPU.V.X, s.CPU.V.Y,
			float64(s.Human.Status), float64(s.Human.Swing), float64(s.CPU.Status), float64(s.CPU.Swing)} {
			playerHash = mix(playerHash, f)
		}
	}
	if ballHash != 0xd750aa183ff09d48 || playerHash != 0x7f60ae5ee6a18aae {
		t.Fatalf("default PenAttack behavior changed: ball=%016x players=%016x", ballHash, playerHash)
	}
}

func TestMouseVelocityPreservesOriginalIntegerDivision(t *testing.T) {
	for _, ruleset := range []Ruleset{Ruleset07, RulesetClassic066} {
		for _, test := range []struct {
			x, y         float64
			wantX, wantY float64
		}{
			{440, 280, .5, .25},   // -20 / 15 == -1 in C++, not -4/3.
			{419, 281, 0, .25},    // Small X offset truncates to zero.
			{381, 319, 0, -.25},   // Negative long division truncates toward zero.
			{439, 319, .25, -.25}, // Opposite diagonal, same quantization.
			{460, 260, .75, .5},   // Larger offsets retain original scale.
		} {
			cfg := DefaultConfig()
			cfg.Ruleset = ruleset
			m := NewMatch(cfg)
			in := neutralInput()
			in.MouseX, in.MouseY = test.x, test.y
			m.Step(in)
			if got := m.human.v; got.X != test.wantX || got.Y != test.wantY || got.Z != 0 {
				t.Errorf("ruleset %v mouse (%v,%v): got %+v, want X=%v Y=%v", ruleset, test.x, test.y, got, test.wantX, test.wantY)
			}
		}
	}
}
