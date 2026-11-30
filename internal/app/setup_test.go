package app

import (
	"testing"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

func TestMatchSetupWrapsOriginalModesAndStyles(t *testing.T) {
	s := defaultMatchSetup()
	if s.ruleset != sim.RulesetClassic066 {
		t.Fatal("new desktop setup must default to Classic")
	}
	s.change(0, 1)
	if s.ruleset != sim.Ruleset07 {
		t.Fatal("ruleset did not select the 0.7 snapshot")
	}
	s.change(0, -1)
	if s.ruleset != sim.RulesetClassic066 {
		t.Fatal("ruleset did not return to Classic")
	}
	for _, want := range []int{21, 5, 11} {
		s.change(1, 1)
		if s.points != want {
			t.Fatalf("points=%d want %d", s.points, want)
		}
	}
	s.change(1, -1)
	if s.points != 5 {
		t.Fatal("points do not wrap backward")
	}
	for i, want := range []sim.Level{sim.LevelNormal, sim.LevelHard, sim.LevelTsuborish, sim.LevelEasy} {
		s.change(2, 1)
		if s.level != want {
			t.Fatalf("level %d=%v want %v", i, s.level, want)
		}
	}
	s.change(3, -1)
	if s.nearStyle != sim.StyleShakeCut {
		t.Fatal("human style does not wrap backward")
	}
	s.change(4, 1)
	if s.farStyle != sim.StylePenDrive {
		t.Fatal("opponent style does not change")
	}
}
