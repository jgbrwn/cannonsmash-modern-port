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
	"github.com/jgbrwn/cannonsmash-modern-port/assets"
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
	helpSelection    int
	helpPage         int
	helpNotice       string
	helpClickGuard   bool
	quality, camera  int
	menuSelection    int
	paused           bool
	focusPause       bool
	debug            bool
	showTrail        bool
	originalModel    bool
	bodyOffsets      [2]sim.BodyOffset
	trail            []render.Vec3
	accumulator      float64
	last             time.Time
	input            sim.Input
	pointer          pointerTracker
	buttons          buttonBatch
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
	images := make([]rl.Image, 0, 4)
	for _, size := range []int{16, 32, 48, 256} {
		data, err := assets.Read(fmt.Sprintf("branding/icon-%d.png", size))
		if err != nil {
			continue
		}
		icon := rl.LoadImageFromMemory(".png", data, int32(len(data)))
		if rl.IsImageValid(icon) {
			images = append(images, *icon)
		}
	}
	if len(images) > 0 {
		rl.SetWindowIcons(images, int32(len(images)))
		for i := range images {
			rl.UnloadImage(&images[i])
		}
	}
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
	g.pointer.reset()
	g.buttons.reset()
	g.accumulator = 0
	g.paused = false
	g.focusPause = false
	g.message = ""
	g.sound.ResetScore()
}

