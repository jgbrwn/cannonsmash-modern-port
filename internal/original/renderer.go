// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations in this package.

package original

import (
	"fmt"
	"image/color"
	"io/fs"

	"github.com/gen2brain/raylib-go/raylib"
	"github.com/jgbrwn/cannonsmash-modern-port/assets"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

var palette = [9]color.RGBA{
	{250, 188, 137, 127}, {1, 1, 1, 127}, {42, 19, 5, 127}, {250, 188, 137, 127},
	{3, 87, 125, 127}, {0, 0, 0, 127}, {102, 7, 3, 127}, {255, 0, 0, 127}, {0, 0, 0, 127},
}

// PlayerRenderer owns 20 immutable GPU meshes and their backing arrays. Create
// and close it on the raylib/GL thread. Draw must be inside BeginMode3D.
// DrawMesh uses material.Shader, not the shader in surrounding BeginShaderMode;
// Scene must call SetShader with its court shader (or zero for raylib default).
type PlayerRenderer struct {
	model         *Model
	meshes        [PartCount]rl.Mesh
	opaqueMeshes  [PartCount]rl.Mesh
	backing       [PartCount]*meshBacking
	opaqueBacking [PartCount]*meshBacking
	material      rl.Material
	defaultShader rl.Shader
	closed        bool
}

type meshBacking struct {
	vertices, texcoords, normals []float32
	colors                       []uint8
}

// NewPlayerRenderer loads the self-contained embedded assets.Files bundle.
func NewPlayerRenderer() (*PlayerRenderer, error) {
	return NewPlayerRendererFS(assets.Files, "Parts")
}

// NewPlayerRendererFrom is the disk form, useful for tools and pure tests.
// assetRoot is normally assets/Parts relative to the repository root.
func NewPlayerRendererFrom(assetRoot string) (*PlayerRenderer, error) {
	model, err := LoadFromDirectory(assetRoot)
	if err != nil {
		return nil, err
	}
	return newPlayerRenderer(model)
}

// NewPlayerRendererFS accepts a root-scoped filesystem such as assets.Files.
func NewPlayerRendererFS(fsys fs.FS, root string) (*PlayerRenderer, error) {
	model, err := LoadModel(fsys, root)
	if err != nil {
		return nil, err
	}
	return newPlayerRenderer(model)
}

func newPlayerRenderer(model *Model) (*PlayerRenderer, error) {
	r := &PlayerRenderer{model: model}
	for i, mesh := range model.Meshes {
		if err := r.upload(i, mesh, false); err != nil {
			r.Close()
			return nil, fmt.Errorf("upload %s: %w", PartNames[i], err)
		}
	}
	for i, mesh := range model.Meshes {
		if err := r.upload(i, mesh, true); err != nil {
			return nil, err
		}
	}
	// Raylib's default material owns a white diffuse texture and shader locs.
	// Do not unload this material: its shader and default texture are shared.
	r.material = rl.LoadMaterialDefault()
	r.defaultShader = r.material.Shader
	return r, nil
}

func (r *PlayerRenderer) upload(part int, m *Mesh, opaque bool) error {
	vertices := make([]float32, 0, len(m.Faces)*12)
	texcoords := make([]float32, 0, len(m.Faces)*8)
	normals := make([]float32, 0, len(m.Faces)*12)
	colors := make([]uint8, 0, len(m.Faces)*16)
	triangles := 0
	for _, f := range m.Faces {
		for k := 1; k < f.Count-1; k++ {
			for _, corner := range [3]int{0, k, k + 1} {
				p := m.Points[f.Indices[corner]]
				n := f.Normals[corner]
				// Meshes are converted once at upload: C(x,y,z)=(x,z,-y).
				// Draw matrices are C*world*C^-1, including normals via matNormal.
				vertices = append(vertices, float32(p.X), float32(p.Z), float32(-p.Y))
				normals = append(normals, float32(n.X), float32(n.Z), float32(-n.Y))
				var uv [2]float64
				if len(m.Texcoords) > 0 {
					uv = m.Texcoords[f.Indices[corner]]
				}
				texcoords = append(texcoords, float32(uv[0]), float32(uv[1]))
				c := palette[f.ColorIndex]
				if opaque {
					c.A = 255
				}
				colors = append(colors, c.R, c.G, c.B, c.A)
			}
			triangles++
		}
	}
	if len(vertices) == 0 {
		return fmt.Errorf("empty mesh")
	}
	b := &meshBacking{vertices: vertices, texcoords: texcoords, normals: normals, colors: colors}
	rm := rl.Mesh{VertexCount: int32(len(vertices) / 3), TriangleCount: int32(triangles),
		Vertices: &vertices[0], Texcoords: &texcoords[0], Normals: &normals[0], Colors: &colors[0]}
	rl.UploadMesh(&rm, false)
	if rm.VaoID == 0 {
		return fmt.Errorf("raylib returned VAO 0 (is a GL context current?)")
	}
	if opaque {
		r.opaqueBacking[part], r.opaqueMeshes[part] = b, rm
	} else {
		r.backing[part], r.meshes[part] = b, rm
	}
	return nil
}

func raylibMatrix(a [16]float32) rl.Matrix {
	return rl.NewMatrix(
		a[0], a[4], a[8], a[12], a[1], a[5], a[9], a[13], a[2], a[6], a[10], a[14], a[3], a[7], a[11], a[15],
	)
}

// SetShader selects the material shader used by every subsequent DrawMesh.
// Passing the zero Shader restores raylib's default material shader. The
// caller retains ownership and must not unload a nonzero shader before Close.
func (r *PlayerRenderer) SetShader(shader rl.Shader) {
	if r == nil || r.closed {
		return
	}
	if shader.ID == 0 {
		r.material.Shader = r.defaultShader
		return
	}
	r.material.Shader = shader
}

// Draw evaluates all 20 parts using material.Shader.
// x/y/targetX/targetY are original Z-up world coordinates. White preserves
// the original per-face palette. Non-white tint uses raylib's material diffuse
// color, multiplying both RGB and alpha in the standard material shader.
// Call inside BeginMode3D. Scene should also use BeginShaderMode/EndShaderMode
// so its viewPos/lightPos/ambient uniforms are populated consistently.
func (r *PlayerRenderer) Draw(x, y float64, side int, swing int, swingType int, forehand bool, targetX, targetY float64, tint color.RGBA) {
	if r == nil || r.closed {
		return
	}
	pose, err := r.model.Evaluate(Vec3{X: x, Y: y}, side, swing, swingType, forehand, Vec3{X: targetX, Y: targetY})
	if err != nil {
		return
	} // NewPlayerRenderer validates all normal integer frames.
	r.material.GetMap(rl.MapDiffuse).Color = tint
	for _, part := range pose.Parts {
		rl.DrawMesh(r.meshes[part.Part], r.material, raylibMatrix(ToRaylib(part.Transform)))
	}
}

// DrawPlayer uses the original mesh/palette with an opaque modern material.
// DrawPlayerTranslucent below retains the original near-player alpha pass for
// comparison and a future original-graphics preset.
func (r *PlayerRenderer) DrawPlayer(p sim.PlayerState) { r.drawPlayer(p, false) }

func (r *PlayerRenderer) drawPlayer(p sim.PlayerState, translucent bool) {
	r.drawPlayerDiff(p, sim.BodyOffset{}, translucent)
}

// DrawPlayerDiff applies PlayerView's persistent visual body offset for this
// player. It is an original presentation detail, not a simulation mutation.
func (r *PlayerRenderer) DrawPlayerDiff(p sim.PlayerState, diff sim.BodyOffset) {
	r.drawPlayerDiff(p, diff, false)
}

func (r *PlayerRenderer) drawPlayerDiff(p sim.PlayerState, diff sim.BodyOffset, translucent bool) {
	if r == nil || r.closed {
		return
	}
	pose, err := r.model.EvaluatePlayerDiff(p, diff)
	if err != nil {
		return
	}
	r.material.GetMap(rl.MapDiffuse).Color = color.RGBA{255, 255, 255, 255}
	meshes := &r.opaqueMeshes
	if translucent && p.Side > 0 {
		meshes = &r.meshes
		rl.DisableBackfaceCulling()
		rl.DisableDepthTest()
		rl.DisableDepthMask()
	}
	for _, part := range pose.Parts {
		rl.DrawMesh(meshes[part.Part], r.material, raylibMatrix(ToRaylib(part.Transform)))
	}
	if translucent && p.Side > 0 {
		rl.EnableDepthMask()
		rl.EnableDepthTest()
		rl.EnableBackfaceCulling()
	}
}

// DrawPlayerTranslucent selects the source's near-player alpha/depth behavior.
func (r *PlayerRenderer) DrawPlayerTranslucent(p sim.PlayerState) { r.drawPlayer(p, true) }

// Close is idempotent. CPU slices remain reachable until this method returns;
// KeepAlive prevents collection while purego is uploading/unloading.
func (r *PlayerRenderer) Close() {
	if r == nil || r.closed {
		return
	}
	r.closed = true
	for i := range r.meshes {
		if r.meshes[i].VaoID != 0 {
			rl.UnloadMesh(&r.meshes[i])
		}
		r.meshes[i] = rl.Mesh{}
		r.backing[i] = nil
		if r.opaqueMeshes[i].VaoID != 0 {
			rl.UnloadMesh(&r.opaqueMeshes[i])
		}
		r.opaqueMeshes[i], r.opaqueBacking[i] = rl.Mesh{}, nil
	}
	// material maps are intentionally leaked at process/renderer teardown: the
	// Go binding has no UnloadMaterialMaps, and UnloadMaterial would also unload
	// a caller-owned custom shader. The small map allocation is retained until
	// process exit; all GPU meshes are released above.
}
