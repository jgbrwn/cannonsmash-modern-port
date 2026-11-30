// Package app wires fixed-step input, simulation, presentation and sound.
package app

import (
	"flag"
	"fmt"
	"math"
	"runtime"
	"sort"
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
	setupScreen
	optionsScreen
)

type Game struct {
	screen           screen
	match            *sim.Match
	scene            *render.Scene
	hud              *render.HUD
	sound            *audio.Bank
	level            sim.Level
	setup            matchSetup
	setupSelection   int
	optionsSelection int
	quality, camera  int
	menuSelection    int
	paused           bool
	debug            bool
	showTrail        bool
	originalModel    bool
	bodyOffsets      [2]sim.BodyOffset
	trail            []render.Vec3
	accumulator      float64
	last             time.Time
	input            sim.Input
	message          string
	messageTime      float64
	impact           float64
	elapsed          float64
	quit             bool
	demo             bool
	autoExit         int
	shotPath         string
	shotTaken        bool
	flags            configFlags
	benchmark        benchmarkState
	settingsPath     string
	settingsMessage  string
	muteOverride     bool
	fullscreen       bool
}

type configFlags struct {
	mute               bool
	width, height, fps int
	benchmarkFrames    int
	benchmarkQuality   int
}

type benchmarkState struct {
	frames    []float64
	startTick uint64
	msaa      bool
	points    int
	serves    int
	hits      int
}

func Run() error {
	var f configFlags
	flag.BoolVar(&f.mute, "mute", false, "disable audio for this run without changing saved preference")
	noSave := flag.Bool("no-save", false, "do not load or save user settings (testing only)")
	settingsFile := flag.String("settings", "", "override settings file path (testing only)")
	flag.IntVar(&f.width, "width", 1280, "window width")
	flag.IntVar(&f.height, "height", 800, "window height")
	flag.IntVar(&f.fps, "fps", 120, "maximum rendering FPS; simulation remains 100 Hz")
	demo := flag.Bool("demo", false, "start directly in a match (also useful for smoke tests)")
	exit := flag.Int("smoke-frames", 0, "exit after N frames (testing only)")
	shot := flag.String("screenshot", "", "save a screenshot before exiting (testing only)")
	benchmarkFrames := flag.Int("benchmark-frames", 0, "benchmark N real frames and exit (testing only; 30 warmup frames)")
	benchmarkQuality := flag.Int("benchmark-quality", -1, "quality preset for -benchmark-frames: 0 low, 1 balanced, 2 high")
	flag.Parse()
	if f.width < 640 || f.height < 400 || f.fps < 30 {
		return fmt.Errorf("minimum window 640x400 and fps 30")
	}
	f.benchmarkFrames, f.benchmarkQuality = *benchmarkFrames, *benchmarkQuality
	if f.benchmarkFrames < 0 || f.benchmarkQuality < -1 || f.benchmarkQuality > 2 || (f.benchmarkFrames == 0 && f.benchmarkQuality >= 0) {
		return fmt.Errorf("benchmark requires positive frames and optional quality 0..2")
	}
	prefs, settingsPath, settingsWarning := loadPreferences(*settingsFile, *noSave)
	initialQuality := prefs.Quality
	if f.benchmarkQuality >= 0 {
		initialQuality = f.benchmarkQuality
	}
	flags := uint32(rl.FlagWindowResizable | rl.FlagVsyncHint)
	if initialQuality > 0 {
		flags |= rl.FlagMsaa4xHint
	}
	rl.SetConfigFlags(flags)
	rl.InitWindow(int32(f.width), int32(f.height), "CannonSmash Modern — Original spirit. Modern court.")
	if !rl.IsWindowReady() {
		return fmt.Errorf("could not create an OpenGL window")
	}
	defer rl.CloseWindow()
	rl.SetWindowMinSize(640, 400)
	rl.SetExitKey(0)
	rl.SetTargetFPS(int32(f.fps))
	setup := defaultMatchSetup()
	setup.ruleset, setup.points, setup.level = prefs.Ruleset, prefs.Points, prefs.Level
	setup.nearStyle, setup.farStyle = prefs.NearStyle, prefs.FarStyle
	sound := audio.NewWithOptions(audioOptions(prefs))
	sound.SetMuted(f.mute || prefs.Muted)
	g := &Game{scene: render.NewScene(), hud: render.NewHUD(), sound: sound, quality: initialQuality, camera: prefs.Camera, showTrail: prefs.Trail, originalModel: prefs.OriginalModel, setup: setup, level: prefs.Level, last: time.Now(), flags: f, demo: *demo || f.benchmarkFrames > 0, autoExit: *exit, shotPath: *shot, settingsPath: settingsPath, settingsMessage: settingsWarning, muteOverride: f.mute, fullscreen: prefs.Fullscreen}
	if *noSave || f.benchmarkFrames > 0 {
		g.settingsPath = ""
	}
	defer g.scene.Close()
	defer g.hud.Close()
	defer g.sound.Close()
	defer rl.ShowCursor()
	g.benchmark.msaa = rl.IsWindowState(rl.FlagMsaa4xHint)
	g.newMatch()
	if prefs.Fullscreen && f.benchmarkFrames == 0 && !rl.IsWindowState(rl.FlagBorderlessWindowedMode) {
		rl.ToggleBorderlessWindowed()
	}
	if g.demo {
		g.screen = playScreen
	}
	rl.SetMousePosition(f.width/2, f.height/2)
	g.input.MouseX, g.input.MouseY = 400, 300
	err := g.loop()
	g.savePreferences()
	return err
}

