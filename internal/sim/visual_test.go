// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package sim

import (
	"reflect"
	"testing"
)

func TestVisualReachProjectionIsReadOnly(t *testing.T) {
	m := NewMatch(DefaultConfig())
	// A status-3 ball approaching the near player during the original
	// backswing-to-contact interval. Prediction must never consume the match
	// RNG or affect the next real tick.
	m.ball = ball{x: Vec3{X: .9, Y: -1.1, Z: 1.05}, v: Vec3{Y: -2}, status: 3}
	m.human.swing = 12
	m.human.swingType = SwingNormal
	m.human.forehand = true
	before := *m
	before.ball = m.ball
	before.human = &player{}
	*before.human = *m.human
	before.cpu = &player{}
	*before.cpu = *m.cpu
	beforeRNG := *m.rng

	first := m.Visual()
	second := m.Visual()
	if first != second {
		t.Fatalf("visual projection not deterministic: %+v != %+v", first, second)
	}
	if first.Human.X != .3 || first.Human.Y < -.3-1e-12 || first.Human.Y > .3+1e-12 {
		t.Fatalf("original XY clamp not applied: %+v", first.Human)
	}
	if m.ball != before.ball || *m.rng != beforeRNG || !reflect.DeepEqual(*m.human, *before.human) || !reflect.DeepEqual(*m.cpu, *before.cpu) {
		t.Fatal("visual projection mutated live simulation")
	}
	clone := NewMatch(DefaultConfig())
	clone.ball = m.ball
	clone.human.swing, clone.human.swingType, clone.human.forehand = 12, SwingNormal, true
	m.Step(neutralInput())
	clone.Step(neutralInput())
	if !reflect.DeepEqual(m.Snapshot(), clone.Snapshot()) {
		t.Fatal("calling Visual changed subsequent match")
	}
}

func TestVisualReachWindowAndDecayAreSeparate(t *testing.T) {
	m := NewMatch(DefaultConfig())
	m.human.swing = 0
	if got := m.Visual().Human; got != (BodyOffset{}) {
		t.Fatalf("idle body offset should be zero: %+v", got)
	}
	m.human.swing = 20
	if got := m.Visual().Human; got != (BodyOffset{}) {
		t.Fatalf("body projection ends at contact: %+v", got)
	}
	// The view persists m_diff and multiplies it by .95 after swingEnd. This
	// method deliberately returns no historical view state; renderer owns it.
}
