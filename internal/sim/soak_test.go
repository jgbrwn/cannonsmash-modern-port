// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

// The soak deliberately uses only Input, Step, and Snapshot to drive matches.
// In particular, it does not repair a rally by altering the ball or a player.
// The input program is deterministic, but reactive: fixed periodic inputs tend
// to leave the human waiting to serve and therefore exercise very little.
type soakInputProgram struct {
	match            int
	step             int
	servePhase       int
	serveEdges       int
	swingHeld        bool
	serveSide, serve int
	desiredServeKind int
	serveChanges     int
	serveStartKind   int
}

type soakReport struct {
	digest                    uint64
	ticks, matches, completed int
	points, serves, hits      int
	humanServes, humanHits    int
	humanServeKinds           [4]int
	bounces, netContacts      int
	maxLive, maxHumanServe    int
	maxCPUServe, maxNoPoint   int
	unfinished                int
}

var soakTargetKeys = [...]rune{'1', 'q', 'a', 'z', '5', 'v', 't', 'g', '0', 'p', ';', 'e', 'd', '4', 'c', '7', 'n'}

func soakClamp(v, low, high float64) float64 {
	return math.Max(low, math.Min(high, v))
}

func (p *soakInputProgram) next(s Snapshot) Input {
	in := Input{MouseX: 400, MouseY: 300}
	total := s.Score.Near + s.Score.Far
	if s.Ball.Status != 8 {
		// Space is meaningful only while waiting to serve. Never carry a
		// pending serve-type press into toss or ordinary rally swings.
		in.ServeType = false
	}
	in.TargetKey = soakTargetKeys[(p.step/67+p.match*3+total)%len(soakTargetKeys)]

	// Select all four serve types over successive services. Each change needs
	// a rising edge followed by a release. Swing power varies independently.
	if s.Ball.Status == 8 && s.Service == 1 && s.Ruleset == RulesetClassic066 {
		// 0.6.6 has no Space serve-type cycle. Each rising mouse-button edge
		// selects serve spin directly and gives the same fixed 2.5 m/s toss.
		if !p.swingHeld {
			switch (total + p.match) % 3 {
			case 0:
				in.Swing1 = true
				p.serveChanges = 0
			case 1:
				in.Swing2 = true
				p.serveChanges = 1
			default:
				in.Swing3 = true
				p.serveChanges = 2
			}
			p.serveEdges++
		}
	} else if s.Ball.Status == 8 && s.Service == 1 {
		if p.serve != s.Score.Near+s.Score.Far || p.serveSide != s.Service || p.servePhase < -1 {
			p.serve, p.serveSide, p.servePhase, p.serveEdges = total, s.Service, -1, 0
		}
		if p.servePhase == -1 {
			p.serveStartKind = s.Human.SwingType - ServeMin
			if p.serveStartKind < 0 || p.serveStartKind > 3 {
				p.serveStartKind = 0
			}
			p.serveChanges = (p.desiredServeKind - p.serveStartKind + 4) % 4
		}
		p.servePhase++
		serveChanges := p.serveChanges
		if p.servePhase < 2*serveChanges && p.servePhase%2 == 0 {
			in.ServeType = true
		}
		// Do not release a swing from a previous rally on the same tick as a
		// new serve toss. HumanController gives rising edges their original
		// right/middle/left priority, so a held rally edge must clear first.
		if p.servePhase >= 2*serveChanges+1 && !p.swingHeld {
			switch (total + p.match) % 3 {
			case 0:
				in.Swing1 = true
			case 1:
				in.Swing2 = true
			default:
				in.Swing3 = true
			}
			p.serveEdges++
		}
	} else {
		// Preserve swing-held state across a dead-ball countdown, but mark the
		// next waiting episode as new even when consecutive points have the
		// same server. A previous service's edge count cannot leak into it.
		p.servePhase = -2
	}

	// Follow a returnable near-side ball toward the player's endline. Unlike a
	// short lead alone, this reaches the ball before it falls out of play. The
	// racket side changes over time, producing imperfect returns without an
	// idealized test-only player or direct player-state mutation.
	desiredX, desiredY := 0.0, -TableLength/2-.2
	if s.Ball.Status == 3 && s.Ball.V.Y < 0 {
		eta := (-TableLength/2 + .05 - s.Ball.X.Y) / s.Ball.V.Y
		eta = math.Max(0, math.Min(1, eta))
		racketOffset := .28
		if (p.step/240+p.match+total)%2 != 0 {
			racketOffset = -racketOffset
		}
		desiredX = s.Ball.X.X + s.Ball.V.X*eta + racketOffset
		desiredY = s.Ball.X.Y + s.Ball.V.Y*eta + .03
	}
	desiredX = soakClamp(desiredX, -3.5, 3.5)
	desiredY = soakClamp(desiredY, -4.5, -TableLength/2+.45)
	vx := soakClamp((desiredX-s.Human.X.X)*12, -4.8, 4.8)
	vy := soakClamp((desiredY-s.Human.X.Y)*12, -4.8, 4.8)
	// Invert HumanController's mouse-to-velocity formula. Rounding makes the
	// program look like pixel input while retaining sub-pixel mouse support.
	in.MouseX = math.Round(400 + vx*80)
	in.MouseY = math.Round(300 - vy*60)

	// Automatic backswing remains enabled. It can wait at backswing=10; a
	// rising edge releases it so contact occurs nine ticks later. Also allow
	// counter zero for arrivals where automatic backswing did not yet start.
	if s.Ball.Status == 3 && s.Ball.V.Y < 0 && (s.Human.Swing == 0 || s.Human.Swing == 10) {
		eta := (s.Human.X.Y - s.Ball.X.Y) / s.Ball.V.Y
		if eta >= .07 && eta <= .18 && math.Abs(s.Human.X.X-s.Ball.X.X) < .75 {
			switch (p.step/240 + p.match + total) % 3 {
			case 0:
				in.Swing1 = true
			case 1:
				in.Swing2 = true
			default:
				in.Swing3 = true
			}
		}
	}
	p.swingHeld = in.Swing1 || in.Swing2 || in.Swing3
	p.step++
	return in
}

func soakFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func soakCheckVec3(label string, v Vec3) error {
	if !soakFinite(v.X) || !soakFinite(v.Y) || !soakFinite(v.Z) {
		return fmt.Errorf("%s is not finite: %+v", label, v)
	}
	return nil
}

func soakCheckPlayer(label string, p PlayerState) error {
	for name, v := range map[string]float64{
		"stamina": p.Stamina, "target X": p.Target.X, "target Y": p.Target.Y,
		"spin X": p.Spin.X, "spin Y": p.Spin.Y,
	} {
		if !soakFinite(v) {
			return fmt.Errorf("%s %s is not finite: %g", label, name, v)
		}
	}
	if err := soakCheckVec3(label+" position", p.X); err != nil {
		return err
	}
	if err := soakCheckVec3(label+" velocity", p.V); err != nil {
		return err
	}
	if p.Side != 1 && p.Side != -1 {
		return fmt.Errorf("%s has invalid side %d", label, p.Side)
	}
	if !validStyle(p.Style) {
		return fmt.Errorf("%s has invalid style %d", label, p.Style)
	}
	if p.Status < 1 || p.Status > 200 {
		return fmt.Errorf("%s has invalid stamina status %d (max %d)", label, p.Status, p.StatusMax)
	}
	if p.Swing < 0 || p.Swing > 200 {
		return fmt.Errorf("%s has invalid swing counter %d", label, p.Swing)
	}
	if (p.SwingType < SwingNormal || p.SwingType > SwingBlock) &&
		(p.SwingType < ServeMin || p.SwingType > ServeMax) {
		return fmt.Errorf("%s has invalid swing type %d", label, p.SwingType)
	}
	if p.SwingError < SwingPerfect || p.SwingError > SwingMiss {
		return fmt.Errorf("%s has invalid swing error %d", label, p.SwingError)
	}
	return nil
}

