// Package app wires fixed-step input, simulation, presentation and sound.
package app

import (
	"flag"
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/audio"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/render"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

type screen int

const (
	menuScreen screen = iota
	playScreen
	helpScreen
)

type Game struct {
	screen          screen
	match           *sim.Match
	scene           *render.Scene
	hud             *render.HUD
	sound           *audio.Bank
	level           sim.Level
	quality, camera int
	menuSelection   int
	paused          bool
	debug           bool
	showTrail       bool
	originalModel   bool
	trail           []render.Vec3
	accumulator     float64
	last            time.Time
	input           sim.Input
	message         string
	messageTime     float64
	impact          float64
	elapsed         float64
	quit            bool
	demo            bool
	autoExit        int
	shotPath        string
	shotTaken       bool
	flags           configFlags
}

type configFlags struct {
	mute               bool
	width, height, fps int
}

func Run() error {
	var f configFlags
	flag.BoolVar(&f.mute, "mute", false, "disable audio")
	flag.IntVar(&f.width, "width", 1280, "window width")
	flag.IntVar(&f.height, "height", 800, "window height")
	flag.IntVar(&f.fps, "fps", 120, "maximum rendering FPS; simulation remains 100 Hz")
	demo := flag.Bool("demo", false, "start directly in a match (also useful for smoke tests)")
	exit := flag.Int("smoke-frames", 0, "exit after N frames (testing only)")
	shot := flag.String("screenshot", "", "save a screenshot before exiting (testing only)")
	flag.Parse()
	if f.width < 640 || f.height < 400 || f.fps < 30 {
		return fmt.Errorf("minimum window 640x400 and fps 30")
	}
	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagMsaa4xHint | rl.FlagVsyncHint)
	rl.InitWindow(int32(f.width), int32(f.height), "CannonSmash Modern — Original spirit. Modern court.")
	if !rl.IsWindowReady() {
		return fmt.Errorf("could not create an OpenGL window")
	}
	defer rl.CloseWindow()
	rl.SetWindowMinSize(640, 400)
	rl.SetExitKey(0)
	rl.SetTargetFPS(int32(f.fps))
	g := &Game{scene: render.NewScene(), hud: render.NewHUD(), sound: audio.New(!f.mute), quality: 1, showTrail: true, originalModel: true, last: time.Now(), flags: f, demo: *demo, autoExit: *exit, shotPath: *shot}
	defer g.scene.Close()
	defer g.hud.Close()
	defer g.sound.Close()
	g.newMatch()
	if *demo {
		g.screen = playScreen
	}
	rl.SetMousePosition(f.width/2, f.height/2)
	g.input.MouseX, g.input.MouseY = float64(f.width)/2, float64(f.height)/2
	return g.loop()
}

func (g *Game) newMatch() {
	cfg := sim.DefaultConfig()
	cfg.Level, cfg.Points, cfg.Seed = g.level, 11, 42
	// Keep the original 800x600 input space on every display. Scaling window
	// coordinates here preserves the original absolute-mouse sensitivity.
	cfg.WindowWidth, cfg.WindowHeight = 800, 600
	g.match = sim.NewMatch(cfg)
	g.trail = g.trail[:0]
	g.accumulator = 0
	g.paused = false
	g.message = ""
}

func (g *Game) loop() error {
	for frame := 0; !rl.WindowShouldClose() && !g.quit; frame++ {
		now := time.Now()
		dt := now.Sub(g.last).Seconds()
		g.last = now
		if dt > .1 {
			dt = .1
		} // do not spiral after a dragged window or breakpoint
		g.elapsed += dt
		g.globalInput()
		switch g.screen {
		case menuScreen:
			g.updateMenu()
		case helpScreen:
			g.updateHelp()
		case playScreen:
			g.updatePlay(dt)
		}
		g.draw()
		if g.autoExit > 0 && frame >= g.autoExit-1 {
			if g.shotPath != "" && !g.shotTaken {
				rl.TakeScreenshot(g.shotPath)
				g.shotTaken = true
			}
			break
		}
	}
	return nil
}