func (g *Game) newMatch() {
	cfg := sim.DefaultConfig()
	cfg.Ruleset, cfg.Level, cfg.Points, cfg.Seed = g.setup.ruleset, g.setup.level, g.setup.points, 42
	cfg.NearStyle, cfg.FarStyle = g.setup.nearStyle, g.setup.farStyle
	g.level = g.setup.level
	// Keep the original 800x600 input space on every display. Scaling window
	// coordinates here preserves the original absolute-mouse sensitivity.
	cfg.WindowWidth, cfg.WindowHeight = 800, 600
	g.match = sim.NewMatch(cfg)
	g.bodyOffsets = [2]sim.BodyOffset{}
	g.trail = g.trail[:0]
	g.accumulator = 0
	g.paused = false
	g.message = ""
	g.sound.ResetScore()
}

func (g *Game) loop() error {
	for frame := 0; !rl.WindowShouldClose() && !g.quit; frame++ {
		frameStart := time.Now()
		now := frameStart
		dt := now.Sub(g.last).Seconds()
		g.last = now
		if dt > .1 {
			dt = .1
		} // do not spiral after a dragged window or breakpoint
		g.elapsed += dt
		g.globalInput()
		g.updateCursorVisibility()
		g.sound.Update()
		switch g.screen {
		case menuScreen:
			g.updateMenu()
		case helpScreen:
			g.updateHelp()
		case setupScreen:
			g.updateSetup()
		case optionsScreen:
			g.updateOptions()
		case playScreen:
			g.updatePlay(dt)
		}
		g.draw()
		if g.flags.benchmarkFrames > 0 {
			if frame >= 30 {
				g.benchmark.frames = append(g.benchmark.frames, time.Since(frameStart).Seconds()*1000)
			} else {
				g.benchmark.startTick = g.match.Snapshot().Tick
			}
			if len(g.benchmark.frames) >= g.flags.benchmarkFrames && g.flags.benchmarkFrames > 0 {
				return g.reportBenchmark()
			}
		}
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

func (g *Game) reportBenchmark() error {
	values := append([]float64(nil), g.benchmark.frames...)
	sort.Float64s(values)
	if len(values) == 0 {
		return fmt.Errorf("benchmark captured no frames")
	}
	percentile := func(p float64) float64 {
		index := int(math.Ceil(p*float64(len(values)))) - 1
		return values[max(0, min(index, len(values)-1))]
	}
	mean := 0.0
	for _, value := range values {
		mean += value
	}
	mean /= float64(len(values))
	ticks := g.match.Snapshot().Tick - g.benchmark.startTick
	fmt.Printf("BENCHMARK quality=%s size=%dx%d msaa=%t renderer_frames=%d\n", qualityName(g.quality), rl.GetScreenWidth(), rl.GetScreenHeight(), g.benchmark.msaa, len(values))
	fmt.Printf("FRAME_MS mean=%.3f p50=%.3f p95=%.3f p99=%.3f max=%.3f\n", mean, percentile(.50), percentile(.95), percentile(.99), values[len(values)-1])
	fmt.Printf("SIM ticks=%d ticks_per_frame=%.3f points=%d serves=%d hits=%d original_models=%t\n", ticks, float64(ticks)/float64(len(values)), g.benchmark.points, g.benchmark.serves, g.benchmark.hits, g.originalModel)
	return nil
}

// cursorHiddenDuringPlay deliberately hides only the OS cursor, not pointer
// position. raylib DisableCursor would switch to relative input and change the
// original absolute 800x600 mouse mechanics.
func cursorHiddenDuringPlay(active, focused bool) bool { return active && focused }

func (g *Game) updateCursorVisibility() {
	active := g.screen == playScreen && !g.paused && !g.match.Snapshot().GameOver
	hide := cursorHiddenDuringPlay(active, rl.IsWindowFocused())
	if hide == rl.IsCursorHidden() {
		return
	}
	if hide {
		rl.HideCursor()
	} else {
		rl.ShowCursor()
	}
}

func (g *Game) setFullscreen(enabled bool) {
	if enabled == g.fullscreen {
		return
	}
	rl.ToggleBorderlessWindowed()
	g.fullscreen = enabled
	g.savePreferences()
}

func (g *Game) globalInput() {
	if rl.IsKeyPressed(rl.KeyF11) {
		g.setFullscreen(!g.fullscreen)
	}
	if rl.IsKeyPressed(rl.KeyM) {
		g.sound.Toggle()
		g.muteOverride = false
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

func (g *Game) menuItems() []render.MenuItem {
	return []render.MenuItem{
		{Label: "PLAY VS COMPUTER", Detail: fmt.Sprintf("First to %d  /  %s opponent  /  S match setup", g.setup.points, styleName(g.setup.farStyle)), Key: "ENTER"},
		{Label: "DIFFICULTY  /  " + levelName(g.level), Detail: "Original movement, planning and error parameters", Key: "D"},
		{Label: "HOW TO PLAY", Detail: "Mouse movement  /  three swings  /  keyboard placement", Key: "H"},
		{Label: "OPTIONS  /  " + qualityName(g.quality), Detail: "Graphics, sound, trail, camera and player models  /  O", Key: "O"},
	}
}

func (g *Game) updateMenu() {
	items := g.menuItems()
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
		g.level = (g.level + 1) % 4
		g.setup.level = g.level
	}
	if rl.IsKeyPressed(rl.KeyS) {
		g.screen = setupScreen
		g.setupSelection = 0
	}
	if rl.IsKeyPressed(rl.KeyO) || rl.IsKeyPressed(rl.KeyG) {
		g.screen = optionsScreen
		g.optionsSelection = 0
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
		g.startMatch()
	case 1:
		g.level = (g.level + 1) % 4
		g.setup.level = g.level
		g.sound.Click()
	case 2:
		g.screen = helpScreen
		g.sound.Click()
	case 3:
		g.screen = optionsScreen
		g.optionsSelection = 0
		g.sound.Click()
	}
}

func (g *Game) setupItems() []render.MenuItem {
	return []render.MenuItem{
		{Label: "RULESET  /  " + rulesetName(g.setup.ruleset), Detail: "Classic is the default compatibility preview; select the 0.7.0 snapshot here", Key: "← →"},
		{Label: "MATCH LENGTH  /  " + fmt.Sprintf("%d POINTS", g.setup.points), Detail: "Original service rotation and game-end rules", Key: "← →"},
		{Label: "DIFFICULTY  /  " + levelName(g.setup.level), Detail: "Easy, Normal, Hard or original Tsuborish", Key: "← →"},
		{Label: "YOUR STYLE  /  " + styleName(g.setup.nearStyle), Detail: "Original swing, spin and positioning mechanics", Key: "← →"},
		{Label: "OPPONENT  /  " + styleName(g.setup.farStyle), Detail: "Original computer planning for this player class", Key: "← →"},
		{Label: "START MATCH", Detail: "The original mouse and keyboard controls remain unchanged", Key: "ENTER"},
	}
}

func (g *Game) updateSetup() {
	items := g.setupItems()
	if clicked := menuHit(len(items)); clicked >= 0 {
		g.setupSelection = clicked
		if clicked == len(items)-1 {
			g.startMatch()
		} else {
			g.setup.change(clicked, 1)
		}
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.setupSelection = (g.setupSelection + 1) % len(items)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		g.setupSelection = (g.setupSelection + len(items) - 1) % len(items)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyLeft) || rl.IsKeyPressed(rl.KeyRight) {
		direction := 1
		if rl.IsKeyPressed(rl.KeyLeft) {
			direction = -1
		}
		if g.setupSelection < len(items)-1 {
			g.setup.change(g.setupSelection, direction)
			g.level = g.setup.level
			g.sound.Click()
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		if g.setupSelection == len(items)-1 {
			g.startMatch()
		} else {
			g.setup.change(g.setupSelection, 1)
			g.level = g.setup.level
		}
	}
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyS) {
		g.savePreferences()
		g.screen = menuScreen
	}
}

func (g *Game) startMatch() {
	g.newMatch()
	g.screen = playScreen
	g.last = time.Now()
	g.sound.Click()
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
		g.updateBodyOffsets()
		g.accumulator -= sim.Tick
		steps++
		snapshot := g.match.Snapshot()
		g.consumeEvents(snapshot)
		if g.flags.benchmarkFrames > 0 {
			for _, event := range snapshot.Events {
				switch event.Kind {
				case sim.EventPoint:
					g.benchmark.points++
				case sim.EventServe:
					g.benchmark.serves++
				case sim.EventHit:
					g.benchmark.hits++
				}
			}
		}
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

// updateBodyOffsets runs once per 100 Hz simulation tick. PlayerView::m_diff
// decays after swingEnd; this belongs to the view, not the physics snapshot.
func updateViewOffsets(offsets *[2]sim.BodyOffset, projected sim.VisualState, snapshot sim.Snapshot, swingEnds [2]int) {
	states := [2]sim.PlayerState{snapshot.Human, snapshot.CPU}
	for i, next := range []sim.BodyOffset{projected.Human, projected.CPU} {
		if states[i].Swing >= swingEnds[i] {
			offsets[i].X *= .95
			offsets[i].Y *= .95
			offsets[i].Z *= .95
		} else {
			offsets[i] = next
		}
	}
}

func (g *Game) updateBodyOffsets() {
	updateViewOffsets(&g.bodyOffsets, g.match.Visual(), g.match.Snapshot(), [2]int{g.match.SwingEnd(0), g.match.SwingEnd(1)})
}

func (g *Game) consumeEvents(s sim.Snapshot) {
	for _, e := range s.Events {
		switch e.Kind {
		case sim.EventHit, sim.EventServe:
			g.sound.Racket(audio.Hit{SwingType: e.SwingType, Speed: e.Speed, Incoming: e.Incoming, Side: e.Side}, s.Ball.X.X)
			g.impact = 1
		case sim.EventBounce:
			g.sound.Table(s.Ball.X.X)
		case sim.EventNet:
			g.sound.Net(s.Ball.X.X)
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
	case setupScreen:
		g.drawSetup()
	case optionsScreen:
		g.drawOptions()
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
		g.hud.Draw(render.HUDState{ScoreNear: s.Score.Near, ScoreFar: s.Score.Far, Points: g.setup.points, NearStyle: styleName(s.Human.Style), FarStyle: styleName(s.CPU.Style), Service: s.Service, Level: levelName(g.level), ServeType: s.Human.SwingType, Status: s.Human.Status, FPS: int(rl.GetFPS()), Paused: g.paused, GameOver: s.GameOver, Winner: s.Winner, BallStatus: s.Ball.Status, Spin: [2]float64{s.Ball.Spin.X, s.Ball.Spin.Y}, Sound: g.sound.Enabled(), Quality: g.quality, Camera: g.camera, Hint: hint, Debug: g.debug, Classic: s.Ruleset == sim.RulesetClassic066})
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
	return render.Frame{Ball: render.Vec3(s.Ball.X), BallStatus: s.Ball.Status, BallSpin: [2]float64{s.Ball.Spin.X, s.Ball.Spin.Y}, Target: render.Vec3{X: s.Human.Target.X, Y: s.Human.Target.Y, Z: sim.TableHeight}, Players: [2]render.PlayerView{playerFrame(s.Human), playerFrame(s.CPU)}, Time: g.elapsed, Trail: g.trail, ShowTrail: g.showTrail, ShowTarget: g.screen == playScreen && !g.paused && !s.GameOver, CameraMode: g.camera, Quality: g.quality, Impact: g.impact, OriginalModel: g.originalModel, PlayerStates: [2]sim.PlayerState{s.Human, s.CPU}, BodyOffsets: g.bodyOffsets}
}

func playerFrame(p sim.PlayerState) render.PlayerView {
	return render.PlayerView{Position: render.Vec3(p.X), Velocity: render.Vec3(p.V), Side: p.Side, Swing: p.Swing, SwingType: p.SwingType, Forehand: p.Forehand}
}

func (g *Game) drawMenu() {
	items := g.menuItems()
	g.hud.DrawMenu("CANNONSMASH", "MODERN DESKTOP EDITION  /  0.1", "The original 100 Hz game. A sharper court.", items, g.menuSelection, "↑ ↓  SELECT     ENTER  CONFIRM     S  MATCH SETUP     O  OPTIONS     D  DIFFICULTY     Q  QUIT")
}

func (g *Game) drawSetup() {
	g.hud.DrawMenu("MATCH SETUP", "ORIGINAL PLAYERS & RULES", "Choose your style. Every setting uses the original mechanics.", g.setupItems(), g.setupSelection, "↑ ↓  SELECT     ← →  CHANGE     ENTER  START / CHANGE     S / ESC  BACK")
}

func (g *Game) drawHelp() {
	serveItem := render.MenuItem{Label: "SERVE TYPE  /  SPACE", Detail: "0.7 snapshot: cycle normal, backspin and two sidespin serves before tossing.", Key: "04"}
	if g.setup.ruleset == sim.RulesetClassic066 {
		serveItem = render.MenuItem{Label: "SERVE SPIN  /  THREE BUTTONS", Detail: "0.6.6 Classic: choose a button to toss with its serve spin; no Space cycle.", Key: "04"}
	}
	items := []render.MenuItem{{Label: "MOVE  /  MOUSE", Detail: "Position your player. Assisted backswing remains original.", Key: "01"}, {Label: "SWING  /  LEFT · MIDDLE · RIGHT", Detail: "Backhand / varied / forehand. Click to toss and again to serve.", Key: "02"}, {Label: "AIM  /  KEYBOARD GRID", Detail: "Rows set depth: 1–0 deep, Q–P long, A–; medium, Z–/ short.", Key: "03"}, serveItem, {Label: "VIEW & TOOLS", Detail: "C camera  ·  F2 quality  ·  T trail  ·  F1 simulation  ·  F3 capture", Key: "05"}, {Label: "ABOUT / GPL-2.0-OR-LATER", Detail: "Original CannonSmash © Kanna Yoshihiro & contributors. Unofficial 2026 Go port.", Key: "06"}, {Label: "SOURCE & WARRANTY", Detail: "github.com/jgbrwn/cannonsmash-modern-port  ·  No warranty; see LICENSE & NOTICE.", Key: "07"}}
	g.hud.DrawMenu("HOW TO PLAY", "ORIGINAL CONTROLS, CLEARLY EXPLAINED", "Timing matters. Placement wins. Form affects shot accuracy.", items, -1, "ENTER / ESC  BACK     F11  FULLSCREEN     M  SOUND     GPL-2.0+ · SOURCE LINKED ABOVE")
}

func levelName(l sim.Level) string { return [...]string{"EASY", "NORMAL", "HARD", "TSUBORISH"}[l] }
func qualityName(q int) string     { return [...]string{"LOW", "BALANCED", "HIGH"}[q] }

func menuHit(count int) int {
	if !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		return -1
	}
	w, height := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	layout := render.LayoutMenu(w, height, count)
	mouse := rl.GetMousePosition()
	for i := 0; i < count; i++ {
		y := layout.Top + float32(i)*layout.RowStep
		if rl.CheckCollisionPointRec(mouse, rl.NewRectangle(layout.Left, y, w*.47, layout.RowHeight)) {
			return i
		}
	}
	return -1
}

func init() { runtime.LockOSThread() }