func soakCheckSnapshot(s Snapshot, cfg Config) error {
	if err := soakCheckVec3("ball position", s.Ball.X); err != nil {
		return err
	}
	if err := soakCheckVec3("ball velocity", s.Ball.V); err != nil {
		return err
	}
	if !soakFinite(s.Ball.Spin.X) || !soakFinite(s.Ball.Spin.Y) {
		return fmt.Errorf("ball spin is not finite: %+v", s.Ball.Spin)
	}
	// A dead ball counts down from -1 to -100 before the original reset. Only
	// the nonnegative gameplay statuses and that transient range are legal.
	if s.Ball.Status < -100 || s.Ball.Status > 8 {
		return fmt.Errorf("invalid ball status %d", s.Ball.Status)
	}
	if err := soakCheckPlayer("human", s.Human); err != nil {
		return err
	}
	if err := soakCheckPlayer("CPU", s.CPU); err != nil {
		return err
	}
	if s.Score.Near < 0 || s.Score.Far < 0 {
		return fmt.Errorf("negative score %+v", s.Score)
	}
	if s.Service != 1 && s.Service != -1 {
		return fmt.Errorf("invalid service side %d", s.Service)
	}
	for _, p := range []PlayerState{s.Human, s.CPU} {
		if s.Ruleset == RulesetClassic066 {
			if p.SwingType < SwingNormal || p.SwingType > SwingBlock {
				return fmt.Errorf("invalid Classic swing type %d", p.SwingType)
			}
		} else if p.SwingType < SwingNormal || p.SwingType > ServeMax {
			return fmt.Errorf("invalid 0.7 swing type %d", p.SwingType)
		}
	}
	if s.GameOver {
		if s.Winner != 1 && s.Winner != -1 {
			return fmt.Errorf("game over with invalid winner %d", s.Winner)
		}
		if (s.Winner == 1) != (s.Score.Near > s.Score.Far) {
			return fmt.Errorf("winner %d disagrees with score %+v", s.Winner, s.Score)
		}
		if cfg.Points == 5 {
			if s.Score.Near < 5 && s.Score.Far < 5 {
				return fmt.Errorf("five-point game ended early at %+v", s.Score)
			}
		} else if diff := s.Score.Near - s.Score.Far; (s.Score.Near < cfg.Points && s.Score.Far < cfg.Points) || diff == 0 || diff == 1 || diff == -1 {
			return fmt.Errorf("%d-point game ended without target and two-point lead: %+v", cfg.Points, s.Score)
		}
	} else if s.Winner != 0 {
		return fmt.Errorf("live game has winner %d", s.Winner)
	}
	for _, e := range s.Events {
		switch e.Kind {
		case EventPoint, EventServe, EventHit, EventGameEnd:
			if e.Side != 1 && e.Side != -1 {
				return fmt.Errorf("%s event has invalid side %d", e.Kind, e.Side)
			}
		case EventBounce, EventNet, EventReset:
		default:
			return fmt.Errorf("unknown event kind %q", e.Kind)
		}
	}
	return nil
}

func soakMix(h, v uint64) uint64 { return (h ^ v) * 1099511628211 }

func soakHashFloat(h uint64, v float64) uint64 { return soakMix(h, math.Float64bits(v)) }

func soakHashPlayer(h uint64, p PlayerState) uint64 {
	h = soakMix(h, uint64(int64(p.Side)))
	h = soakMix(h, uint64(p.Style))
	for _, v := range []float64{
		p.X.X, p.X.Y, p.X.Z, p.V.X, p.V.Y, p.V.Z, p.Target.X, p.Target.Y,
		p.Spin.X, p.Spin.Y, p.Stamina, float64(p.Status), float64(p.StatusMax),
		float64(p.Swing), float64(p.SwingType), float64(p.AfterSwing), float64(p.SwingError),
		float64(p.Power),
	} {
		h = soakHashFloat(h, v)
	}
	if p.Forehand {
		h = soakMix(h, 1)
	}
	return h
}

