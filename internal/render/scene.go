// Package render contains the replaceable CannonSmash presentation layer.
// Simulation coordinates use Z-up; all conversion to raylib's Y-up happens here.
package render

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/jgbrwn/cannonsmash-modern-port/assets"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/original"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

var (
	Ink       = color.RGBA{8, 15, 20, 255}
	Paper     = color.RGBA{232, 240, 235, 255}
	Muted     = color.RGBA{137, 157, 157, 255}
	Mint      = color.RGBA{94, 227, 181, 255}
	Gold      = color.RGBA{249, 193, 91, 255}
	Blue      = color.RGBA{39, 111, 130, 255}
	Coral     = color.RGBA{225, 99, 83, 255}
	floor     = color.RGBA{18, 29, 34, 255}
	courtRed  = color.RGBA{72, 48, 48, 255}
	steel     = color.RGBA{48, 65, 70, 255}
	lineWhite = color.RGBA{216, 229, 218, 255}
)

type Vec3 struct{ X, Y, Z float64 }

type PlayerView struct {
	Position  Vec3
	Velocity  Vec3
	Side      int
	Swing     int
	SwingType int
	Forehand  bool
	Rallies   int
}

type Frame struct {
	Ball          Vec3
	PreviousBall  Vec3
	BallStatus    int
	BallSpin      [2]float64
	Target        Vec3
	Players       [2]PlayerView
	Time          float64
	Trail         []Vec3
	ShowTrail     bool
	ShowTarget    bool
	CameraMode    int
	CameraOrbit   float64
	CameraZoom    float64
	Quality       int
	Impact        float64
	OriginalModel bool
	PlayerStates  [2]sim.PlayerState
	BodyOffsets   [2]sim.BodyOffset
}

type Scene struct {
	camera   rl.Camera3D
	shader   rl.Shader
	enabled  bool
	original *original.PlayerRenderer
}

func NewScene() *Scene {
	s := &Scene{}
	s.camera = rl.NewCamera3D(v(0, -3.8, 2.3), v(0, 0, .72), v(0, 0, 1), 48, rl.CameraPerspective)
	vs, vsErr := assets.Read("shaders/court.vs")
	fs, fsErr := assets.Read("shaders/court.fs")
	if vsErr != nil || fsErr != nil {
		panic("embedded court shader missing")
	}
	s.shader = rl.LoadShaderFromMemory(string(vs), string(fs))
	s.enabled = s.shader.ID > 0
	if models, err := original.NewPlayerRenderer(); err == nil {
		s.original = models
		if s.enabled {
			s.original.SetShader(s.shader)
		}
	}
	return s
}

func (s *Scene) Close() {
	if s.original != nil {
		s.original.Close()
	}
	if s.enabled {
		rl.UnloadShader(s.shader)
	}
}

func v(x, y, z float64) rl.Vector3 {
	// original (x, y, z) -> raylib (x, z, -y)
	return rl.NewVector3(float32(x), float32(z), float32(-y))
}

func (s *Scene) Camera() rl.Camera3D { return s.camera }

func (s *Scene) updateCamera(f Frame) {
	near := f.Players[0].Position
	var eye, look rl.Vector3
	switch f.CameraMode {
	case 1: // broadcast
		eye = v(-4.9+f.CameraOrbit, -4.6, 4.8+f.CameraZoom)
		look = v(0, 0, .65)
	case 2: // original first-person inspired
		eye = v(near.X*.7, near.Y-1.25, 1.65)
		look = v(f.Ball.X*.18, .5, .9)
	default: // tactical, the readable default
		eye = v(near.X*.14+f.CameraOrbit, -4.15-f.CameraZoom, 2.75+f.CameraZoom*.45)
		look = v(near.X*.1, .05, .67)
	}
	s.camera.Position = eye
	s.camera.Target = look
}