func (g *Game) globalInput() {
	if rl.IsKeyPressed(rl.KeyF11) {
		rl.ToggleBorderlessWindowed()
	}
	if rl.IsKeyPressed(rl.KeyM) {
		g.sound.Toggle()
	}
	if rl.IsKeyPressed(rl.KeyF2) {
		g.quality = (g.quality + 1) % 3
	}
	if rl.IsKeyPressed(rl.KeyC) && g.screen == playScreen {
		g.camera = (g.camera + 1) % 3
	}
	if rl.IsKeyPressed(rl.KeyF1) {
		g.debug = !g.debug
	}
	if rl.IsKeyPressed(rl.KeyT) {
		g.showTrail = !g.showTrail
	}
	if rl.IsKeyPressed(rl.KeyF4) {
		g.originalModel = !g.originalModel
	}
	if rl.IsKeyPressed(rl.KeyF3) {
		name := fmt.Sprintf("csmash-%d.png", time.Now().Unix())
		rl.TakeScreenshot(name)
		g.message, g.messageTime = "Screenshot saved: "+name, 2
	}
}

func (g *Game) updateMenu() {
	items := []render.MenuItem{
		{Label: "PLAY VS COMPUTER", Detail: "One game to 11  /  original PenAttack opponent", Key: "ENTER"},
		{Label: "DIFFICULTY  /  " + levelName(g.level), Detail: "Original movement, planning and error parameters", Key: "D"},
		{Label: "HOW TO PLAY", Detail: "Mouse movement  /  three swings  /  keyboard placement", Key: "H"},
		{Label: "GRAPHICS  /  " + qualityName(g.quality), Detail: "Scalable detail without changing the simulation", Key: "G"},
	}
	if clicked := menuHit(len(items)); clicked >= 0 {
		g.menuSelection = clicked
		g.activateMenu()
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.menuSelection = (g.menuSelection + 1) % len(items)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		g.menuSelection = (g.menuSelection + len(items) - 1) % len(items)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		g.activateMenu()
	}
	if rl.IsKeyPressed(rl.KeyD) {
		g.level = (g.level + 1) % 3
	}
	if rl.IsKeyPressed(rl.KeyG) {
		g.quality = (g.quality + 1) % 3
	}
	if rl.IsKeyPressed(rl.KeyH) {
		g.screen = helpScreen
	}
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyQ) {
		g.quit = true
	}
}

func (g *Game) activateMenu() {
	switch g.menuSelection {
	case 0:
		g.newMatch()
		g.screen = playScreen
		g.last = time.Now()
		g.sound.Click()
	case 1:
		g.level = (g.level + 1) % 3
		g.sound.Click()
	case 2:
		g.screen = helpScreen
		g.sound.Click()
	case 3:
		g.quality = (g.quality + 1) % 3
		g.sound.Click()
	}
}

func (g *Game) updateHelp() {
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyH) {
		g.screen = menuScreen
	}
}

func (g *Game) updatePlay(dt float64) {
	if rl.IsKeyPressed(rl.KeyQ) {
		g.screen = menuScreen
		g.paused = false
		return
	}
	s := g.match.Snapshot()
	if s.GameOver && rl.IsKeyPressed(rl.KeyEnter) {
		g.newMatch()
		return
	}
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyP) || rl.IsKeyPressed(rl.KeyEnter) && !s.GameOver {
		g.paused = !g.paused
	}
	if g.paused {
		g.accumulator = 0
		return
	}
	mouse := rl.GetMousePosition()
	g.input.MouseX, g.input.MouseY = mapMouse(float64(mouse.X), float64(mouse.Y), rl.GetScreenWidth(), rl.GetScreenHeight())
	g.input.TargetKey = targetKey()
	g.input.Swing1 = rl.IsMouseButtonDown(rl.MouseButtonLeft)
	g.input.Swing2 = rl.IsMouseButtonDown(rl.MouseButtonMiddle)
	g.input.Swing3 = rl.IsMouseButtonDown(rl.MouseButtonRight)
	g.input.ServeType = rl.IsKeyDown(rl.KeySpace)
	if g.demo {
		g.demoInput()
	}
	g.accumulator += dt
	steps := 0
	for g.accumulator >= sim.Tick && steps < 12 {
		g.match.Step(g.input)
		g.accumulator -= sim.Tick
		steps++
		g.consumeEvents(g.match.Snapshot())
		if !g.demo {
			x, y := recenterMouse(g.input.MouseX, g.input.MouseY)
			g.input.MouseX, g.input.MouseY = x, y
			rl.SetMousePosition(int(x*float64(rl.GetScreenWidth())/800), int(y*float64(rl.GetScreenHeight())/600))
		}
	}
	g.messageTime -= dt
	g.impact = math.Max(0, g.impact-dt*3.5)
}

