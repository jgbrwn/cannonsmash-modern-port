# Original CannonSmash player loader and renderer

`internal/original` implements the normal, non-`CHIYO` player path from
`parts.cpp` and `PlayerView.cpp`. It does not implement the absent `body.txt`
player format.

## Included fidelity

- All 20 original DAT parts, with triangles/quads fan-triangulated only for GPU upload.
- Per-face C0–C8 palette colors, optional UV parsing, and the original directed-half-edge normal traversal and `dot > 0.5` merge limit.
- All eight available 50-frame motion clips: one center affine and eight quaternion tracks per clip.
- Original nested chest/head/shoulder/elbow/hand/racket transforms and separate hip transform.
- Original procedural two-leg IK, including reach branches, pivots, segment lengths, and waist correction.
- **Source mesh-index quirk preserved:** `legIK` hard-codes `renderparts(17/18/19)` on both legs. Both use `Lthigh/Lshin/Lfoot`, with separate hip/toe transforms. The `R*` leg files are loaded but not used by this renderer; in particular, `Rfoot01.dat` is a thin strip, not the complete shoe used by the original. A vertex-level test records the actual original shoe placement.
- `PlayerView` placement `(X - 0.3*side, Y, 0)` and target-facing yaw. In particular, `PlayerState.X.Z` is **not** used as model elevation.
- Original component quaternion interpolation, including the XYZ-only hemisphere test and no renormalization. Normal simulation ticks use integer frames.
- `PlayerView` hit-point-predicted `m_diff` body reach, computed by the simulation's read-only `Match.Visual` projection. The app owns each view's original post-swing `m_diff *= .95` at 100 Hz; drawing never mutates the match.

The loader and pose evaluator are pure Go and do not require a GL context.
`ParseDAT`, `ParseAffine`, `ParseQuaternion`, `LoadModel`, and `Evaluate` can be
tested independently of `PlayerRenderer`.

## Deliberate limitations (not hidden fallbacks)

1. **Missing serve clips use the original normal fallbacks.** The snapshot has
   no `FSpeck`, `FSside1`, or `FSside2` directories. `ServeNormal` uses
   `Fnormal`, `ServePoke` uses `Fpeck`, and both side-spin serves use `Fnormal`.
   These are explicit aliases, not invented animations.
2. Backhand smash/drive clips do not exist upstream and fall back to `Bnormal`.
3. All shipped clips contain 50 frames, but original serve counters reach 150/200.
   The C++ reads beyond its frame arrays in this case. This port deliberately
   holds the final authored pose instead of reproducing undefined behavior.
4. Palette RGB is exactly the original. `DrawPlayer` uses an opaque duplicate
   upload for the modern readable default. `DrawPlayerTranslucent` retains the
   original alpha-127 near-player pass, including its depth policy, for a future
   original-graphics preset. This is a presentation choice, not a physics change.
5. This is a geometry/transform port, not a bit-exact port of fixed-function
   OpenGL lighting, wireframe/toon modes, or outline rendering.

## Integration with `internal/render.Scene`

Construction and destruction must occur on the thread with the current raylib
GL context. `NewPlayerRenderer` loads the embedded bundle through
`LoadModel(assets.Files, "Parts")`; no runtime working-directory assumption is
made. `NewPlayerRendererFrom("assets/Parts")` remains available for disk-based
tools/tests, and `NewPlayerRendererFS` accepts another root-scoped filesystem.

```go
playerRenderer, err := original.NewPlayerRenderer()
if err != nil {
    return err
}
defer playerRenderer.Close()

// Required for DrawMesh: BeginShaderMode alone does NOT set material.Shader.
playerRenderer.SetShader(s.shader)
```

In `Scene.Draw`, after `BeginMode3D` and after the existing `BeginShaderMode`,
replace only the old procedural player call:

```go
for i := range f.Players {
    p := f.Players[i]
    state := sim.PlayerState{
        X: sim.Vec3(p.Position),
        Side: p.Side,
        Swing: p.Swing,
        SwingType: p.SwingType,
        Forehand: p.Forehand,
        Target: sim.Vec2{X: f.Target.X, Y: f.Target.Y},
    }
    playerRenderer.DrawPlayer(state)
}
```

If `Frame.Target` is the ball target rather than the player's desired target,
pass a correct per-player `sim.PlayerState` directly instead. The scalar API is
also available:

```go
playerRenderer.Draw(x, y, side, swing, swingType, forehand,
    targetX, targetY, color.RGBA{255, 255, 255, 255})
```

Do **not** convert input coordinates before calling `Draw`: its x/y/target
values are original Z-up coordinates. The evaluator stays in original space;
upload converts each mesh position/normal with `C(x,y,z)=(x,z,-y)`, and each
part is drawn with `C*world*C^-1`. This converts both translation and rotation,
not just the player root position.

For custom lighting, `SetShader(s.shader)` is necessary even though Scene also
calls `BeginShaderMode(s.shader)`: raylib's `DrawMesh` reads the shader and
locations from its `rl.Material` argument. Passing a zero shader to `SetShader`
restores the default material shader. Scene retains ownership of custom shader
uniforms and lifetime.

`Close` is idempotent and unloads the opaque and translucent mesh sets. The default material's tiny map
allocation is retained until process teardown: raylib-go has no map-only unload
API, and `UnloadMaterial` would also unload caller-owned custom shaders.

## Tests

```sh
go test ./internal/original
```

Tests cover malformed and valid DAT/animation parsing, normal behavior, affine
and quaternion storage, coordinate conjugation, all 400 normal swing frames,
20-part hierarchy, embedded-vs-disk loading, model root Z, and procedural leg
segment lengths. GPU calls are intentionally outside pure unit tests.

## Assets and provenance

See `assets/Parts/PROVENANCE.md` for upstream commit, GPL notice, subset
rationale, and a SHA-256 manifest. Original DAT/affine/quaternion bytes are
unchanged.
