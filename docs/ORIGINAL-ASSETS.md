# CannonSmash original-assets audit and raylib-go plan

**Status:** source-and-byte audit, not a rendered side-by-side validation.  
**Audited snapshot:** `reference/cannonsmash-original`, cloned from <https://github.com/nan/cannonsmash>, commit `31262b4ae8d0ee9b6e08418250385a4f2850f69a` (2008-03-26; `csmash` identifies itself as 0.7.0 in `csmash/ttinc.h:35-37`).  
**Port binding checked:** the project's `github.com/gen2brain/raylib-go/raylib v0.63.0`, which bundles raylib 6.2. API behavior below is checked against that version, not assumed from generic OpenGL/raylib documentation.

Unless noted otherwise, original-source citations such as `parts.cpp` are relative to `reference/cannonsmash-original/csmash/`, asset paths such as `Parts/model/` are relative to that same directory, and raylib citations are relative to the binding's module directory. Product files were not modified for this audit.

## Executive recommendation

1. **There are no `.parts` files in this snapshot.** The usable player format is 24 small **ASCII `.dat` meshes**, animated by **ASCII `.affine` and `.quaternion` tracks**. A separate, script-driven `CHIYO` player path exists in C++, but its required `Parts/body.txt` and its assets are absent. Do not spend the vertical slice implementing that alternate path.
2. **Direct runtime loading is straightforward and preferable for the first faithful 3D build.** Keep the original files verbatim, parse them with Go, triangulate the triangles/quads, preserve the original per-face colors and smoothing, upload one static `rl.Mesh` per body part, and evaluate the original transform hierarchy with `rl.DrawMesh`. `rl.LoadModel` cannot read these formats; OBJ loses the animation and GLTF conversion would add an unnecessary authoring/validation dependency.
3. **Keep CannonSmash's metre-scale right-handed Z-up world throughout**, or convert at one render-only boundary if the rest of the port already uses `(x,z,-y)`. Both conventions are right-handed. For custom meshes raylib does not require Y-up; `Camera3D.Up = (0,0,1)` works. Never mix the two conventions inside the player transforms.
4. **Recreate the court procedurally from `FieldView.cpp`.** There is no table model. `Floor.jpg` plus `Left.jpg`, `Front.jpg`, `Right.jpg`, and `Back.jpg` are the only textures needed for the original 3D room; the ball is a procedural sphere. Table top, thickness, 20 mm boundary strips, center line, net, legs, walls, and ball-stopper all have explicit geometry in C++.
5. **Keep original JPEG/BMP and WAV bytes initially.** JPEG/BMP load through raylib. All 73 WAVs are uncompressed PCM and can use `LoadWaveFromMemory` + `LoadSoundFromWave`, including from `go:embed`. For PNM UI/masks, use a small decoder to RGBA rather than depending on raylib PNM support (disabled by default in this binding's raylib config, and `.pbm` is not an advertised extension).
6. **Preserve the GPL notices and asset provenance.** The game sources carry GPL-2.0-or-later notices and the repository includes GPLv2. Treat the ported game and bundled original assets as GPL-licensed; provide complete corresponding source/build scripts, retain `COPYING`, add asset-origin/change notices, and retain relevant credits. Do not infer that individual asset authors granted a separate permissive license merely because `parts.cpp` has a BSD-style code header.

## Inventory (working tree, measured)

The relevant runtime tree is `csmash/`, not the repository-root `Parts/` and `wav/` directories.

| Asset group | Count | Bytes | Format / disposition |
|---|---:|---:|---|
| `csmash/Parts/model/*.dat` | 24 | 61,969 | ASCII points + triangle/quad indices; 20 used by normal player renderer, 4 unused joint meshes retained for completeness |
| `csmash/Parts/*/*.affine` | 198 | 1,383,328 | ASCII `Affine3`, 50 frames per file; only 8 `*-center.affine` files are consumed by normal renderer |
| `csmash/Parts/*/*.quaternion` | 64 | 186,389 | ASCII origin + 50 scalar-first quaternions per file; 8 tracks per swing clip |
| `csmash/images/*.jpg` | 15 | — | 14 are 256x256 RGB JPEG; `animelight.jpg` is 256x1 |
| `csmash/images/*.bmp` | 19 | — | Uncompressed 24-bit Windows BMP: 2 at 800x600, 4 at 256x256, 12 at 400x70, one 60x70 |
| `csmash/images/*.pbm` | 135 | — | All binary P4 bitmaps, with base/de/fr/ja variants |
| `csmash/images/*.ppm` | 53 | — | 26 binary P5 masks, one binary P6 image, **26 headerless hex-byte dumps despite the extension** |
| `csmash/wav/*.wav` | 73 | 4,013,050 | RIFF/WAVE PCM16; base English plus French/Portuguese score voices and three effects |
| All images above | 222 | 7,686,028 | Many are old 2D/launcher/tutorial assets, not needed for first 3D slice |
| `csmash/TaharezLook.tga` | 1 | 63,621 | CEGUI skin, not needed if UI is rebuilt with raylib |
| `csmash/win32/*.ico` | 3 | — | Optional Windows application icons |
| `danslatristesse2-48.ogg` | **absent** | — | Opening music named by `ttinc.h:127`; main skips opening when missing (`main.cpp:277-279`) |

Total original model input is modest: **850 points and 1,095 faces** across all 24 DATs (712 triangles + 383 quads, or 1,478 output triangles by fan triangulation). The normal renderer uses 20 DATs: **682 points, 903 faces, 1,158 output triangles**. This is tiny even for low-end GPUs; upload cost and draw-call count matter more than polygon count.

### Model files and actual use

`parts.cpp:887-904` lists the 20 loaded meshes and calls `getNormal()` for each. All files were byte-inspected and index-validated: point IDs are sequential from zero and all face references are in range.

| DAT | Points | Faces (tri/quad) | Color indices present | Runtime role |
|---|---:|---:|---|---|
| `head01.dat` | 57 | 96 (96/0) | C1, C2, C3 | head |
| `chest01.dat` | 102 | 173 (173/0) | C3, C4 | chest |
| `hip01.dat` | 39 | 67 (67/0) | C5 | hips |
| `racket01.dat` | 8 | 3 (0/3) | C7 | three flat quads |
| `Rshoulder01.dat`, `Relbow01.dat`, `Rhand01.dat` | 42 each | 48 each (16/32) | none => C0 | right joints/hand |
| `Lshoulder01.dat`, `Lelbow01.dat`, `Lhand01.dat` | 42 each | 48 each (16/32) | none => C0 | left joints/hand |
| `Rarm01.dat`, `Rforearm01.dat` | 16 each | 8 each (0/8) | none => C0 | right arm |
| `Larm01.dat`, `Lforearm01.dat` | 16 each | 8 each (0/8) | none => C0 | left arm |
| `Rthigh01.dat`, `Lthigh01.dat` | 35 each | 60 each (54/6) | C3, C5, C6 | thighs |
| `Rshin01.dat`, `Lshin01.dat` | 29 each | 54 each (54/0) | C3 | shins |
| `Rfoot01.dat`, `Lfoot01.dat` | 16 each | 8 each (0/8) | none => C0 | feet |
| `Rknee01.dat`, `Lknee01.dat`, `Rankle01.dat`, `Lankle01.dat` | 42 each | 48 each (16/32) | none => C0 | shipped but **not loaded**; procedural leg IK uses thigh/shin/foot only |

No shipped DAT contains texture coordinates, although the shared parser supports optional UVs and the CHIYO renderer can use them. Therefore **none of the normal player meshes needs an image texture**. `racket01.dat` has only three C7/front-red quads; C8/back-black exists in the palette but is unused by this DAT.

### Motion directories

Eight directories exist: `Fnormal`, `Bnormal`, `Fdrive`, `Fcut`, `Bcut`, `Fpeck`, `Bpeck`, `Fsmash`. Each has all **nine actually required tracks**: one center affine and eight quaternion tracks (`head`, `chest`, `hip`, both shoulders, both elbows, and right hand). Every required track has exactly 50 numbered frames. All 198 affine files also contain 50 frames.

Only the center affine is read by `partsmotion`; the other 190 per-part affine tracks are legacy/interchange data and can be omitted from a minimal runtime bundle if desired, but keep them in provenance/source archives. They are *not* alternate player meshes. `Bpeck` and `Fsmash` lack one limb affine each, which is harmless because those tracks are unused.

`PlayerView.cpp:99-112` also constructs `FSpeck`, `FSside1`, and `FSside2` using `Parts/.../Fnormal`. Those directories do not exist. The normal/serve path and fallbacks remain usable, but a strict "load every named file" implementation must not treat these known optional failures as corrupting the eight valid clips. Serve-side animations need a later deliberate alias/fallback decision (`PlayerView.cpp:453-463`).

The repository-root `Parts/` contains 190 baked per-frame `*01.dat` files in addition to animation files; those are **not** the files used by `csmash/parts.cpp`. Root `wav/{racket,table,click}.wav` duplicates the three corresponding `csmash/wav` files byte-for-byte. Use `csmash/Parts`, `csmash/images`, and `csmash/wav` as the canonical input set, and do not accidentally mix the root legacy variants.

## Exact mesh and animation formats

### DAT grammar and semantics

Representative records (`Parts/model/head01.dat`, `racket01.dat`):

```text
point 0,(0.130749,-0.079019,-0.000870);
point 1,(0.122976,-0.030197,-0.016870);
plane 16,20,29; C3 # 1
plane 1,2,3,4; C7 # 2
```

The authoritative parser is `csmash/parts.cpp:175-262`:

- Tokens are split on space, tab, `(`, `,`, `)`, `;`, CR, LF.
- `point` is followed by an ID and XYZ. The original stores vertices in file order rather than using the parsed ID (`parts.cpp:197-219`); current files have sequential IDs so a validating Go loader can require `id == len(vertices)`.
- Optional per-point UVs are accepted and V is changed to `1-v` (`parts.cpp:208-217`), but no current model uses them.
- `plane` accepts up to four indices. Fourth index `< 0` means triangle; otherwise quad (`parts.h:139,149-202`). `C<n>` selects one color for the entire polygon; absent `C` means C0. `#` begins a trailing comment.
- Numeric data are decimal floats/ints, including scientific notation in animation files. There are **no binary floats, native struct dumps, byte-order markers, or endianness decisions** in DAT/affine/quaternion loading.
- Original scratch capacities are 1,000 points/faces, 400 affine frames, and 1,000 quaternions (`parts.cpp:184-186,483,530-531`). A Go port should use bounded slices and explicit errors, not reproduce unchecked parsing or exits.

For faithful rendering, retain polygon-corner normals. The original `getNormal()` computes `normalize(cross(next-current, previous-current))` for each corner, then walks across shared edges in forward (and, on boundaries, backward) directions, accumulating neighbor face normals only when `dot(initialFaceNormal, neighborNormal) > 0.5` (`MERGELIMIT`) before normalizing the sum (`parts.cpp:312-466`). This is not an unrestricted average of all faces at a shared vertex, and the traversal cap is a deliberate safeguard. Port the routine, including face winding and threshold, or first use per-face flat normals as an explicitly less faithful diagnostic; simply averaging shared vertices will visibly change hard boundaries.

The normal renderer's palette is at `parts.cpp:1227-1244`:

| Index | RGB (0-255) | Meaning |
|---|---|---|
| C0 | 250,188,137 | default/skin |
| C1 | 1,1,1 | eyes |
| C2 | 42,19,5 | hair |
| C3 | 250,188,137 | skin |
| C4 | 3,87,125 | blue shirt |
| C5 | 0,0,0 | black pants |
| C6 | 102,7,3 | shadow skin |
| C7 | 255,0,0 | racket front |
| C8 | 0,0,0 | racket back (defined, unused by current DAT) |

Each alpha is 127 in this renderer. That is intentional: the local player can be translucent. `colormap` defaults alpha to 127 too (`parts.cpp:143-169`). The CHIYO renderer and the fixed-function lighting state do not produce exactly the same final RGB as a stock raylib unlit shader; first preserve geometry/colors, then port material/light behavior deliberately.

### Affine tracks

Example (`Parts/Fnormal/Fnormal-center.affine`):

```text
Frame 1
Affine3((1,0,0)(0,1,0)(0,0,1)(0.021946, -0.159459, 1.010000))
```

`affineanim` reads four rows of three values after `Affine3` (`parts.cpp:477-510`). `affine4F` is a 4x4 float matrix; translation is row 3, columns 0..2 (`affine:71-111`). It is passed directly to OpenGL `glMultMatrixf` (`parts.cpp:957-967`), so its memory is OpenGL column-major, and applying it to a vector is `v' = M*v` in raylib's notation.

Map parsed values directly as follows (names `a0..a11` are the 12 file values):

```go
m := rl.NewMatrix(
    a0, a3, a6, a9,    // original affine rows 0..3, col 0
    a1, a4, a7, a10,   // col 1
    a2, a5, a8, a11,   // col 2
    0, 0, 0, 1,
)
```

Do **not** transpose this matrix a second time. `rl.NewMatrix` takes OpenGL-column arguments, and `rl.Vector3Transform` uses `M0*x + M4*y + M8*z + M12` (`raylib-go/raymath.go:504-516`).

### Quaternion tracks

Example (`Parts/Fnormal/Fnormal-head.quaternion`):

```text
Origin(-0.021945, 0.159462, 0.540)
Frame 1
Quaternion(1, (2.47013e-07, 0, 0))
```

The parser reads one origin and `(w,x,y,z)` per frame, then **negates w** (`parts.cpp:524-564`). Convert to raylib with `rl.NewQuaternion(x,y,z,-w)`. `Quaternion2Affine` is explicit at `parts.cpp:1380-1402`; it builds the same OpenGL rotation layout as `rl.QuaternionToMatrix`, with translation equal to the track origin.

Normal player motion is not independent global-bone animation: `parts.cpp:921-1051` establishes this hierarchy (indentation indicates nested transforms):

```text
player world placement / target-facing Z rotation
+ swing diff translation
  + center.affine[frame]
    + chest quaternion(origin)      -> chest
      + head quaternion(origin)    -> head
      + Rshoulder quaternion       -> Rshoulder + Rarm
        + Relbow quaternion        -> Relbow + Rforearm
          + Rhand quaternion       -> Rhand + racket
      + Lshoulder quaternion       -> Lshoulder + Larm
        + Lelbow quaternion        -> Lelbow + Lforearm + Lhand
    + hip quaternion(origin)       -> hip
      + translation + procedural two-leg IK
```

The exact leg IK, body-length constraints, pivot constants, and the `0.159459/-1.010000` correction are in `parts.cpp:620-837,1027-1040`. Preserve these for visual fidelity; loading only quaternion tracks will not reproduce the legs.

Normal swing counters use integer simulation ticks (`TICK=0.01`) and swing length 50 (`Player.cpp:410-429,501-570`). Feed the simulation's swing counter to the clip, not wall-clock playback speed. Original fractional-frame interpolation is component lerp with a hemisphere check that **omits the w term**, and no subsequent normalization (`parts.h:256-265`). Use exact integer frames initially. If adding interpolation later, reproduce this behavior for parity before "fixing" it to conventional SLERP/NLERP; current integer frames have quaternion norms within roughly 1e-6 of one.

## Coordinate systems, cameras, and procedural court

### Canonical original world

- Units are metres. Z is up; table length is along Y and width along X (`ttinc.h:44-61`).
- Table: X = `[-0.7625,+0.7625]`, Y = `[-1.37,+1.37]`, top Z = `0.76`, bottom Z = `0.66`.
- Ball radius = `0.019`; net extends to Z = `0.9125` including a 10 mm top band (`ttinc.h:59`, `FieldView.cpp:559-585`). Net spans X = `[-0.915,+0.915]` at Y = 0, not merely the table width.
- Arena half sizes are X=8, Y=12, Z=6; walls use X=+/-8, Y=+/-12 at Z=0..6. The rendered floor extends twice that in each horizontal direction.
- The near-side player placement and view use negative Y for side +1. `PlayerView.cpp:526-532` offsets X by `-0.3*side` and rotates around **Z** by `-atan2(targetX-playerX,targetY-playerY)` in degrees.
- Original camera is perspective 60 degrees, aspect 1.0, near 0.1, far 30 (`BaseView.cpp:369-373`), with up `(0,0,0.5)` (`BaseView.cpp:626-638`). Solo camera parameters come from `SoloPlay.cpp:167-199`.

### Raylib choice

**Cleanest new implementation:** keep original coordinates verbatim in meshes, physics, transforms, and custom court vertices. Set:

```go
camera := rl.NewCamera3D(eye, target, rl.NewVector3(0, 0, 1), 60, rl.CameraPerspective)
```

Set clip planes to 0.1/30 with the raylib API if matching the original is required; this binding's standard camera defaults are 0.05/4000. Use the actual window aspect only as a conscious modernization; original hard-coded aspect is 1.0 despite an 800x600 window.

**Compatibility with the current port:** `internal/render/scene.go` already converts original `(x,y,z)` to `(x,z,-y)` and uses Y-up. If retaining that architecture, apply this same permutation to **every** original vertex, translation, direction, light position, and camera value. Convert original transforms by `Rray = C * Roriginal * C^-1` and translation by `tRay = C*tOriginal`, where `C(x,y,z)=(x,z,-y)`. Do not merely reorder the final world position while leaving local DAT coordinates/quaternions unchanged. Prefer one conversion helper at the render boundary; keep simulation untouched.

The matrix field order and multiplication convention are in raylib-go `raylib.go:532-542` and `raymath.go:1261-1281`. Add a unit test using center translation `(0.021946,-0.159459,1.010000)` and one non-identity quaternion to prevent transposition/permutation regressions.

### Exact original court inputs

| Element | Source | Port recommendation |
|---|---|---|
| Floor | `FieldView.cpp:121-160` | Four XY quads, repeated `Floor.jpg` UVs 0..4; cache as mesh (replacement for sole display list) |
| Four walls | `FieldView.cpp:221-257` | `Left.jpg` at X=-8, `Front.jpg` at Y=-12, `Right.jpg` at X=+8, `Back.jpg` at Y=+12; repeat wrap, linear filter |
| Ceiling / ball stopper | `FieldView.cpp:262-357` | Procedural quads/material colors; tutorial overlay optional later |
| Table and markings | `FieldView.cpp:458-557` | Six slab faces, alpha blue RGB=(0,0,0.7), alpha 0.3; white 20 mm perimeter strips + center line |
| Net | `FieldView.cpp:559-585` | Green alpha 0.4 plane plus white 10 mm top strip; preserve overhang |
| Legs | `FieldView.cpp:360-452` | Four 30 mm square legs inset 100 mm from each table corner, Z=0..0.66 |
| Ball | `BallView.cpp:375-392` | `rl.DrawSphereEx(ball,0.019,12,12,...)`, original yellow-orange |
| Shadow / target | `BallView.cpp:395-465` | Octagonal flat shadow; target disk/lines later |
| Prediction trail | `BallView.cpp:140-193` | Procedural segmented ribbons, not `GL_LINES`; can defer until gameplay needs it |

The original table is rendered in the alpha pass with depth writes off and an unusual `GL_ONE, GL_ONE_MINUS_SRC_ALPHA` blend (`FieldView.cpp:464-517`), after opaque room/player drawing (`BaseView.cpp:507-562`). This is not standard alpha blending. Capture original screenshots before changing it; for an initial readable table standard alpha or opaque blue is acceptable only if labeled a visual modernization, not exact parity.

Only **one OpenGL display list** exists in the entire source: `FieldView.cpp:121-187` caches floor geometry. There are no display lists in `.dat` files or animation data. Replace it with a cached mesh; all other original rendering is immediate mode. GLU sphere/disk calls are likewise procedural and map to raylib sphere/custom disk meshes.

## Images and texture loading

### Files needed for playable original 3D court

Copy these five JPEGs unchanged: `Floor.jpg`, `Left.jpg`, `Front.jpg`, `Right.jpg`, `Back.jpg`. Add `animelight.jpg` only when implementing toon mode. Add `Title.ppm`, ten digit masks, `Nice.ppm`, `Bad.ppm`, `Max.ppm`, tutorial images, and player/training JPEGs only when the corresponding feature is ported.

For disk files:

```go
tex := rl.LoadTexture(path)
rl.SetTextureFilter(tex, rl.FilterBilinear) // equivalent intent to original GL_LINEAR, no mipmaps
rl.SetTextureWrap(tex, rl.WrapRepeat)
```

For embedded JPEG/BMP, use `rl.LoadImageFromMemory(".jpg" or ".bmp", data, int32(len(data)))`, then `rl.LoadTextureFromImage(img)` and `rl.UnloadImage(img)`. Upload textures on the thread owning the raylib/GL context, and unload them on shutdown. All court JPEGs are 256x256, so old power-of-two constraints are not an issue.

### PNM is three different cases

1. **26 binary P5 (grayscale) files**, all 256x256: ten digits, `Nice`, `Bad`, `Max`, `Keyboard`, and 12 localized Easy/Normal/Hard tutorial masks.
2. **One binary P6 RGB file:** `Title.ppm`, 256x256. It has a GIMP comment between magic and dimensions.
3. **135 binary P4 bitmaps:** dimensions vary (200x35, 200x70, 256x150, 400x70, 400x100, 50x50, 800x600). These are mostly glBitmap/legacy UI assets. Rows are byte-aligned, most-significant-bit first; width need not divide by eight.

The original `LoadPPM` handles P2/P3/P4/P5/P6 and optional `.gz` (`LoadImage.cpp:114-235,246-307`; `z.cpp:24-79`). Current PNM assets are uncompressed; installation rules can generate `.gz` (`images/Makefile.am:58-62`). If supporting distribution-compressed assets, detect magic and use `compress/gzip`; zlib's `gzopen` can also read uncompressed files, so the original path accepts either.

**Do not simply call `rl.LoadTexture` on this family.** In bundled raylib 6.2, `SUPPORT_FILEFORMAT_PNM` defaults to 0 (`raylib/config.h:262-264`), and its enabled extension checks name `.ppm`/`.pgm`, not `.pbm` (`rtextures.c:459-462`). Instead parse P2/P4/P5/P6 into RGBA (P3 too if retaining general original compatibility), upload with `LoadTextureFromImage`, and test a known pixel in each encoding.

The original often turns dark pixels transparent:

- Digits and tutorial masks: intensity >= 5 => alpha 255, else 0 (`BallView.cpp:71-91`, `FieldView.cpp:97-118`).
- Title: any RGB channel >= 5 => alpha 255, else 0 (`BaseView.cpp:414-435`).
- P4 files are frequently fed to `glBitmap`, not converted into textured quads (`BaseView.cpp:689-725`). For a raylib UI, expand one-bit pixels explicitly to white/black or white/transparent with the polarity verified against an original screenshot.

Original image rows are used directly with OpenGL, while raylib textures/2D drawing have their own orientation conventions. Do not globally flip every image: reproduce the explicit UVs from `FieldView.cpp:136-156,224-257`, then compare all four walls/title against the original. Flip only at a documented decode/UV boundary if required.

### Headerless `.ppm` surprise

These 26 files are **not PNM at all**, despite their names: `ArctanX`, `Easy`, `Hard`, `Howto`, `Howto1`..`Howto6`, `LevelSelect`, `ModeSelect`, `Normal`, `Pause`, `Practice`, `Quit`, `SelectPlayer`, `StartGame`, `Training`, `Tsuborish`, `Waiting`, `downArrow`, `leftArrow`, `rightArrow`, `upArrow`, `lose`, and `win` (all `.ppm`). They contain whitespace-separated two-digit **hex bytes**, with no magic, width, height, or maxval. Paired PBM filenames/dimensions and legacy read loops provide the dimensions. For example, the disabled `BaseView2D.cpp:188-201` loop reads `win.ppm`/`lose.ppm` as 400x70 one-bit rows bottom-first using `strtol(...,16)`.

Defer these legacy 2D assets rather than guessing a generic decoder. If retained, create a manifest of `{filename,width,height,bit polarity,row order}` derived from its paired PBM and call site; do not pass them to stb_image/raylib or a standard PNM parser. `TitleView2D.cpp:64-66` names two such files but does not actually load them in the shown active code.

### Original JPEG decode details

`LoadImage.cpp:317-329,376-425` uses SDL_image and creates RGBA surfaces. The game uploads floor/walls with internal RGB but source RGBA (`FieldView.cpp:58-90`). Raylib handles the decode; no manual endian conversion is needed. Image *file* formats have their own defined endian/layout (BMP little-endian headers, JPEG stream, PNM binary samples); this is separate from the entirely endian-neutral model text.

## Audio

### Formats and inventory

Every WAV is RIFF/WAVE, audio format 1 (integer PCM), 16-bit, little-endian samples:

| Group | Files | Encoding | Approx. total duration |
|---|---:|---|---:|
| Base English score calls | 25 | mono, 16 kHz | 23.306 s |
| `racket.wav`, `table.wav`, `click.wav` | 3 | stereo, 44.1 kHz | 0.666 s |
| French `*.fr.wav` | 23 | mono, 44.1 kHz | 12.121 s |
| Portuguese `*.pt.wav` | 22 | stereo, 44.1 kHz | 11.767 s |

50 files have ordinary `fmt ` + `data` chunks, 22 add a trailing `LIST`, and `click.wav` has an 18-byte `fmt ` chunk plus `fact` before `data`. Use a real RIFF loader, not `data` at a fixed offset. PCM sample endian is little-endian; no conversion is needed in Go on any architecture if decoded as WAV rather than cast memory.

`Sound.cpp:92-145` loads:

- Effects: `racket`, `table`, `click`.
- Score cues: `loveall`, `all`, and `zero`..`twenty`, `twentyone`, `thirty` (the number array has holes).
- Localized names through gettext (`wav/%s.wav` translated to `.fr`/`.pt` variants).

The French set lacks `thirty.fr.wav`; Portuguese lacks `twentyone.pt.wav` and `thirty.pt.wav`. Define fallback-to-base behavior rather than failing startup. No opening OGG is present, so there is no original music file to bundle from this snapshot. `CREDITS:18-19` credits Hideaki Tanabe for that music, but absence means it is not an available asset here.

### raylib-go playback

For an embedded file:

```go
wave := rl.LoadWaveFromMemory(".wav", data, int32(len(data)))
sound := rl.LoadSoundFromWave(wave)
rl.UnloadWave(wave) // raylib copied/converted samples into the Sound
if !rl.IsSoundValid(sound) { /* asset/device error */ }
```

This works across 16/44.1 kHz and mono/stereo: raylib converts to the audio device format in `LoadSoundFromWave` (`raudio.c:961-997`). `rl.LoadSound(path)` is equivalent for loose files. Keep short score/effect sounds preloaded; do not use `Music` for these cues. Original effects and score use separate logical channels 0 and 1, score clips are queued (`Sound.cpp:179-318`), and pan/distance are camera-relative (`Sound.cpp:184-204`). Raylib `SetSoundPan`/`SetSoundVolume` can approximate this; exact SDL_Mixer angle/distance attenuation needs a small voice manager, not one pan based solely on world X.

The currently copied 28 base WAVs in `assets/wav` are byte-identical to their originals (independent hash check during this audit). No transcoding is needed for the playable slice.

## raylib-go rendering design

### Recommended data flow

1. **Read/decode phase:** `fs.FS` + explicit paths; optionally `//go:embed assets` so cwd does not matter. Original startup changes cwd after probing `Parts/model/head01.dat` (`main.cpp:95-126`), which a port should not imitate.
2. **Parse DAT:** retain original indexed points/faces and corner normals for validation; generate an unindexed triangle stream. For each face emit `(0,1,2)` and, for a quad, `(0,2,3)`; copy its C color and original corner normal to each output vertex. This naturally supports per-face colors and split normals.
3. **Create mesh:** set `VertexCount=3*triangleCount`, `TriangleCount=triangleCount`; fill `Vertices`, `Normals`, `Colors`; leave indices nil (uint16 indices would also fit this small asset, but split corners are still required). Leave UVs nil for current DATs.
4. **Upload once after GL init:** `rl.UploadMesh(&mesh,false)`, then `rl.DrawMesh(mesh,material,worldMatrix)` for each rigid part with `rl.LoadMaterialDefault()` and white material tint. Per-vertex RGBA carries the palette.
5. **Cache assets:** 20 meshes shared by both players and all clips; eight motion descriptors each with center matrices and eight quaternion tracks. Do not create GPU meshes per frame or per swing.
6. **Draw hierarchy:** evaluate player transform -> swing diff -> center -> bone transforms exactly as above. Keep original transform composition order and test against known transformed points. Port leg IK as geometry transforms, not a generic raylib skeleton.
7. **Shutdown:** `rl.UnloadMesh` for each cached mesh; unload materials/textures/sounds as appropriate. In raylib-go v0.63.0, `UploadMesh` records Go-managed VAO IDs and `UnloadMesh` avoids freeing Go-owned CPU slices (`compat.go:17-97`). Keep the backing slices alive while using those meshes; verify this ownership contract again if upgrading bindings.

Pseudocode for one chest/head/arm subtree (not a drop-in full loader):

```go
centerWorld := rl.MatrixMultiply(clip.center[frame], playerRoot)
chestWorld := rl.MatrixMultiply(clip.chest[frame], centerWorld)
rl.DrawMesh(chest.mesh, material, chestWorld)

headWorld := rl.MatrixMultiply(clip.head[frame], chestWorld)
rl.DrawMesh(head.mesh, material, headWorld)
// Continue shoulder -> elbow -> hand/racket from chestWorld in the same way.
```

In raylib's column-vector convention, `MatrixMultiply(A,B)` computes `A*B` while `Vector3Transform(v,M)` computes `M*v`; therefore **child-local is the first argument and parent-world is second**. This matches OpenGL's post-multiplied `model = parent*local` hierarchy and raylib's `rlTranslatef` implementation. Test this with translation+scale rather than symmetric rotations. `DrawMesh` also composes with raylib's current transform (`rmodels.c`, `matModel = MatrixMultiply(transform, rlGetMatrixTransform())`). Avoid simultaneously duplicating the same parent transform in `world` and the rlgl matrix stack.

### Alternatives considered

- **`rl.LoadModel` direct:** no. DAT/affine/quaternion are custom and unsupported; OBJ/IQM/GLTF support does not help without conversion.
- **Offline OBJ export:** acceptable for a static model viewer, but discards clips/hierarchy unless a second manifest is written. No benefit at runtime.
- **Offline GLTF 2.0 + skin:** useful only in a later asset-authoring pipeline. It requires defining a valid skeleton, inverse bind matrices, procedural leg IK (or baking it), vertex colors, and all clips. A converter is significantly more work than the direct loader and introduces fidelity risk.
- **Port the whole CHIYO loader:** not justified. It is a command language (`load texture/polyhedron/anim`, `create body`) with `-c/-t/-m/-pre/-post` options (`loadparts.cpp:274-533`) and baked whole-part affine animation (`loadparts.cpp:774-860`), but `Parts/body.txt` is missing. Normal Windows Makefile defines CHIYO, while normal non-CHIYO build path uses the shipped DAT/quaternion rig (`Makefile.nt:41-42`; `PlayerView.cpp:97-117`).
- **Use rlgl immediate mode:** possible, and `rl.Begin/Vertex3f/Normal3f/Color4ub` resembles the C++ calls, but cached `DrawMesh` is smaller overhead and a better modernization baseline. Original wireframe silhouette selection can be retained as a separate line mesh (`parts.cpp:1247-1280`).

### Transparency and lighting

Raylib's default material is not fixed-function OpenGL lighting. For the first playable original-asset render, unlit vertex colors are acceptable as a diagnostic baseline. For faithfulness, implement the original ambient/diffuse/specular light model in the court shader (initial light at `(-2*TABLEWIDTH,TABLELENGTH/2,3)` and attenuation at `BaseView.cpp:375-400`) or a clearly labeled modern approximation.

Player colors have alpha ~0.498. When global blending is enabled, both players can therefore be translucent; additionally, the local player's `MODEL_TRANSPARENT` branch enables culling and disables depth testing/writes (`PlayerView.cpp:534-580`; global pass state is in `BaseView.cpp:382-387,521-562`). Do not draw all players with one stock alpha/depth state and expect parity. Stage opaque assets first, then reproduce transparent/wire/arm-only modes explicitly. Alpha meshes need deliberate ordering; original `RENDEREDGE` is compile-time 0, so reverse-face black outline code is not active in normal rendering (`parts.cpp:63,1284-1335`).

## Licensing and distribution implications

This is practical engineering guidance, not legal advice.

- Canonical game files such as `PlayerView.cpp:8-22`, `LoadImage.cpp:8-22`, and `Sound.cpp:8-22` say **GPL version 2 or (at your option) any later version**. `csmash/COPYING` is GPLv2. The current port's root `LICENSE` is also GPLv2.
- The model/image/audio files generally contain no embedded license statements. Their presence in the GPL source distribution supports treating them as part of that distribution; it does **not** establish a separate CC0/MIT asset grant. `AUTHORS` names KANNA Yoshihiro. `CREDITS:1-2` credits yotsuya with datafile/compression/shading work, `CREDITS:8-9` credits Pavel Bibergal for a wall texture, and `CREDITS:15-16` credits Dan for the player-model prototype.
- `parts.cpp`, `parts.h`, and `loadparts.cpp` carry an ESESoft BSD-style notice (3-clause-like grant with non-endorsement clause). If porting those algorithms/code, retain that notice and disclaimer in the relevant source/notice files in addition to GPL obligations for the combined derivative work. Do not apply that header to images, WAVs, or unrelated game code.
- For verbatim asset redistribution, retain `COPYING`, source provenance (upstream URL + audited commit), copyright/credits, and no-warranty notices. GPLv2 section 1 is explicit about notices and supplying the license (`COPYING:79-85`).
- For modified assets (palette changes, re-encoding, atlas creation, converted meshes), keep a machine-readable asset manifest with original SHA-256, source path, transformation tool/script, date, and output SHA-256. Mark modified source files with change/date notices per GPLv2 section 2(a), and license the distributed derivative work under the applicable GPL terms (`COPYING:90-122`). Converting DAT to GLTF or WAV to OGG is a format change, not a license cleanse.
- Binary releases need complete corresponding source and build/install scripts under GPLv2 section 3, or the applicable valid written offer (`COPYING:134-170`). Include original asset inputs **and conversion scripts** when those are the preferred form for modification/rebuilding. A public source link paired with the exact release is the simplest operational approach; confirm compliance for the actual distribution channel.
- raylib-go itself uses a zlib-style license and is GPL-compatible as a dependency. Retain its notice when redistributing its source; acknowledgment in product documentation is appreciated but not required by that license. Also inventory licenses of transitive bundled C libraries/fonts before release.
- Do not remove upstream names or claim original authorship of the models, wall textures, voices, or code. "Modern port based on CannonSmash" with clear modification notes is appropriate.

## Minimal first playable asset set

For original-asset 3D gameplay without legacy menus:

```text
assets/
  Parts/model/                  # all 24 DATs (20 used + 4 harmless shipped extras)
  Parts/Fnormal/                # center affine + 8 required quaternions
  Parts/Bnormal/                # same 9
  Parts/Fdrive/                 # same 9
  Parts/Fcut/                   # same 9
  Parts/Bcut/                   # same 9
  Parts/Fpeck/                  # same 9
  Parts/Bpeck/                  # same 9
  Parts/Fsmash/                 # same 9
  images/{Floor,Left,Front,Right,Back}.jpg
  wav/{racket,table,click,loveall,all}.wav
  wav/{zero,one,two,three,four,five,six,seven,eight,nine,ten}.wav
  wav/{eleven,twelve,thirteen,fourteen,fifteen,sixteen,seventeen}.wav
  wav/{eighteen,nineteen,twenty,twentyone,thirty}.wav
  THIRD_PARTY_NOTICES.md         # provenance/credits and modifications
```

72 required motion files = 8 clips * 9. Including all 198 affine files is unnecessary at runtime; preserving them in the upstream/source archive is cheap. Do not require `body.txt`, opening OGG, `FSpeck`, `FSside1`, or `FSside2` for startup.

## Validation gates and staged plan

### Gate A: byte/parser tests (no rendering)

- Assert exactly 24 DATs, sequential point IDs, 3/4 indices per face, valid C indices, and totals 850 points/1,095 faces.
- Assert eight clips have nine required tracks and every required track has 50 frames.
- Assert first head quaternion and center matrix against values quoted above, including negated w and translation row/column placement.
- Assert output triangulation is 1,478 triangles for all DATs and 1,158 for the 20 active DATs.
- Compare normal generation with a tiny Go transcription of `getNormal()` on `head01.dat`, especially split/hard edges.
- Decode all five court JPEGs and all 73 WAVs; validate RIFF chunks rather than assuming a 44-byte header.
- PNM tests: one P4 with row padding, one P5 with GIMP comment, `Title.ppm` P6, and one headerless hex file with explicit manifest dimensions.

### Gate B: static original-asset scene

- Procedural table/net/legs/markings and five original room textures.
- Original ball sphere and shadow.
- Both players at frame 1 with original meshes/colors; no animation yet.
- One Z-up implementation or one consistently tested `(x,z,-y)` conversion boundary.
- Screenshot/golden transformed-vertex checks: table corners, ball radius/height, racket bounds, head/chest positions.

### Gate C: gameplay animation/audio

- Bind swing type/counter to the eight clips; retain procedural leg IK and player-facing transform.
- Implement normal fallback and explicitly decide missing serve-clip aliases.
- Wire racket/table/contact cues to simulation events and queue score speech. Verify no startup failure on non-English missing score files.
- Add original transparent/wire/arm-only modes only after opaque animation is correct.

### Gate D: modernization after parity

- Correct aspect ratio, configurable cameras, mipmapped/anisotropic court textures if desired, modern lighting, anti-aliased net, improved shadows.
- Optional shader toon lighting using 256x1 `animelight.jpg` (original CHIYO/normal paths use different intensity formulas; `loadparts.cpp:149-169,632-739`, `parts.cpp:926-949`).
- Only then consider rebuilt/glTF characters, PNG/WebP texture atlases, or compressed audio, keeping originals and reproducible conversion scripts.

## Surprises / traps checklist

- [x] No `.parts` files; normal player assets are ASCII DAT + affine + quaternion.
- [x] `body.txt` required by CHIYO is absent; do not block the port on that path.
- [x] No model binary endian issue; all mesh/animation numbers are text. WAV PCM and container headers are little-endian by specification.
- [x] One display list only, for floor geometry; no baked model display lists.
- [x] Table/net/legs/ball are procedural, not missing mesh assets.
- [x] Player has no texture UVs in shipped DATs; per-face palette is authoritative.
- [x] 190 per-part affine files are unused by the normal renderer; only eight center affine files are needed.
- [x] Four joint DATs are unused; legs are procedural IK.
- [x] Three serve-motion directories are referenced but absent.
- [x] Quaternion w is negated at load; affine memory is already OpenGL-compatible.
- [x] Fractional quaternion interpolation has a nonstandard hemisphere test and no normalize; integer gameplay frames avoid the issue.
- [x] 26 `.ppm` files are headerless hex bitmap dumps, not PNM.
- [x] Raylib PNM is disabled by default here and `.pbm` is not an enabled extension.
- [x] `click.wav` has extra chunks; RIFF parsing must not assume fixed offsets.
- [x] Original table/translucent-player passes use nonstandard depth/blend state; a stock alpha material is not pixel-faithful.
- [x] Opening music is referenced and credited but absent.
- [x] Root `Parts/` legacy baked models and root `wav/` duplicates should not be confused with canonical `csmash/` runtime assets.