func soakHashSnapshot(h uint64, s Snapshot) uint64 {
	for _, v := range []float64{
		s.Ball.X.X, s.Ball.X.Y, s.Ball.X.Z, s.Ball.V.X, s.Ball.V.Y, s.Ball.V.Z,
		s.Ball.Spin.X, s.Ball.Spin.Y, float64(s.Ball.Status), float64(s.Score.Near),
		float64(s.Score.Far), float64(s.Service), float64(s.Tick),
	} {
		h = soakHashFloat(h, v)
	}
	h = soakHashPlayer(h, s.Human)
	h = soakHashPlayer(h, s.CPU)
	for _, e := range s.Events {
		for _, r := range e.Kind {
			h = soakMix(h, uint64(r))
		}
		h = soakMix(h, uint64(int64(e.Side)))
		h = soakMix(h, uint64(int64(e.Status)))
	}
	if s.Paused {
		h = soakMix(h, 1)
	}
	if s.GameOver {
		h = soakMix(h, soakMix(h, 2)^uint64(int64(s.Winner)))
	}
	return h
}

// runMatchSoak bounds both wall-clock work and the number of reconstructed
// matches. Failure to complete a game is reported, not itself considered a
// simulation failure: only active-play stalls and broken invariants fail.
func runMatchSoak(t *testing.T, cfg Config, tickBudget, matchBudget int) soakReport {
	t.Helper()
	var report soakReport
	report.digest = 1469598103934665603
	program := soakInputProgram{servePhase: -1}
	m := NewMatch(cfg)
	before := m.Snapshot()
	liveTicks, serveTicks, noPointTicks := 0, 0, 0
	previousServeSide := before.Service

	for report.ticks < tickBudget && report.matches < matchBudget {
		in := program.next(before)
		m.Step(in)
		s := m.Snapshot()
		report.ticks++
		if err := soakCheckSnapshot(s, cfg); err != nil {
			t.Fatalf("cfg %+v match %d tick %d: %v\nbefore: %+v\nafter: %+v\ninput: %+v", cfg, report.matches, report.ticks, err, before, s, in)
		}
		if s.Tick != before.Tick+1 {
			t.Fatalf("cfg %+v match %d tick %d: simulation tick %d -> %d", cfg, report.matches, report.ticks, before.Tick, s.Tick)
		}
		if s.Human.Style != cfg.NearStyle || s.CPU.Style != cfg.FarStyle {
			t.Fatalf("cfg %+v: selected styles changed to near=%v far=%v", cfg, s.Human.Style, s.CPU.Style)
		}

		pointEvents := 0
		for _, e := range s.Events {
			switch e.Kind {
			case EventPoint:
				pointEvents++
				report.points++
			case EventServe:
				if e.Speed < 0 || e.Incoming <= 0 {
					t.Fatalf("cfg %+v match %d tick %d: incomplete serve presentation metadata: %+v", cfg, report.matches, report.ticks, e)
				}
				if cfg.Ruleset == Ruleset07 && (e.SwingType < ServeMin || e.SwingType > ServeMax) {
					t.Fatalf("cfg %+v match %d tick %d: invalid 0.7 serve type: %+v", cfg, report.matches, report.ticks, e)
				}
				if cfg.Ruleset == RulesetClassic066 && (e.SwingType < SwingNormal || e.SwingType > SwingBlock) {
					t.Fatalf("cfg %+v match %d tick %d: invalid Classic serve swing: %+v", cfg, report.matches, report.ticks, e)
				}
				report.serves++
				if e.Side == 1 {
					report.humanServes++
					program.desiredServeKind = (program.desiredServeKind + 1) % 4
					kind := program.serveChanges
					if cfg.Ruleset == Ruleset07 {
						kind = s.Human.SwingType - ServeMin
					}
					if kind < 0 || kind >= len(report.humanServeKinds) {
						t.Fatalf("cfg %+v match %d tick %d: human serve has invalid scheduled type %d", cfg, report.matches, report.ticks, kind)
					}
					report.humanServeKinds[kind]++
				}
			case EventHit:
				if e.Speed <= 0 || e.Incoming <= 0 || e.SwingType < SwingNormal || e.SwingType > SwingBlock {
					t.Fatalf("cfg %+v match %d tick %d: incomplete hit presentation metadata: %+v", cfg, report.matches, report.ticks, e)
				}
				report.hits++
				if e.Side == 1 {
					report.humanHits++
				}
			case EventBounce:
				report.bounces++
			case EventNet:
				report.netContacts++
			}
		}
		dNear := s.Score.Near - before.Score.Near
		dFar := s.Score.Far - before.Score.Far
		if dNear < 0 || dFar < 0 || dNear+dFar != pointEvents || dNear > 1 || dFar > 1 {
			t.Fatalf("cfg %+v match %d tick %d: score/events mismatch: %+v -> %+v, events %+v", cfg, report.matches, report.ticks, before.Score, s.Score, s.Events)
		}
		for _, e := range s.Events {
			if e.Kind == EventPoint && ((e.Side == 1) != (dNear == 1) || (e.Side == -1) != (dFar == 1)) {
				t.Fatalf("cfg %+v match %d tick %d: point side disagrees with score: event %+v delta (%d,%d)", cfg, report.matches, report.ticks, e, dNear, dFar)
			}
		}
		if s.GameOver != before.GameOver {
			endEvents := 0
			for _, e := range s.Events {
				if e.Kind == EventGameEnd && e.Side == s.Winner {
					endEvents++
				}
			}
			if s.GameOver && endEvents != 1 {
				t.Fatalf("cfg %+v match %d: game end has %d matching events: %+v", cfg, report.matches, endEvents, s.Events)
			}
		}

		// A non-idle ball cannot remain in one uninterrupted flight episode for
		// twelve simulated seconds. Hits and serves start a new episode. Legal
		// rallies may continue indefinitely and are not bounded by this check.
		if s.Ball.Status >= 0 && s.Ball.Status != 8 {
			liveTicks++
			for _, e := range s.Events {
				if e.Kind == EventHit || e.Kind == EventServe {
					liveTicks = 0
				}
			}
			if liveTicks > report.maxLive {
				report.maxLive = liveTicks
			}
			if liveTicks > 1200 {
				t.Fatalf("cfg %+v match %d tick %d: live ball made no hit/serve progress for %d ticks: %+v", cfg, report.matches, report.ticks, liveTicks, s)
			}
		} else {
			liveTicks = 0
		}

		if s.Ball.Status == 8 {
			if previousServeSide != s.Service {
				serveTicks = 0
			}
			serveTicks++
			if s.Service == 1 {
				if serveTicks > report.maxHumanServe {
					report.maxHumanServe = serveTicks
				}
				// This is not an idle-match completion assertion: after an edge
				// the toss must start immediately, even when swingHeld requires
				// a release tick before the edge can be delivered.
				if serveTicks > 120 {
					t.Fatalf("cfg %+v match %d tick %d: driven human service stuck for %d ticks after %d input edges: %+v", cfg, report.matches, report.ticks, serveTicks, program.serveEdges, s)
				}
			} else {
				if serveTicks > report.maxCPUServe {
					report.maxCPUServe = serveTicks
				}
				if serveTicks > 2000 {
					t.Fatalf("cfg %+v match %d tick %d: CPU service made no progress for %d ticks: %+v", cfg, report.matches, report.ticks, serveTicks, s)
				}
			}
		} else {
			serveTicks = 0
		}
		previousServeSide = s.Service

		if pointEvents == 0 {
			noPointTicks++
			if noPointTicks > report.maxNoPoint {
				report.maxNoPoint = noPointTicks
			}
		} else {
			noPointTicks = 0
		}
		report.digest = soakHashSnapshot(report.digest, s)
		before = s

		if s.GameOver {
			report.completed++
			report.matches++
			// Match.Step intentionally freezes on game over; the host owns the
			// replacement. Verify that contract once before resetting instead of
			// continuing to feed inputs into an immutable finished match.
			frozen := m.Snapshot()
			m.Step(Input{MouseX: 799, MouseY: 599, Swing1: true, ServeType: true})
			after := m.Snapshot()
			if after.Tick != frozen.Tick || after.Score != frozen.Score || after.Ball != frozen.Ball ||
				after.Human.Status != frozen.Human.Status || after.CPU.Status != frozen.CPU.Status {
				t.Fatalf("cfg %+v match %d: game-over state advanced: before %+v after %+v", cfg, report.matches, frozen, after)
			}
			if report.matches < matchBudget && report.ticks < tickBudget {
				m = NewMatch(cfg)
				before = m.Snapshot()
				program.match++
				program.servePhase = -1
				program.serveEdges = 0
				program.serve, program.serveSide = -1, 0
				program.swingHeld = false
				liveTicks, serveTicks, noPointTicks = 0, 0, 0
				previousServeSide = before.Service
			}
		}
	}
	if !before.GameOver && report.matches < matchBudget && report.ticks == tickBudget {
		report.unfinished = 1
	}
	if report.points == 0 || report.serves == 0 || report.humanServes == 0 || report.humanHits == 0 {
		t.Fatalf("cfg %+v: driven soak did not exercise both sides: %+v", cfg, report)
	}
	return report
}