func (s *Scene) Draw(f Frame) {
	s.updateCamera(f)
	if s.enabled {
		rl.SetShaderValue(s.shader, rl.GetShaderLocation(s.shader, "viewPos"), []float32{s.camera.Position.X, s.camera.Position.Y, s.camera.Position.Z}, rl.ShaderUniformVec3)
		rl.SetShaderValue(s.shader, rl.GetShaderLocation(s.shader, "lightPos"), []float32{-3, 7, 3}, rl.ShaderUniformVec3)
		rl.SetShaderValue(s.shader, rl.GetShaderLocation(s.shader, "ambient"), []float32{.42}, rl.ShaderUniformFloat)
		rl.BeginShaderMode(s.shader)
	}
	rl.BeginMode3D(s.camera)
	s.drawArena(f)
	s.drawTable(f)
	s.drawShadows(f)
	if f.OriginalModel && s.original != nil {
		for i := range f.PlayerStates {
			s.original.DrawPlayerDiff(f.PlayerStates[i], f.BodyOffsets[i])
		}
	} else {
		for i := range f.Players {
			s.drawPlayer(f.Players[i], f.Quality)
		}
	}
	s.drawBall(f)
	rl.EndMode3D()
	if s.enabled {
		rl.EndShaderMode()
	}
}

func cube(p rl.Vector3, x, y, z float64, c color.RGBA) {
	rl.DrawCube(p, float32(x), float32(z), float32(y), c)
}

func (s *Scene) drawArena(f Frame) {
	cube(v(0, 0, -.16), 14, 18, .28, floor)
	cube(v(0, 0, -.008), 4.9, 7.7, .025, courtRed)
	if f.Quality == 0 {
		// Low keeps a readable boundary and two walls, avoiding 60 tiny draw
		// calls that are mostly invisible behind the table on older GPUs.
		for _, x := range []float64{-5.6, 5.6} {
			cube(v(x, 0, .65), .035, 15, 1.3, color.RGBA{13, 23, 28, 255})
		}
		return
	}
	// Court boundary and service-box-inspired geometry.
	for _, x := range []float64{-2.25, 2.25} {
		cube(v(x, 0, .009), .025, 7.25, .009, color.RGBA{130, 94, 82, 255})
	}
	for _, y := range []float64{-3.61, 3.61} {
		cube(v(0, y, .009), 4.525, .025, .009, color.RGBA{130, 94, 82, 255})
	}
	for i := -7; i <= 7; i++ {
		y := float64(i)
		for _, x := range []float64{-5.6, 5.6} {
			cube(v(x, y, .65), .025, .65, 1.3, color.RGBA{13, 23, 28, 255})
			cube(v(x, y, 1.31), .04, .65, .035, color.RGBA{44, 70, 72, 255})
		}
	}
	// Light pools, deliberately geometry-based to remain cheap on old GPUs.
	for _, y := range []float64{-4.8, 4.8} {
		cube(v(0, y, 2.8), 4.8, .05, .06, color.RGBA{99, 142, 139, 255})
	}
}

func (s *Scene) drawTable(f Frame) {
	const w, l, h = 1.525, 2.74, .76
	cube(v(0, 0, h-.045), w, l, .09, Blue)
	// Fine edge band and regulation markings are meshes, not a texture filter.
	cube(v(0, 0, h-.079), w+.012, l+.012, .018, color.RGBA{25, 49, 55, 255})
	for _, x := range []float64{-w/2 + .01, w/2 - .01} {
		cube(v(x, 0, h+.001), .018, l, .003, lineWhite)
	}
	for _, y := range []float64{-l/2 + .01, l/2 - .01} {
		cube(v(0, y, h+.001), w, .018, .003, lineWhite)
	}
	cube(v(0, 0, h+.001), .006, l, .002, color.RGBA{177, 207, 199, 255})
	for _, x := range []float64{-.54, .54} {
		for _, y := range []float64{-.96, .96} {
			cube(v(x, y, .36), .055, .065, .71, steel)
			cube(v(x, y, .025), .18, .25, .05, color.RGBA{24, 36, 39, 255})
		}
	}
	cube(v(0, 0, .53), 1.15, .045, .065, steel)
	cube(v(0, 0, .51), .045, 2.25, .065, steel)
	// Net posts and tension cable.
	for _, x := range []float64{-w/2 - .065, w/2 + .065} {
		rl.DrawCylinderEx(v(x, 0, h-.01), v(x, 0, h+.18), .014, .014, 10, steel)
	}
	cube(v(0, 0, h+.075), w+.13, .008, .145, color.RGBA{20, 32, 35, 230})
	cube(v(0, 0, h+.151), w+.15, .016, .009, lineWhite)
	// Sparse mesh catches highlights without hundreds of lines.
	netLines := 12
	if f.Quality == 0 {
		netLines = 6
	}
	if f.Quality == 2 {
		netLines = 20
	}
	for i := -netLines; i <= netLines; i++ {
		x := float64(i) * (w / float64(netLines*2))
		rl.DrawLine3D(v(x, -.006, h+.008), v(x, -.006, h+.148), color.RGBA{84, 101, 99, 170})
	}
	if f.Quality > 0 {
		for i := 1; i < 5; i++ {
			z := h + float64(i)*.029
			rl.DrawLine3D(v(-w/2, -.006, z), v(w/2, -.006, z), color.RGBA{84, 101, 99, 150})
		}
	}
}

