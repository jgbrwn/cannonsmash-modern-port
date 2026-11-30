// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package original

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/jgbrwn/cannonsmash-modern-port/assets"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

func loadTestModel(t *testing.T) *Model {
	t.Helper()
	m, err := LoadFromDirectory(filepath.Join("..", "..", "assets", "Parts"))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestShippedRuntimeSetLoads(t *testing.T) {
	m := loadTestModel(t)
	points, faces, triangles := 0, 0, 0
	for i, mesh := range m.Meshes {
		if mesh == nil {
			t.Fatalf("missing mesh %d", i)
		}
		points += len(mesh.Points)
		faces += len(mesh.Faces)
		for _, f := range mesh.Faces {
			triangles += f.Count - 2
			for k := 0; k < f.Count; k++ {
				if f.Normals[k].length() < .999999 {
					t.Fatalf("unnormalized %s face normal", PartNames[i])
				}
			}
		}
	}
	if points != 682 || faces != 903 || triangles != 1158 {
		t.Fatalf("audit mismatch: points=%d faces=%d triangles=%d", points, faces, triangles)
	}
	if len(m.Clips) != 8 {
		t.Fatalf("clips=%d", len(m.Clips))
	}
	for name, clip := range m.Clips {
		if len(clip.Center) != 50 {
			t.Fatalf("%s center frames=%d", name, len(clip.Center))
		}
		for _, part := range animatedParts {
			if len(clip.Tracks[part].Frames) != 50 {
				t.Fatalf("%s %s track", name, PartNames[part])
			}
		}
	}
}

func partTransform(t *testing.T, p Pose, part int) Matrix {
	t.Helper()
	for _, v := range p.Parts {
		if v.Part == part {
			return v.Transform
		}
	}
	t.Fatalf("part %s absent", PartNames[part])
	return Matrix{}
}

func TestAllClipsAllIntegerFramesProduceTwentyParts(t *testing.T) {
	m := loadTestModel(t)
	cases := []struct {
		typ  int
		fore bool
		clip string
	}{{sim.SwingNormal, true, "Fnormal"}, {sim.SwingNormal, false, "Bnormal"}, {sim.SwingDrive, true, "Fdrive"}, {sim.SwingCut, true, "Fcut"}, {sim.SwingCut, false, "Bcut"}, {sim.SwingPoke, true, "Fpeck"}, {sim.SwingPoke, false, "Bpeck"}, {sim.SwingSmash, true, "Fsmash"}}
	for _, tc := range cases {
		for swing := 1; swing <= 50; swing++ {
			p, err := m.Evaluate(Vec3{}, 1, swing, tc.typ, tc.fore, Vec3{Y: 1})
			if err != nil {
				t.Fatalf("%s swing %d: %v", tc.clip, swing, err)
			}
			if len(p.Parts) != 20 {
				t.Fatalf("%s swing %d: %d parts", tc.clip, swing, len(p.Parts))
			}
			for _, part := range p.Parts {
				for row := 0; row < 4; row++ {
					for col := 0; col < 4; col++ {
						v := part.Transform.V[row][col]
						if math.IsNaN(v) || math.IsInf(v, 0) {
							t.Fatalf("%s swing %d %s nonfinite", tc.clip, swing, PartNames[part.Part])
						}
					}
				}
			}
		}
	}
	if p, err := m.Evaluate(Vec3{}, 1, 0, sim.SwingNormal, true, Vec3{Y: 1}); err != nil || len(p.Parts) != 20 {
		t.Fatalf("idle swing 0 must render frame zero: parts=%d err=%v", len(p.Parts), err)
	}
	if _, err := m.Evaluate(Vec3{}, 1, -1, sim.SwingNormal, true, Vec3{Y: 1}); err == nil {
		t.Fatal("negative swing should fail")
	}
	for _, swing := range []float64{math.NaN(), math.Inf(1)} {
		if _, err := m.EvaluateFrame(Vec3{}, 1, swing, sim.SwingNormal, true, Vec3{Y: 1}, Vec3{}); err == nil {
			t.Fatalf("swing %v should fail", swing)
		}
	}
	// Long original serves retain the final authored pose after frame 49.
	for _, swing := range []int{50, 80, 120, 160, 199} {
		p, err := m.Evaluate(Vec3{}, 1, swing, sim.ServeSide2, true, Vec3{Y: 1})
		if err != nil || len(p.Parts) != PartCount {
			t.Fatalf("long serve swing %d disappeared: parts=%d err=%v", swing, len(p.Parts), err)
		}
	}
}

func TestHierarchyUsesNestedArmAndSeparateHip(t *testing.T) {
	m := loadTestModel(t)
	swing := 9
	p, err := m.Evaluate(Vec3{}, 1, swing, sim.SwingNormal, true, Vec3{Y: 1})
	if err != nil {
		t.Fatal(err)
	}
	clip := m.Clips["Fnormal"]
	frame := swing
	root := Translation(Vec3{X: -.3}).Mul(rotateZ(0)).Mul(clip.Center[frame])
	chest := root.Mul(clip.Tracks[Chest].Frames[frame].Matrix(clip.Tracks[Chest].Origin))
	rs := chest.Mul(clip.Tracks[RShoulder].Frames[frame].Matrix(clip.Tracks[RShoulder].Origin))
	re := rs.Mul(clip.Tracks[RElbow].Frames[frame].Matrix(clip.Tracks[RElbow].Origin))
	rh := re.Mul(clip.Tracks[RHand].Frames[frame].Matrix(clip.Tracks[RHand].Origin))
	want := map[int]Matrix{Chest: chest, RShoulder: rs, RArm: rs, RElbow: re, RForearm: re, RHand: rh, Racket: rh}
	for part, w := range want {
		got := partTransform(t, p, part)
		if got.V != w.V {
			t.Fatalf("%s transform mismatch\ngot %+v\nwant %+v", PartNames[part], got, w)
		}
	}
	hip := partTransform(t, p, Hip)
	if hip.V == chest.V {
		t.Fatal("hip incorrectly parented to chest")
	}
	if partTransform(t, p, LHand).V == rh.V {
		t.Fatal("left hand incorrectly follows right hand")
	}
}

func TestPlayerViewPlacementAndTargetRotation(t *testing.T) {
	m := loadTestModel(t)
	p, err := m.Evaluate(Vec3{X: 2, Y: -1.5}, 1, 1, sim.SwingNormal, true, Vec3{X: 2, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	// Target directly +Y gives identity yaw and world placement x-0.3*side.
	center := m.Clips["Fnormal"].Center[0]
	want := Translation(Vec3{X: 1.7, Y: -1.5}).Mul(center)
	if partTransform(t, p, Chest).TransformPoint(Vec3{}) != want.Mul(m.Clips["Fnormal"].Tracks[Chest].Frames[0].Matrix(m.Clips["Fnormal"].Tracks[Chest].Origin)).TransformPoint(Vec3{}) {
		t.Fatal("world placement mismatch")
	}
	p, err = m.EvaluatePlayer(sim.PlayerState{X: sim.Vec3{X: 1, Y: 2}, Side: 1, Swing: 1, Target: sim.Vec2{X: 2, Y: 2}})
	if err != nil {
		t.Fatal(err)
	}
	// Target +X gives -atan2(1,0), so local +Y maps to +X.
	chest := partTransform(t, p, Chest)
	localY := chest.TransformDirection(Vec3{Y: 1})
	if localY.X <= 0 {
		t.Fatalf("target yaw wrong: %+v", localY)
	}
}

func TestProceduralLegSegmentLengths(t *testing.T) {
	m := loadTestModel(t)
	for _, swing := range []int{1, 10, 20, 35, 50} {
		p, err := m.Evaluate(Vec3{}, 1, swing, sim.SwingNormal, true, Vec3{Y: 1})
		if err != nil {
			t.Fatal(err)
		}
		// Original legIK draws the same part indices for both anatomical legs.
		for _, leg := range [][]DrawPart{p.Parts[14:17], p.Parts[17:20]} {
			if leg[0].Part != LThigh || leg[1].Part != LShin || leg[2].Part != LFoot {
				t.Fatalf("leg uses incompatible R* strip meshes: %+v", leg)
			}
			h := leg[0].Transform.TransformPoint(Vec3{})
			k := leg[1].Transform.TransformPoint(Vec3{})
			a := leg[2].Transform.TransformPoint(Vec3{})
			if d := k.sub(h).length(); math.Abs(d-thighLength) > 2e-8 {
				t.Errorf("swing %d thigh length %g", swing, d)
			}
			if d := a.sub(k).length(); math.Abs(d-shinLength) > 2e-8 {
				t.Errorf("swing %d shin length %g", swing, d)
			}
		}
	}
}

func TestLegUsesOriginalCompleteShoeAtFloor(t *testing.T) {
	m := loadTestModel(t)
	p, err := m.Evaluate(Vec3{}, 1, 0, sim.SwingNormal, true, Vec3{Y: 1})
	if err != nil {
		t.Fatal(err)
	}
	// Original renderparts(19), first leg: source vertex is Lfoot point 1
	// (the second corner of polygon zero), not the thin Rfoot strip.
	v := m.Meshes[LFoot].Points[1]
	got := p.Parts[16].Transform.TransformPoint(v)
	want := Vec3{X: -.007695133, Y: -.167919964, Z: .057025000}
	if got.sub(want).length() > 2e-6 {
		t.Fatalf("original right shoe vertex got %+v want %+v", got, want)
	}
}

func TestRequiredAssetCountAndBytes(t *testing.T) {
	root := filepath.Join("..", "..", "assets", "Parts")
	counts := map[string]int{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			counts[filepath.Ext(path)]++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if counts[".dat"] != 20 || counts[".affine"] != 8 || counts[".quaternion"] != 64 {
		t.Fatalf("runtime counts: %v", counts)
	}
}

func TestBodyOffsetIsVisualTranslation(t *testing.T) {
	m := loadTestModel(t)
	state := sim.PlayerState{Side: 1, Swing: 12, Target: sim.Vec2{Y: 1}}
	plain, err := m.EvaluatePlayer(state)
	if err != nil {
		t.Fatal(err)
	}
	diff := sim.BodyOffset{X: .1, Y: -.05}
	reached, err := m.EvaluatePlayerDiff(state, diff)
	if err != nil {
		t.Fatal(err)
	}
	for i := range plain.Parts[:14] {
		want := plain.Parts[i].Transform.TransformPoint(Vec3{})
		got := reached.Parts[i].Transform.TransformPoint(Vec3{})
		if got.sub(want.add(Vec3(diff))).length() > 1e-10 {
			t.Fatalf("upper-body part %s offset got %+v want %+v", PartNames[plain.Parts[i].Part], got, want)
		}
	}
	// m_diff reaches the original procedural IK. It is not a rigid foot
	// translation: vertical reach can lift/rotate feet, as the source does.
	if reached.Parts[16].Transform == plain.Parts[16].Transform ||
		reached.Parts[19].Transform == plain.Parts[19].Transform {
		t.Fatal("body offset failed to reach original procedural leg IK")
	}
}

func TestPlayerModelIgnoresGameplayPositionZ(t *testing.T) {
	m := loadTestModel(t)
	low, err := m.Evaluate(Vec3{X: 1, Y: -1.5, Z: 0}, 1, 12, sim.SwingNormal, true, Vec3{Y: 1})
	if err != nil {
		t.Fatal(err)
	}
	high, err := m.Evaluate(Vec3{X: 1, Y: -1.5, Z: 1.4}, 1, 12, sim.SwingNormal, true, Vec3{Y: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(low.Parts) != len(high.Parts) {
		t.Fatal("part count changed")
	}
	for i := range low.Parts {
		if low.Parts[i].Part != high.Parts[i].Part || low.Parts[i].Transform.V != high.Parts[i].Transform.V {
			t.Fatalf("part %d depends on gameplay Z", i)
		}
	}
}

func TestEmbeddedRootFSLayout(t *testing.T) {
	embedded, err := LoadModel(assets.Files, "Parts")
	if err != nil {
		t.Fatal(err)
	}
	disk := loadTestModel(t)
	for i := range embedded.Meshes {
		if len(embedded.Meshes[i].Points) != len(disk.Meshes[i].Points) || len(embedded.Meshes[i].Faces) != len(disk.Meshes[i].Faces) {
			t.Fatalf("embedded/disk %s differ", PartNames[i])
		}
	}
	for name := range disk.Clips {
		if embedded.Clips[name] == nil {
			t.Fatalf("embedded clip %s missing", name)
		}
	}
}