func (g *Game) demoInput() {
	// Demo is a launch smoke-test, not an aim-assist gameplay mode. Serve and
	// swing at the same cadence for several seconds to exercise every state.
	s := g.match.Snapshot()
	g.input.MouseX, g.input.MouseY = 400, 276
	g.input.Swing1 = s.Ball.Status == 3 && s.Human.Swing >= 9 && s.Human.Swing <= 11
	g.input.Swing3 = s.Ball.Status == 8 && s.Service > 0 && s.Human.Swing == 0
}

func (g *Game) consumeEvents(s sim.Snapshot) {
	for _, e := range s.Events {
		switch e.Kind {
		case sim.EventHit:
			g.sound.Racket(s.Ball.X.X)
			g.impact = 1
		case sim.EventBounce:
			g.sound.Table(s.Ball.X.X)
		case sim.EventNet:
			g.sound.Table(s.Ball.X.X)
		case sim.EventPoint:
			g.sound.Score(s.Score.Near, s.Score.Far)
			if s.GameOver {
				g.message = ""
			} else if e.Side > 0 {
				g.message = "YOUR POINT"
			} else {
				g.message = "CPU POINT"
			}
			g.messageTime = 1.4
		case sim.EventReset:
			g.trail = g.trail[:0]
		}
	}
}

func targetKey() rune {
	for {
		key := rl.GetKeyPressed()
		if key == 0 {
			break
		}
		if key >= 32 && key < 127 {
			r := rune(key)
			if r >= 'A' && r <= 'Z' {
				r += 'a' - 'A'
			}
			if strings.ContainsRune("1234567890qwertyuiopasdfghjkl;zxcvbnm,./", r) {
				return r
			}
		}
	}
	return 0
}

func (g *Game) draw() {
	rl.BeginDrawing()
	rl.ClearBackground(render.Ink)
	s := g.match.Snapshot()
	g.updateTrail(s)
	f := g.frame(s)
	g.scene.Draw(f)
	switch g.screen {
	case menuScreen:
		g.drawMenu()
	case helpScreen:
		g.drawHelp()
	case playScreen:
		hint := "Move with the mouse. Swing just before the ball reaches you."
		if s.Ball.Status == 8 && s.Service > 0 {
			hint = "YOUR SERVE  /  click to toss, then click again to strike"
		}
		if s.Ball.Status == 8 && s.Service < 0 {
			hint = "CPU SERVE  /  get ready"
		}
		if s.Ball.Status >= 6 && s.Ball.Status <= 7 && s.Service > 0 {
			hint = "TOSS IN FLIGHT  /  time your swing"
		}
		if g.messageTime > 0 {
			hint = g.message
		}
		if g.demo {
			hint = "LIVE SIMULATION DEMO  /  press Q for the main menu"
		}
		g.hud.Draw(render.HUDState{ScoreNear: s.Score.Near, ScoreFar: s.Score.Far, Service: s.Service, Level: levelName(g.level), ServeType: s.Human.SwingType, Status: s.Human.Status, FPS: int(rl.GetFPS()), Paused: g.paused, GameOver: s.GameOver, Winner: s.Winner, BallStatus: s.Ball.Status, Spin: [2]float64{s.Ball.Spin.X, s.Ball.Spin.Y}, Sound: g.sound.Enabled(), Quality: g.quality, Camera: g.camera, Hint: hint, Debug: g.debug})
	}
	rl.EndDrawing()
}

func (g *Game) updateTrail(s sim.Snapshot) {
	if s.Ball.Status < 0 || s.Ball.Status == 8 {
		return
	}
	p := render.Vec3(s.Ball.X)
	if len(g.trail) == 0 || math.Abs(p.X-g.trail[len(g.trail)-1].X)+math.Abs(p.Y-g.trail[len(g.trail)-1].Y)+math.Abs(p.Z-g.trail[len(g.trail)-1].Z) > .001 {
		g.trail = append(g.trail, p)
		if len(g.trail) > 28 {
			copy(g.trail, g.trail[1:])
			g.trail = g.trail[:28]
		}
	}
}