func (g *Game) loop() error {
	for frame := 0; !rl.WindowShouldClose() && !g.quit; frame++ {
		frameStart := time.Now()
		now := frameStart
		dt := now.Sub(g.last).Seconds()
		g.last = now
		// Preserve elapsed simulation time like the original IdleFunc. Focus
		// loss/pause is handled explicitly; do not silently discard a slow
		// frame's ticks or turn a short press into a one-tick click.
		g.elapsed += dt
		g.globalInput()
		g.updateFocus()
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

// updateFocus excludes time spent in another application and automatically
// pauses an active match. Ordinary frame stalls still receive full catch-up;
// a background window never accumulates minutes of gameplay time.
func (g *Game) updateFocus() {
	if g.screen != playScreen {
		return
	}
	if !rl.IsWindowFocused() {
		if !g.paused {
			g.paused = true
			g.focusPause = true
			g.message = "PAUSED  /  WINDOW FOCUS LOST"
		}
		g.accumulator = 0
		g.buttons.reset()
	}
}

func (g *Game) updateCursorVisibility() {
	active := g.screen == playScreen && !g.paused && !g.match.Snapshot().GameOver
	hide := cursorHiddenDuringPlay(active, rl.IsWindowFocused())
	if hide == rl.IsCursorHidden() {
		return
	}
	if hide {
		// Keep raylib's physical SetMousePosition warping available. Its
		// DisabledCursor/raw-delta mode suppresses X11 WarpPointer and would
		// change the original absolute-position/recenter mechanics.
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
	if clicked := g.menuMouseHit(len(items), g.menuSelection); clicked >= 0 {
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
		g.helpPage = 0
		g.helpSelection = 0
		g.helpNotice = ""
		g.helpClickGuard = false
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
		g.helpPage = 0
		g.helpSelection = 0
		g.helpNotice = ""
		g.helpClickGuard = false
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
	if clicked := g.menuMouseHit(len(items), g.setupSelection); clicked >= 0 {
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
	if g.helpClickGuard {
		// Consume the same click that closed a detail page; never activate an
		// item underneath it on the restored, possibly paged root menu.
		g.helpClickGuard = false
		return
	}
	if g.helpPage != 0 {
		if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyH) || rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			g.helpPage = 0
			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				g.helpClickGuard = true
			}
		}
		return
	}
	items := g.helpItems()
	if clicked := g.menuMouseHit(len(items), g.helpSelection); clicked >= 0 {
		g.helpSelection = clicked
		g.activateHelp(clicked)
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.helpSelection = (g.helpSelection + 1) % len(items)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		g.helpSelection = (g.helpSelection + len(items) - 1) % len(items)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		g.activateHelp(g.helpSelection)
	}
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyH) {
		g.screen = menuScreen
	}
}

func (g *Game) activateHelp(row int) {
	g.sound.Click()
	switch row {
	case 0, 1:
		// A normal match is the honest interactive demonstration: no alternate
		// controls or physics. Contextual serve/swing hints remain on screen.
		g.demo = false
		g.startMatch()
		g.message = "Move the mouse, then click to toss and again to swing"
		g.messageTime = 6
	case 2:
		g.helpPage = 1
	case 3:
		g.helpPage = 2
	case 4:
		g.camera = (g.camera + 1) % 3
		g.helpNotice = "Camera: " + cameraName(g.camera)
		g.savePreferences()
	case 5:
		g.helpPage = 3
	case 6:
		rl.OpenURL("https://github.com/jgbrwn/cannonsmash-modern-port")
		g.helpNotice = "Opening the public source repository in your browser"
	}
}

func (g *Game) updatePlay(dt float64) {
	if rl.IsKeyPressed(rl.KeyQ) {
		g.screen = menuScreen
		g.paused = false
		g.focusPause = false
		return
	}
	s := g.match.Snapshot()
	if s.GameOver && rl.IsKeyPressed(rl.KeyEnter) {
		g.newMatch()
		return
	}
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyP) || rl.IsKeyPressed(rl.KeyEnter) && !s.GameOver {
		g.paused = !g.paused
		g.focusPause = false
	}
	if g.paused {
		g.accumulator = 0
		// Do not inherit native movement or a deferred click from the pause.
		// The next active sample establishes a fresh pointer origin.
		g.pointer.reset()
		g.buttons.reset()
		// The next unpaused frame establishes a fresh time origin. Without
		// this, removing the dt clamp would replay the entire pause.
		g.last = time.Now()
		return
	}
	mouse := rl.GetMousePosition()
	width, height := rl.GetScreenWidth(), rl.GetScreenHeight()
	g.input.MouseX, g.input.MouseY = g.pointer.sample(float64(mouse.X), float64(mouse.Y), width, height)
	g.input.TargetKey = targetKey()
	down := [3]bool{rl.IsMouseButtonDown(rl.MouseButtonLeft), rl.IsMouseButtonDown(rl.MouseButtonMiddle), rl.IsMouseButtonDown(rl.MouseButtonRight)}
	released := [3]bool{rl.IsMouseButtonReleased(rl.MouseButtonLeft), rl.IsMouseButtonReleased(rl.MouseButtonMiddle), rl.IsMouseButtonReleased(rl.MouseButtonRight)}
	held := g.buttons.begin(down, released)
	g.input.Swing1, g.input.Swing2, g.input.Swing3 = held[0], held[1], held[2]
	g.input.ServeType = rl.IsKeyDown(rl.KeySpace)
	if g.demo {
		g.demoInput()
	}
	g.accumulator += dt
	steps := 0
	for g.accumulator >= sim.Tick {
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
			g.input.MouseX, g.input.MouseY = g.pointer.recenter()
		}
	}
	if !g.demo && steps > 0 {
		x, y := g.pointer.warp(width, height)
		rl.SetMousePosition(x, y)
	}
	g.buttons.end(released)
	if steps == 0 && !g.demo {
		g.buttons.deferWithoutTick(down)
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

func (g *Game) helpItems() []render.MenuItem {
	serveDetail := "Interactive serve help for the selected ruleset; three buttons in Classic, Space cycle in 0.7."
	return []render.MenuItem{
		{Label: "PRACTICE MOVEMENT & SWINGS", Detail: "Start a real match with extended mouse and timing guidance.", Key: "PLAY"},
		{Label: "LEARN TO SERVE", Detail: serveDetail, Key: "PLAY"},
		{Label: "KEYBOARD PLACEMENT GRID", Detail: "Open the complete four-row target map and depth guide.", Key: "VIEW"},
		{Label: "SERVE & SWING REFERENCE", Detail: "Timing, button behavior and ruleset-specific serve details.", Key: "VIEW"},
		{Label: "CAMERA  /  " + cameraName(g.camera), Detail: "Cycle the live preview camera; this setting is remembered.", Key: "← →"},
		{Label: "ABOUT / GPL-2.0-OR-LATER", Detail: "Original credits, modifications, source and no-warranty notice.", Key: "VIEW"},
		{Label: "OPEN SOURCE REPOSITORY", Detail: "Open the official project page in your default browser.", Key: "OPEN"},
	}
}

func (g *Game) drawHelp() {
	if g.helpPage != 0 {
		g.drawHelpDetail()
		return
	}
	subtitle := "Choose an item with mouse or arrows. Enter activates it."
	if g.helpNotice != "" {
		subtitle = g.helpNotice
	}
	g.drawPagedMenu("HOW TO PLAY", "INTERACTIVE CONTROLS & REFERENCE", subtitle, g.helpItems(), g.helpSelection, "↑ ↓  SELECT     ENTER / CLICK  OPEN     H / ESC  BACK")
}

func (g *Game) drawHelpDetail() {
	title, eyebrow := "PLACEMENT GRID", "KEYBOARD TARGET REFERENCE"
	items := []render.MenuItem{
		{Label: "DEEP  /  1 2 3 4 5 6 7 8 9 0", Detail: "Deepest opponent-court target row.", Key: "1–0"},
		{Label: "LONG  /  Q W E R T Y U I O P", Detail: "Long targets; columns also choose left/right placement.", Key: "Q–P"},
		{Label: "MEDIUM  /  A S D F G H J K L ;", Detail: "Mid-depth targets using the same columns.", Key: "A–;"},
		{Label: "SHORT  /  Z X C V B N M , . /", Detail: "Short targets near the net. The target persists until changed.", Key: "Z–/"},
		{Label: "BACK TO CONTROLS", Detail: "Return to the interactive How to Play menu.", Key: "ESC"},
	}
	if g.helpPage == 2 {
		title, eyebrow = "SERVE & SWING", "TIMING REFERENCE"
		serve := "Classic: left/middle/right selects straight, knuckle or backspin serve. Fixed 2.5 m/s toss."
		if g.setup.ruleset == sim.Ruleset07 {
			serve = "0.7: Space cycles four serve types before tossing; buttons choose toss height."
		}
		items = []render.MenuItem{
			{Label: "MOVE  /  MOUSE", Detail: "Absolute pointer position controls velocity; it eases toward center each tick.", Key: "01"},
			{Label: "SWING  /  LEFT · MIDDLE · RIGHT", Detail: "Press just before contact. Buttons select behavior, not direct power levels.", Key: "02"},
			{Label: "SERVE  /  CLICK THEN CLICK", Detail: serve, Key: "03"},
			{Label: "FORM & AUTOMATIC BACKSWING", Detail: "Original assist starts the swing; time your button press to release it.", Key: "04"},
			{Label: "BACK TO CONTROLS", Detail: "Return to the interactive How to Play menu.", Key: "ESC"},
		}
	} else if g.helpPage == 3 {
		title, eyebrow = "ABOUT", "CANNONSMASH MODERN"
		items = []render.MenuItem{
			{Label: "ORIGINAL CANNONSMASH", Detail: "© Kanna Yoshihiro and contributors. This is an unofficial derivative.", Key: "01"},
			{Label: "MODERN GO / RAYLIB PORT", Detail: "100 Hz simulation separated from OpenGL presentation and audio.", Key: "02"},
			{Label: "LICENSE  /  GPL-2.0-OR-LATER", Detail: "Source and original/new game assets; see LICENSE, NOTICE and provenance.", Key: "03"},
			{Label: "NO WARRANTY", Detail: "Provided as-is, without warranty. See the bundled GPL license for details.", Key: "04"},
			{Label: "BACK TO CONTROLS", Detail: "Return to the interactive How to Play menu.", Key: "ESC"},
		}
	}
	g.hud.DrawMenu(title, eyebrow, "Reference pages close with Enter, Escape, H or a click.", items, -1, "ENTER / H / ESC / CLICK  BACK")
}

func levelName(l sim.Level) string { return [...]string{"EASY", "NORMAL", "HARD", "TSUBORISH"}[l] }
func qualityName(q int) string     { return [...]string{"LOW", "BALANCED", "HIGH"}[q] }

func init() { runtime.LockOSThread() }
