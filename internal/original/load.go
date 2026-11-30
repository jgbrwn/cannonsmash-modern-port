// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package original

import (
	"fmt"
	"io/fs"
	"os"
	"path"
)

const DefaultAssetRoot = "assets/Parts"
const FrameCount = 50

// Part indices intentionally match parts.cpp; evaluation and tests rely on them.
const (
	Head = iota
	Chest
	Hip
	Racket
	RShoulder
	RArm
	RElbow
	RForearm
	RHand
	RThigh
	RShin
	RFoot
	LShoulder
	LArm
	LElbow
	LForearm
	LHand
	LThigh
	LShin
	LFoot
	PartCount
)

var PartNames = [...]string{
	"head", "chest", "hip", "racket",
	"Rshoulder", "Rarm", "Relbow", "Rforearm", "Rhand",
	"Rthigh", "Rshin", "Rfoot",
	"Lshoulder", "Larm", "Lelbow", "Lforearm", "Lhand",
	"Lthigh", "Lshin", "Lfoot",
}

var ClipNames = [...]string{"Fnormal", "Bnormal", "Fdrive", "Fcut", "Bcut", "Fpeck", "Bpeck", "Fsmash"}
var animatedParts = [...]int{Head, Chest, Hip, RShoulder, RElbow, RHand, LShoulder, LElbow}

type Clip struct {
	Name   string
	Center []Matrix
	Tracks [PartCount]*QuaternionTrack
}

type Model struct {
	Meshes [PartCount]*Mesh
	Clips  map[string]*Clip
}

func loadBytes(fsys fs.FS, name string) ([]byte, error) {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", name, err)
	}
	return b, nil
}

// LoadModel reads the canonical csmash/Parts layout. root may itself be an
// fs.FS rooted at assets/Parts (use "." as the directory) for tests/embedding.
func LoadModel(fsys fs.FS, root string) (*Model, error) {
	if root == "" {
		root = "."
	}
	m := &Model{Clips: make(map[string]*Clip, len(ClipNames))}
	for i, name := range PartNames {
		filename := path.Join(root, "model", name+"01.dat")
		b, err := loadBytes(fsys, filename)
		if err != nil {
			return nil, err
		}
		mesh, err := ParseDAT(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}
		m.Meshes[i] = mesh
	}
	for _, clipName := range ClipNames {
		clip := &Clip{Name: clipName}
		filename := path.Join(root, clipName, clipName+"-center.affine")
		b, err := loadBytes(fsys, filename)
		if err != nil {
			return nil, err
		}
		clip.Center, err = ParseAffine(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}
		if len(clip.Center) != FrameCount {
			return nil, fmt.Errorf("%s: got %d frames, want %d", filename, len(clip.Center), FrameCount)
		}
		for _, part := range animatedParts {
			filename = path.Join(root, clipName, clipName+"-"+PartNames[part]+".quaternion")
			b, err = loadBytes(fsys, filename)
			if err != nil {
				return nil, err
			}
			track, parseErr := ParseQuaternion(b)
			if parseErr != nil {
				return nil, fmt.Errorf("%s: %w", filename, parseErr)
			}
			if len(track.Frames) != FrameCount {
				return nil, fmt.Errorf("%s: got %d frames, want %d", filename, len(track.Frames), FrameCount)
			}
			clip.Tracks[part] = track
		}
		m.Clips[clipName] = clip
	}
	return m, nil
}

func LoadFromDirectory(root string) (*Model, error) {
	if root == "" {
		root = DefaultAssetRoot
	}
	// os.DirFS's root is separate from paths inside that FS.
	return LoadModel(os.DirFS(root), ".")
}