func (g *Game) frame(s sim.Snapshot) render.Frame {
	return render.Frame{Ball: render.Vec3(s.Ball.X), BallStatus: s.Ball.Status, BallSpin: [2]float64{s.Ball.Spin.X, s.Ball.Spin.Y}, Target: render.Vec3{X: s.Human.Target.X, Y: s.Human.Target.Y, Z: sim.TableHeight}, Players: [2]render.PlayerView{playerFrame(s.Human), playerFrame(s.CPU)}, Time: g.elapsed, Trail: g.trail, ShowTrail: g.showTrail, ShowTarget: g.screen == playScreen && !g.paused && !s.GameOver, CameraMode: g.camera, Quality: g.quality, Impact: g.impact, OriginalModel: g.originalModel, PlayerStates: [2]sim.PlayerState{s.Human, s.CPU}}
}

func playerFrame(p sim.PlayerState) render.PlayerView {
	return render.PlayerView{Position: render.Vec3(p.X), Velocity: render.Vec3(p.V), Side: p.Side, Swing: p.Swing, SwingType: p.SwingType, Forehand: p.Forehand}
}

func (g *Game) drawMenu() {
	items := []render.MenuItem{{Label: "PLAY VS COMPUTER", Detail: "One game to 11  /  original PenAttack opponent", Key: "ENTER"}, {Label: "DIFFICULTY  /  " + levelName(g.level), Detail: "Original movement, planning and error parameters", Key: "D"}, {Label: "HOW TO PLAY", Detail: "Mouse movement  /  three swings  /  keyboard placement", Key: "H"}, {Label: "GRAPHICS  /  " + qualityName(g.quality), Detail: "Scalable detail without changing the simulation", Key: "G"}}
	g.hud.DrawMenu("CANNONSMASH", "MODERN DESKTOP EDITION  /  0.1", "The original 100 Hz game. A sharper court.", items, g.menuSelection, "↑ ↓  SELECT     ENTER  CONFIRM     F11  FULLSCREEN     M  SOUND     Q  QUIT")
}

func (g *Game) drawHelp() {
	items := []render.MenuItem{{Label: "MOVE  /  MOUSE", Detail: "Position your player. Assisted backswing remains original.", Key: "01"}, {Label: "SWING  /  LEFT · MIDDLE · RIGHT", Detail: "Backhand / varied / forehand. Click to toss and again to serve.", Key: "02"}, {Label: "AIM  /  KEYBOARD GRID", Detail: "Rows set depth: 1–0 deep, Q–P long, A–; medium, Z–/ short.", Key: "03"}, {Label: "SERVE TYPE  /  SPACE", Detail: "Cycle normal, backspin and two sidespin serves before tossing.", Key: "04"}, {Label: "VIEW & TOOLS", Detail: "C camera  ·  F2 quality  ·  T trail  ·  F1 simulation  ·  F3 capture", Key: "05"}}
	g.hud.DrawMenu("HOW TO PLAY", "ORIGINAL CONTROLS, CLEARLY EXPLAINED", "Timing matters. Placement wins. Form affects shot accuracy.", items, -1, "ENTER / ESC  BACK     F11  FULLSCREEN     M  SOUND     ORIGINAL GPL-2.0+ GAME & ASSETS")
}

func levelName(l sim.Level) string { return [...]string{"EASY", "NORMAL", "HARD", "TSUBORISH"}[l] }
func qualityName(q int) string     { return [...]string{"LOW", "BALANCED", "HIGH"}[q] }

func menuHit(count int) int {
	if !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		return -1
	}
	w, height := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := w / 1280
	if scale < .8 {
		scale = .8
	}
	mouse := rl.GetMousePosition()
	for i := 0; i < count; i++ {
		y := height*.36 + float32(i)*83*scale
		if rl.CheckCollisionPointRec(mouse, rl.NewRectangle(w*.105, y, w*.47, 64*scale)) {
			return i
		}
	}
	return -1
}

func init() { runtime.LockOSThread() }
