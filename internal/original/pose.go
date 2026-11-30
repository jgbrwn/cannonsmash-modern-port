// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package original

import (
	"fmt"
	"math"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

const (
	neckOriginZ = 1.30
	waistY      = -0.16
	waistZ      = 0.77
	thighLength = 0.396
	shinLength  = 0.430
	footSize    = 0.15
	bodyLength  = 0.539
)

// DrawPart is one original mesh with its complete original-world transform.
type DrawPart struct {
	Part      int
	Transform Matrix
}

type Pose struct {
	Parts []DrawPart
}

// PlayerState is accepted directly to avoid conversions in render. The scalar
// Draw API remains useful for tests and non-sim callers.
func (m *Model) EvaluatePlayer(p sim.PlayerState) (Pose, error) {
	return m.Evaluate(Vec3{X: p.X.X, Y: p.X.Y, Z: p.X.Z}, p.Side, p.Swing, p.SwingType, p.Forehand, Vec3{X: p.Target.X, Y: p.Target.Y})
}

func clipFor(swingType int, forehand bool) string {
	fore := forehand
	if swingType >= sim.ServeMin {
		fore = true
	}
	switch swingType {
	case sim.SwingNormal, sim.ServeNormal:
		if fore {
			return "Fnormal"
		}
		return "Bnormal"
	case sim.SwingPoke, sim.ServePoke:
		if fore {
			return "Fpeck"
		}
		return "Bpeck"
	case sim.SwingSmash:
		if fore {
			return "Fsmash"
		}
		return "Bnormal" // original has no Bsmash
	case sim.SwingDrive:
		if fore {
			return "Fdrive"
		}
		return "Bnormal" // original has no Bdrive
	case sim.SwingCut:
		if fore {
			return "Fcut"
		}
		return "Bcut"
	case sim.ServeSide1, sim.ServeSide2:
		return "Fnormal" // missing FSpeck/FSside directories in original snapshot
	default:
		if fore {
			return "Fnormal"
		}
		return "Bnormal"
	}
}

// Evaluate renders without a body offset. Use EvaluatePlayerDiff with the
// read-only sim.Visual projection for PlayerView's hit-point reach animation.
// Serve height offsets are applied exactly where PlayerView did.
func (m *Model) Evaluate(position Vec3, side int, swing int, swingType int, forehand bool, target Vec3) (Pose, error) {
	return m.EvaluateFrame(position, side, float64(swing), swingType, forehand, target, Vec3{})
}

// EvaluatePlayerDiff applies the visual-only PlayerView m_diff projection.
// The offset is deliberately not part of PlayerState or gameplay collisions.
func (m *Model) EvaluatePlayerDiff(p sim.PlayerState, diff sim.BodyOffset) (Pose, error) {
	return m.EvaluateFrame(Vec3{X: p.X.X, Y: p.X.Y, Z: p.X.Z}, p.Side, float64(p.Swing), p.SwingType, p.Forehand, Vec3{X: p.Target.X, Y: p.Target.Y}, Vec3(diff))
}

// EvaluateFrame additionally permits fractional source-track sampling. Integer
// simulation ticks should use Evaluate; this exists to test original lerp parity.
func (m *Model) EvaluateFrame(position Vec3, side int, swing float64, swingType int, forehand bool, target, diff Vec3) (Pose, error) {
	if m == nil {
		return Pose{}, fmt.Errorf("nil original model")
	}
	if math.IsNaN(swing) || math.IsInf(swing, 0) {
		return Pose{}, fmt.Errorf("invalid swing %v", swing)
	}
	clipName := clipFor(swingType, forehand)
	clip := m.Clips[clipName]
	if clip == nil {
		return Pose{}, fmt.Errorf("animation clip %s is not loaded", clipName)
	}
	// Frame zero is the idle pose. Original serve counters run to 150/200,
	// while every available clip has only 50 frames. Reading beyond that array
	// was undefined in C++; hold its last authored pose instead of disappearing
	// or sampling unrelated memory. This is a bounded presentation adaptation.
	frame := math.Min(swing, FrameCount-1)
	if frame < 0 || frame >= FrameCount {
		return Pose{}, fmt.Errorf("swing %v gives frame %v outside [0,%d)", swing, frame, FrameCount)
	}
	if diff.X > .3 {
		diff.X = .3
	} else if diff.X < -0.3 {
		diff.X = -.3
	}
	if diff.Y > .3 {
		diff.Y = .3
	} else if diff.Y < -0.3 {
		diff.Y = -.3
	}
	if swingType == sim.ServeSide1 {
		diff.Z = .15
	} else if swingType == sim.ServeSide2 {
		switch {
		case swing > 60 && swing <= 100:
			diff.Z = -(swing - 60) * .01
		case swing > 100 && swing <= 120:
			diff.Z = -.4
		case swing > 120 && swing <= 160:
			diff.Z = -.4 + (swing-120)*.01
		}
	}
	zWaistDiff := bodyIK(&diff)
	// PlayerView::DrawPlayer translates to (X-0.3*side, Y, 0). PlayerState.X.Z
	// (normally 1.4) is gameplay eye/ball state, not model root elevation.
	base := Translation(Vec3{X: position.X - .3*float64(side), Y: position.Y})
	base = base.Mul(rotateZ(-math.Atan2(target.X-position.X, target.Y-position.Y)))
	base = base.Mul(Translation(diff))
	center := clip.Center[int(frame)]
	root := base.Mul(center)
	pose := Pose{Parts: make([]DrawPart, 0, PartCount)}
	add := func(part int, transform Matrix) { pose.Parts = append(pose.Parts, DrawPart{part, transform}) }
	joint := func(parent Matrix, part int) (Matrix, error) {
		t := clip.Tracks[part]
		if t == nil {
			return Matrix{}, fmt.Errorf("clip %s missing %s track", clipName, PartNames[part])
		}
		q, err := t.sample(frame)
		if err != nil {
			return Matrix{}, fmt.Errorf("%s %s: %w", clipName, PartNames[part], err)
		}
		return parent.Mul(q.Matrix(t.Origin)), nil
	}
	var err error
	chest, err := joint(root, Chest)
	if err != nil {
		return Pose{}, err
	}
	add(Chest, chest)
	head, err := joint(chest, Head)
	if err != nil {
		return Pose{}, err
	}
	add(Head, head)
	rs, err := joint(chest, RShoulder)
	if err != nil {
		return Pose{}, err
	}
	add(RShoulder, rs)
	add(RArm, rs)
	re, err := joint(rs, RElbow)
	if err != nil {
		return Pose{}, err
	}
	add(RElbow, re)
	add(RForearm, re)
	rh, err := joint(re, RHand)
	if err != nil {
		return Pose{}, err
	}
	add(RHand, rh)
	add(Racket, rh)
	ls, err := joint(chest, LShoulder)
	if err != nil {
		return Pose{}, err
	}
	add(LShoulder, ls)
	add(LArm, ls)
	le, err := joint(ls, LElbow)
	if err != nil {
		return Pose{}, err
	}
	add(LElbow, le)
	add(LForearm, le)
	add(LHand, le)
	hip, err := joint(root, Hip)
	if err != nil {
		return Pose{}, err
	}
	add(Hip, hip)
	legRoot := hip.Mul(Translation(Vec3{Y: .159459, Z: -1.010000 - diff.Z}))
	for _, right := range []bool{true, false} {
		sign := 1.0
		if !right {
			sign = -1
		}
		// This is intentionally NOT the R* mesh set for the anatomical right
		// leg. Original legIK renders hard-coded parts 17/18/19 on both calls,
		// i.e. Lthigh/Lshin/Lfoot. Those files contain the complete shoe/leg
		// geometry; the unused Rfoot01.dat is a thin incompatible strip.
		first, second, third := LThigh, LShin, LFoot
		hipPoint := Vec3{X: .1*sign + diff.X, Y: waistY, Z: waistZ + zWaistDiff}
		toe := Vec3{X: .25 * sign}
		legParts := legIK(legRoot, hipPoint, toe)
		add(first, legParts[0])
		add(second, legParts[1])
		add(third, legParts[2])
	}
	return pose, nil
}

func bodyIK(diff *Vec3) float64 {
	legLength := thighLength + shinLength + footSize
	if neckOriginZ+diff.Z > bodyLength+legLength {
		diff.Z = bodyLength + legLength - neckOriginZ
	}
	return diff.Z
}

// legIK ports partsmotion::legIK. Vector updates use the original affine
// helpers; matrix updates use glRotatef(-angle). These are opposite signs in
// this package's conventional column-vector matrices. See leg_golden_test.go
// for values recorded from the original C++ renderer, not a derived harness.
func legIK(root Matrix, hip, toe Vec3) [3]Matrix {
	var knee, heel, heel2, toe2 Vec3
	localToe := toe.sub(hip)
	local := Translation(hip)
	rot1 := 0.0
	if localToe.Z != 0 {
		rot1 = -math.Atan2(localToe.X, localToe.Z)
	}
	local = local.Mul(rotateY(-rot1))
	localToe = rotateY(rot1).TransformPoint(localToe)
	if localToe.Y < 0 {
		localToe.Y = -localToe.Y
		rot1 += math.Pi
	}
	rot2 := 0.0
	if math.Hypot(localToe.Y-footSize, localToe.Z) < thighLength+shinLength {
		heel = Vec3{Y: localToe.Y - footSize, Z: localToe.Z}
		if heel.Z != 0 {
			rot2 = math.Atan2(heel.Y, heel.Z)
		}
		local = local.Mul(rotateX(-rot2))
		toe2 = rotateX(rot2).TransformPoint(localToe)
		heel2 = Vec3{Z: math.Hypot(heel.Y, heel.Z)}
		if heel2.Z != 0 {
			knee.Z = (thighLength*thighLength - shinLength*shinLength + heel2.Z*heel2.Z) / (2 * heel2.Z)
		}
		if v := thighLength*thighLength - knee.Z*knee.Z; v >= 0 {
			knee.Y = math.Sqrt(v)
		}
	} else {
		if localToe.Z != 0 {
			rot2 = math.Atan2(localToe.Y, localToe.Z)
		}
		local = local.Mul(rotateX(-rot2))
		toe2 = Vec3{Z: math.Hypot(localToe.Y, localToe.Z)}
		if toe2.Z != 0 {
			heel2.Z = ((thighLength+shinLength)*(thighLength+shinLength) - footSize*footSize + toe2.Z*toe2.Z) / (2 * toe2.Z)
		}
		if v := (thighLength+shinLength)*(thighLength+shinLength) - heel2.Z*heel2.Z; v >= 0 {
			heel2.Y = -math.Sqrt(v)
		}
		knee.Y = heel2.Y * thighLength / (thighLength + shinLength)
		knee.Z = heel2.Z * thighLength / (thighLength + shinLength)
	}
	rot3 := 0.0
	if knee.Z != 0 {
		rot3 = math.Atan2(knee.Y, knee.Z)
	}
	knee = rotateX(rot3).TransformPoint(knee)
	heel2 = rotateX(rot3).TransformPoint(heel2)
	toe2 = rotateX(rot3).TransformPoint(toe2)
	local = local.Mul(rotateX(-rot3))
	thigh := root.Mul(local)
	local = local.Mul(Translation(knee))
	heel2 = heel2.sub(knee)
	toe2 = toe2.sub(knee)
	rot4 := 0.0
	if heel2.Z != 0 {
		rot4 = math.Atan2(heel2.Y, heel2.Z)
	}
	heel2 = rotateX(rot4).TransformPoint(heel2)
	toe2 = rotateX(rot4).TransformPoint(toe2)
	local = local.Mul(rotateX(-rot4))
	shin := root.Mul(local)
	local = local.Mul(Translation(heel2))
	toe2 = toe2.sub(heel2)
	rot5 := 0.0
	if toe2.Z != 0 {
		rot5 = math.Atan2(toe2.Y, toe2.Z)
	}
	local = local.Mul(rotateX(-rot5))
	foot := root.Mul(local)
	return [3]Matrix{thigh, shin, foot}
}