func disc(center rl.Vector3, radius float32, c color.RGBA, quality int) {
	// Cylinder's raylib axis is Y (our vertical), ideal for soft blob shadows.
	slices := int32(12)
	if quality == 2 {
		slices = 28
	}
	rl.DrawCylinder(center, radius, radius, .001, slices, c)
}

func (s *Scene) drawShadows(f Frame) {
	for _, p := range f.Players {
		disc(v(p.Position.X+.05, p.Position.Y+.07, .011), .29, color.RGBA{5, 10, 12, 100}, f.Quality)
	}
	b := f.Ball
	if b.Z > .02 {
		z := .015
		y := b.Y
		if b.Y > -1.37 && b.Y < 1.37 && b.X > -.7625 && b.X < .7625 {
			z = .766
		}
		r := .022 + math.Min(.07, math.Max(0, b.Z-z)*.025)
		disc(v(b.X+.025, y+.03, z), float32(r), color.RGBA{3, 9, 12, 145}, f.Quality)
	}
}

func limb(a, b rl.Vector3, r float64, c color.RGBA, quality int) {
	rings, slices := int32(5), int32(8)
	if quality == 0 {
		rings, slices = 3, 6
	}
	if quality == 2 {
		rings, slices = 8, 12
	}
	rl.DrawCapsule(a, b, float32(r), rings, slices, c)
}

func (s *Scene) drawPlayer(p PlayerView, quality int) {
	x, y := p.Position.X, p.Position.Y
	shirt := Mint
	trim := color.RGBA{21, 71, 65, 255}
	if p.Side < 0 {
		shirt, trim = Coral, color.RGBA{100, 38, 38, 255}
	}
	skin := color.RGBA{194, 149, 116, 255}
	shorts := color.RGBA{24, 34, 41, 255}
	if p.Side < 0 {
		skin = color.RGBA{152, 111, 87, 255}
	}
	// Entire body faces the net; near-side back is subtly branded by trim.
	bob := math.Min(.025, math.Hypot(p.Velocity.X, p.Velocity.Y)*.004)
	swing := 0.0
	if p.Swing > 0 {
		swing = math.Sin(math.Min(1, float64(p.Swing)/30) * math.Pi)
	}
	handSign := .28
	if !p.Forehand {
		handSign = -.28
	}
	handX := x + handSign*float64(p.Side)
	handY := y - float64(p.Side)*(.1+swing*.23)
	handZ := 1.06 + swing*.22
	// Legs, shoes and split athletic stance.
	for _, side := range []float64{-1, 1} {
		hip := v(x+side*.105, y, .83+bob)
		knee := v(x+side*.13, y+side*.045, .46)
		ankle := v(x+side*.17, y+side*.08, .105)
		limb(hip, knee, .082, shorts, quality)
		limb(knee, ankle, .058, skin, quality)
		cube(v(x+side*.17, y-float64(p.Side)*.04+side*.08, .065), .14, .25, .09, color.RGBA{184, 194, 188, 255})
	}
	// Tapered-looking torso assembled from two rounded volumes.
	torsoRings, torsoSlices := sphereDetail(quality, 7, 10)
	rl.DrawCapsule(v(x, y, .88+bob), v(x, y, 1.23+bob), .19, torsoRings, torsoSlices, shirt)
	cube(v(x, y-float64(p.Side)*.174, 1.12+bob), .22, .012, .045, trim)
	headRings, headSlices := sphereDetail(quality, 10, 14)
	rl.DrawSphereEx(v(x, y, 1.43+bob), .115, headRings, headSlices, skin)
	// Hair cap and a tiny forward-facing nose create orientation at distance.
	rl.DrawSphereEx(v(x, y+float64(p.Side)*.018, 1.475+bob), .112, 8, 12, color.RGBA{30, 28, 27, 255})
	noseRings, noseSlices := sphereDetail(quality, 6, 8)
	rl.DrawSphereEx(v(x, y-float64(p.Side)*.106, 1.425+bob), .025, noseRings, noseSlices, skin)
	for _, side := range []float64{-1, 1} {
		shoulder := v(x+side*.18, y, 1.22+bob)
		if (side > 0) == (handSign > 0) {
			elbow := v(x+handSign*float64(p.Side)*.72, y-float64(p.Side)*.03, 1.02+bob)
			limb(shoulder, elbow, .06, shirt, quality)
			limb(elbow, v(handX, handY, handZ), .045, skin, quality)
		} else {
			elbow := v(x+side*.27, y, .99+bob)
			limb(shoulder, elbow, .06, shirt, quality)
			limb(elbow, v(x+side*.24, y-float64(p.Side)*.08, .87+bob), .043, skin, quality)
		}
	}
	// Paddle face points toward the net, with a readable coral rubber surface.
	rl.DrawCylinderEx(v(handX, handY, handZ-.09), v(handX, handY, handZ+.03), .018, .018, 8, color.RGBA{95, 59, 36, 255})
	paddle := v(handX, handY-float64(p.Side)*.018, handZ+.10)
	// Flat ellipsoid reads naturally from either camera and animates without assets.
	rl.DrawSphereEx(paddle, .092, 10, 16, color.RGBA{172, 48, 45, 255})
	rl.DrawLine3D(v(handX, handY, handZ+.02), paddle, color.RGBA{87, 50, 34, 255})
}