func TestLongMatchSoak(t *testing.T) {
	var total soakReport
	for near := StylePenAttack; near <= StyleShakeCut; near++ {
		for far := StylePenAttack; far <= StyleShakeCut; far++ {
			for _, points := range []int{5, 11, 21} {
				cfg := DefaultConfig()
				cfg.NearStyle, cfg.FarStyle, cfg.Points = near, far, points
				cfg.Seed = int64(0x50AC + int(near)*1000 + int(far)*100 + points)
				t.Run(fmt.Sprintf("near%d_far%d_%dpoints", near, far, points), func(t *testing.T) {
					r := runMatchSoak(t, cfg, 100000, 3)
					t.Logf("ticks=%d matches=%d completed=%d unfinished=%d points=%d serves=%d humanServes=%d humanServeKinds=%v hits=%d humanHits=%d bounces=%d net=%d maxLive=%d humanServeWait=%d cpuServeWait=%d maxNoPoint=%d digest=%016x",
						r.ticks, r.matches+1, r.completed, r.unfinished, r.points, r.serves, r.humanServes, r.humanServeKinds, r.hits, r.humanHits, r.bounces, r.netContacts, r.maxLive, r.maxHumanServe, r.maxCPUServe, r.maxNoPoint, r.digest)
					total.ticks += r.ticks
					total.completed += r.completed
					total.points += r.points
					total.serves += r.serves
					total.humanServes += r.humanServes
					total.hits += r.hits
					total.humanHits += r.humanHits
					total.unfinished += r.unfinished
					for i, n := range r.humanServeKinds {
						total.humanServeKinds[i] += n
					}
					if r.maxLive > total.maxLive {
						total.maxLive = r.maxLive
					}
					if r.maxHumanServe > total.maxHumanServe {
						total.maxHumanServe = r.maxHumanServe
					}
					if r.maxCPUServe > total.maxCPUServe {
						total.maxCPUServe = r.maxCPUServe
					}
					if r.maxNoPoint > total.maxNoPoint {
						total.maxNoPoint = r.maxNoPoint
					}
				})
			}
		}
	}
	// Keep this at matrix scope, not per subtest: short five-point games may
	// not contain every serve kind, but a schedule that silently stops using a
	// kind everywhere would no longer provide the intended long-match coverage.
	if DefaultConfig().Ruleset == Ruleset07 {
		for kind, count := range total.humanServeKinds {
			if count == 0 {
				t.Errorf("human serve type %d was never completed; schedule coverage=%v", ServeMin+kind, total.humanServeKinds)
			}
		}
	}
	t.Logf("matrix totals: ticks=%d completed=%d unfinished=%d points=%d serves=%d humanServes=%d humanServeKinds=%v hits=%d humanHits=%d maxLive=%d maxHumanServe=%d maxCPUServe=%d maxNoPoint=%d",
		total.ticks, total.completed, total.unfinished, total.points, total.serves, total.humanServes, total.humanServeKinds, total.hits, total.humanHits, total.maxLive, total.maxHumanServe, total.maxCPUServe, total.maxNoPoint)
}

