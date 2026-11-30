// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package original

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

const (
	maxDATPoints      = 1000
	maxDATFaces       = 1000
	maxAnimationFrame = 1000
)

type Face struct {
	Indices    [4]int
	Count      int
	ColorIndex int
	Normals    [4]Vec3
	Normal     Vec3
}

type Mesh struct {
	Points    []Vec3
	Texcoords [][2]float64
	Faces     []Face
}

type QuaternionTrack struct {
	Origin Vec3
	Frames []Quaternion
}

func splitDATLine(line string) []string {
	return strings.FieldsFunc(line, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("(,);", r)
	})
}

func parseFloat(s, what string, line int) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("%s at line %d: %w", what, line, err)
	}
	return v, nil
}
func parseInt(s, what string, line int) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s at line %d: %w", what, line, err)
	}
	return v, nil
}

// ParseDAT parses the points/triangle/quad grammar in parts.cpp. Unlike the
// C++ loader it validates every record instead of accepting missing arguments.
func ParseDAT(data []byte) (*Mesh, error) {
	m := &Mesh{}
	var uv [][2]float64
	hasUV := false
	s := bufio.NewScanner(bytes.NewReader(data))
	s.Buffer(make([]byte, 1024), 64*1024)
	lineNo := 0
	for s.Scan() {
		lineNo++
		f := splitDATLine(s.Text())
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		switch f[0] {
		case "point":
			if len(m.Points) >= maxDATPoints {
				return nil, fmt.Errorf("DAT line %d: more than %d points", lineNo, maxDATPoints)
			}
			if len(f) < 5 {
				return nil, fmt.Errorf("DAT line %d: point needs id and XYZ", lineNo)
			}
			id, err := parseInt(f[1], "point id", lineNo)
			if err != nil {
				return nil, err
			}
			if id != len(m.Points) {
				return nil, fmt.Errorf("DAT line %d: point id %d, expected %d", lineNo, id, len(m.Points))
			}
			var p Vec3
			for i, dst := range []*float64{&p.X, &p.Y, &p.Z} {
				v, err := parseFloat(f[i+2], "point coordinate", lineNo)
				if err != nil {
					return nil, err
				}
				*dst = v
			}
			var st [2]float64
			if len(f) > 5 && !strings.HasPrefix(f[5], "#") {
				if len(f) < 7 {
					return nil, fmt.Errorf("DAT line %d: incomplete UV", lineNo)
				}
				var err error
				st[0], err = parseFloat(f[5], "U coordinate", lineNo)
				if err != nil {
					return nil, err
				}
				v, err := parseFloat(f[6], "V coordinate", lineNo)
				if err != nil {
					return nil, err
				}
				st[1] = 1 - v
				if mathAbs(st[0]) < 1e-5 {
					st[0] = 0
				}
				if mathAbs(st[1]) < 1e-5 {
					st[1] = 0
				}
				hasUV = true
			}
			m.Points = append(m.Points, p)
			uv = append(uv, st)
		case "plane":
			if len(m.Faces) >= maxDATFaces {
				return nil, fmt.Errorf("DAT line %d: more than %d faces", lineNo, maxDATFaces)
			}
			face := Face{Indices: [4]int{-1, -1, -1, -1}}
			corner := 0
			for _, tok := range f[1:] {
				if strings.HasPrefix(tok, "#") {
					break
				}
				if len(tok) > 0 && (tok[0] < '0' || tok[0] > '9') {
					if tok[0] == 'C' {
						ci, err := parseInt(tok[1:], "color index", lineNo)
						if err != nil {
							return nil, err
						}
						if ci < 0 || ci > 8 {
							return nil, fmt.Errorf("DAT line %d: unsupported color C%d", lineNo, ci)
						}
						face.ColorIndex = ci
					}
					continue
				}
				if corner >= 4 {
					return nil, fmt.Errorf("DAT line %d: face has more than four corners", lineNo)
				}
				idx, err := parseInt(tok, "face index", lineNo)
				if err != nil {
					return nil, err
				}
				face.Indices[corner] = idx
				corner++
			}
			if corner != 3 && corner != 4 {
				return nil, fmt.Errorf("DAT line %d: face has %d corners", lineNo, corner)
			}
			face.Count = corner
			m.Faces = append(m.Faces, face)
		default:
			return nil, fmt.Errorf("DAT line %d: unknown record %q", lineNo, f[0])
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(m.Points) == 0 || len(m.Faces) == 0 {
		return nil, fmt.Errorf("DAT contains no usable mesh")
	}
	for fi, face := range m.Faces {
		seen := make(map[int]bool, face.Count)
		for _, idx := range face.Indices[:face.Count] {
			if idx < 0 || idx >= len(m.Points) {
				return nil, fmt.Errorf("DAT face %d: index %d outside [0,%d)", fi, idx, len(m.Points))
			}
			if seen[idx] {
				return nil, fmt.Errorf("DAT face %d: repeated index %d", fi, idx)
			}
			seen[idx] = true
		}
	}
	if hasUV {
		m.Texcoords = uv
	}
	if err := m.ComputeNormals(); err != nil {
		return nil, err
	}
	return m, nil
}

func mathAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

type halfEdge struct{ from, to, face int }

func edgeKey(a, b int) uint64 { return uint64(uint32(a))<<32 | uint64(uint32(b)) }
func faceFind(f Face, p int) int {
	for i, v := range f.Indices[:f.Count] {
		if v == p {
			return i
		}
	}
	return -1
}
func wrap(i, n int) int { return (i + n) % n }

// ComputeNormals ports polyhedron::getNormal, including directed half-edge
// traversal, the dot>0.5 merge limit and its traversal cap. Averaging every
// face at a vertex is not equivalent around the model's hard boundaries.
func (m *Mesh) ComputeNormals() error {
	edges := make(map[uint64]halfEdge)
	for fi, f := range m.Faces {
		for k := 0; k < f.Count; k++ {
			a, b := f.Indices[k], f.Indices[wrap(k+1, f.Count)]
			key := edgeKey(a, b)
			if _, exists := edges[key]; exists {
				return fmt.Errorf("DAT face %d: duplicate directed edge %d,%d", fi, a, b)
			}
			edges[key] = halfEdge{a, b, fi}
		}
	}
	cornerNormal := func(f Face, k int) (Vec3, error) {
		p0 := m.Points[f.Indices[wrap(k-1, f.Count)]]
		p1 := m.Points[f.Indices[k]]
		p2 := m.Points[f.Indices[wrap(k+1, f.Count)]]
		n := p2.sub(p1).cross(p0.sub(p1))
		if n.length() == 0 {
			return Vec3{}, fmt.Errorf("degenerate polygon corner")
		}
		return n.normalized(), nil
	}
	for fi := range m.Faces {
		f := &m.Faces[fi]
		for k := 0; k < f.Count; k++ {
			p0, p1, p2 := f.Indices[wrap(k-1, f.Count)], f.Indices[k], f.Indices[wrap(k+1, f.Count)]
			mn, err := cornerNormal(*f, k)
			if err != nil {
				return fmt.Errorf("DAT face %d corner %d: %w", fi, k, err)
			}
			sn := mn
			mk := edgeKey(p1, p2)
			count := 8
			var e halfEdge
			found := false
			for {
				var ok bool
				e, ok = edges[edgeKey(p2, p1)]
				if !ok {
					break
				}
				found = true
				nf := m.Faces[e.face]
				i := faceFind(nf, p1)
				if i < 0 {
					break
				}
				p0 = nf.Indices[wrap(i-1, nf.Count)]
				p2 = nf.Indices[wrap(i+1, nf.Count)]
				if mk == edgeKey(p1, p2) {
					break
				}
				n, nerr := cornerNormal(nf, i)
				if nerr == nil && mn.dot(n) > .5 {
					sn = sn.add(n)
				}
				count--
				if count < 0 {
					break
				}
			}
			if !found {
				p0, p1, p2 = f.Indices[wrap(k-1, f.Count)], f.Indices[k], f.Indices[wrap(k+1, f.Count)]
				mk = edgeKey(p0, p1)
				for {
					e, ok := edges[edgeKey(p1, p0)]
					if !ok {
						break
					}
					nf := m.Faces[e.face]
					i := faceFind(nf, p1)
					if i < 0 {
						break
					}
					p0 = nf.Indices[wrap(i-1, nf.Count)]
					p2 = nf.Indices[wrap(i+1, nf.Count)]
					if mk == edgeKey(p1, p0) {
						break
					}
					n, nerr := cornerNormal(nf, i)
					if nerr == nil && mn.dot(n) > .5 {
						sn = sn.add(n)
					}
					count--
					if count < 0 {
						break
					}
				}
			}
			if sn.length() == 0 {
				return fmt.Errorf("DAT face %d corner %d: zero accumulated normal", fi, k)
			}
			f.Normals[k], f.Normal = sn.normalized(), mn
		}
	}
	return nil
}

// ParseAffine parses the four rows of three values after each Affine3.
func ParseAffine(data []byte) ([]Matrix, error) {
	var frames []Matrix
	s := bufio.NewScanner(bytes.NewReader(data))
	lineNo := 0
	for s.Scan() {
		lineNo++
		f := splitDATLine(s.Text())
		if len(f) == 0 || f[0] != "Affine3" {
			continue
		}
		if len(frames) >= maxAnimationFrame {
			return nil, fmt.Errorf("affine line %d: too many frames", lineNo)
		}
		if len(f) < 13 {
			return nil, fmt.Errorf("affine line %d: need 12 values", lineNo)
		}
		m := Identity()
		var a [4][3]float64
		for i := 0; i < 4; i++ {
			for j := 0; j < 3; j++ {
				v, err := parseFloat(f[1+i*3+j], "affine value", lineNo)
				if err != nil {
					return nil, err
				}
				a[i][j] = v
			}
		}
		// affine4F stores translation in row 3 and is passed directly to
		// glMultMatrixf. Transpose its storage into mathematical M*v form:
		// linear entries move from [row][column] to [column][row], while
		// file row 3 becomes Matrix's final (translation) column.
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				m.V[j][i] = a[i][j]
			}
			m.V[i][3] = a[3][i]
		}
		frames = append(frames, m)
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(frames) == 0 {
		return nil, fmt.Errorf("affine contains no frames")
	}
	return frames, nil
}

// ParseQuaternion reads Origin then all scalar-first Quaternion records.
func ParseQuaternion(data []byte) (*QuaternionTrack, error) {
	t := &QuaternionTrack{}
	hasOrigin := false
	s := bufio.NewScanner(bytes.NewReader(data))
	lineNo := 0
	for s.Scan() {
		lineNo++
		f := splitDATLine(s.Text())
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "Origin":
			if hasOrigin {
				return nil, fmt.Errorf("quaternion line %d: duplicate Origin", lineNo)
			}
			if len(f) < 4 {
				return nil, fmt.Errorf("quaternion line %d: incomplete Origin", lineNo)
			}
			for i, dst := range []*float64{&t.Origin.X, &t.Origin.Y, &t.Origin.Z} {
				v, err := parseFloat(f[i+1], "origin", lineNo)
				if err != nil {
					return nil, err
				}
				*dst = v
			}
			hasOrigin = true
		case "Quaternion":
			if !hasOrigin {
				return nil, fmt.Errorf("quaternion line %d: missing Origin", lineNo)
			}
			if len(f) < 5 {
				return nil, fmt.Errorf("quaternion line %d: incomplete Quaternion", lineNo)
			}
			if len(t.Frames) >= maxAnimationFrame {
				return nil, fmt.Errorf("quaternion line %d: too many frames", lineNo)
			}
			var q Quaternion
			for i, dst := range []*float64{&q.W, &q.X, &q.Y, &q.Z} {
				v, err := parseFloat(f[i+1], "quaternion", lineNo)
				if err != nil {
					return nil, err
				}
				*dst = v
			}
			q.W = -q.W
			t.Frames = append(t.Frames, q)
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if !hasOrigin || len(t.Frames) == 0 {
		return nil, fmt.Errorf("quaternion track needs Origin and at least one frame")
	}
	return t, nil
}

func (t *QuaternionTrack) sample(frame float64) (Quaternion, error) {
	if frame < 0 || frame >= float64(len(t.Frames)) || mathIsNaN(frame) {
		return Quaternion{}, fmt.Errorf("frame %v outside [0,%d)", frame, len(t.Frames))
	}
	i := int(frame)
	if frame == float64(i) {
		return t.Frames[i], nil
	}
	return lerpQuaternion(t.Frames[i], t.Frames[i+1], frame-float64(i)), nil
}

func mathIsNaN(v float64) bool { return v != v }