func (s *Scene) drawBall(f Frame) {
	if f.ShowTrail && len(f.Trail) > 1 && f.Quality > 0 {
		for i := 1; i < len(f.Trail); i++ {
			a := f.Trail[i-1]
			b := f.Trail[i]
			alpha := uint8(12 + 100*i/len(f.Trail))
			rl.DrawLine3D(v(a.X, a.Y, a.Z), v(b.X, b.Y, b.Z), color.RGBA{249, 210, 132, alpha})
		}
	}
	rings, slices := sphereDetail(f.Quality, 10, 12)
	rl.DrawSphereEx(v(f.Ball.X, f.Ball.Y, f.Ball.Z), .024, rings, slices, color.RGBA{255, 242, 197, 255})
	if f.Impact > 0 && f.Quality == 2 {
		rl.DrawSphereWires(v(f.Ball.X, f.Ball.Y, f.Ball.Z), float32(.04+f.Impact*.08), 6, 10, rl.Fade(Gold, float32(f.Impact)))
	}
	if f.ShowTarget {
		t := f.Target
		center := v(t.X, t.Y, .768)
		_, segments := sphereDetail(f.Quality, 0, 16)
		for i := int32(0); i < segments; i++ {
			a := float64(i) * 2 * math.Pi / float64(segments)
			b := float64(i+1) * 2 * math.Pi / float64(segments)
			p := rl.Vector3Add(center, rl.NewVector3(float32(math.Cos(a)*.075), 0, float32(math.Sin(a)*.075)))
			q := rl.Vector3Add(center, rl.NewVector3(float32(math.Cos(b)*.075), 0, float32(math.Sin(b)*.075)))
			rl.DrawLine3D(p, q, Gold)
		}
		rl.DrawLine3D(v(t.X-.03, t.Y, .769), v(t.X+.03, t.Y, .769), Gold)
		rl.DrawLine3D(v(t.X, t.Y-.03, .769), v(t.X, t.Y+.03, .769), Gold)
	}
}

func sphereDetail(quality, rings, slices int) (int32, int32) {
	if quality == 0 {
		return int32(maxInt(3, rings-3)), int32(maxInt(6, slices-4))
	}
	if quality == 2 {
		return int32(rings + 5), int32(slices + 8)
	}
	return int32(rings), int32(slices)
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