func TestClassicLongMatchSoak(t *testing.T) {
	var total soakReport
	for near := StylePenAttack; near <= StyleShakeCut; near++ {
		for far := StylePenAttack; far <= StyleShakeCut; far++ {
			cfg := DefaultConfig()
			cfg.Ruleset = RulesetClassic066
			cfg.NearStyle, cfg.FarStyle = near, far
			cfg.Seed = int64(0xC1A55 + int(near)*1000 + int(far)*100)
			t.Run(fmt.Sprintf("near%d_far%d", near, far), func(t *testing.T) {
				r := runMatchSoak(t, cfg, 30000, 1)
				total.ticks += r.ticks
				total.hits += r.hits
				total.humanHits += r.humanHits
				total.humanServes += r.humanServes
				for i, n := range r.humanServeKinds[:3] {
					total.humanServeKinds[i] += n
				}
				t.Logf("ticks=%d completed=%d unfinished=%d points=%d serves=%d humanServes=%d humanServeButtons=%v hits=%d humanHits=%d digest=%016x", r.ticks, r.completed, r.unfinished, r.points, r.serves, r.humanServes, r.humanServeKinds[:3], r.hits, r.humanHits, r.digest)
			})
		}
	}
	for button, count := range total.humanServeKinds[:3] {
		if count == 0 {
			t.Errorf("Classic serve button %d was never completed; coverage=%v", button+1, total.humanServeKinds[:3])
		}
	}
	t.Logf("Classic matrix totals: ticks=%d humanServes=%d humanServeButtons=%v hits=%d humanHits=%d", total.ticks, total.humanServes, total.humanServeKinds[:3], total.hits, total.humanHits)
}

func TestLongMatchSoakDeterministicReplay(t *testing.T) {
	for style := StylePenAttack; style <= StyleShakeCut; style++ {
		for _, points := range []int{5, 11, 21} {
			cfg := DefaultConfig()
			cfg.NearStyle, cfg.FarStyle, cfg.Points = style, style, points
			cfg.Seed = int64(0xD37E + int(style)*100 + points)
			t.Run(fmt.Sprintf("style%d_%dpoints", style, points), func(t *testing.T) {
				a := runMatchSoak(t, cfg, 6000, 2)
				b := runMatchSoak(t, cfg, 6000, 2)
				if a.digest != b.digest || a.ticks != b.ticks || a.completed != b.completed || a.points != b.points {
					t.Fatalf("long replay diverged:\nfirst:  %+v\nsecond: %+v", a, b)
				}
			})
		}
	}
}

func TestPresentationPreferencesCannotAffectSimulation(t *testing.T) {
	// Quality/camera/trail/model choices intentionally live outside Config.
	// Prove that only match/style/level settings participate in a replay.
	cfg := DefaultConfig()
	cfg.Seed = 0xBEEF
	cfg.NearStyle, cfg.FarStyle = StylePenDrive, StyleShakeCut
	a, b := NewMatch(cfg), NewMatch(cfg)
	for i := 0; i < 1000; i++ {
		in := neutralInput()
		in.MouseX = 400 + float64(i%51)
		in.MouseY = 300 - float64(i%37)
		in.Swing3 = i%120 == 2
		a.Step(in)
		b.Step(in)
		if !reflect.DeepEqual(a.Snapshot(), b.Snapshot()) {
			t.Fatalf("identical match configs diverged at tick %d", i)
		}
	}
}

func TestIdleMatchSoakIsDiagnostic(t *testing.T) {
	for style := StylePenAttack; style <= StyleShakeCut; style++ {
		for _, points := range []int{5, 11, 21} {
			cfg := DefaultConfig()
			cfg.NearStyle, cfg.FarStyle, cfg.Points = style, style, points
			cfg.Seed = int64(0x1D1E + int(style)*100 + points)
			m := NewMatch(cfg)
			for i := 0; i < 3000; i++ {
				m.Step(neutralInput())
				s := m.Snapshot()
				if err := soakCheckSnapshot(s, cfg); err != nil {
					t.Fatalf("cfg %+v idle tick %d: %v; snapshot %+v", cfg, i+1, err, s)
				}
			}
			s := m.Snapshot()
			// Waiting forever for the initial human serve is valid original
			// behavior. Record it, but do not turn idle non-completion into a
			// flaky assertion that every match must finish.
			t.Logf("cfg style=%d points=%d idleTicks=3000 gameOver=%v score=%+v ballStatus=%d service=%d",
				style, points, s.GameOver, s.Score, s.Ball.Status, s.Service)
		}
	}
}
