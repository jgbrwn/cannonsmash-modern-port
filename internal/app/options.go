package app

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/render"
)

func onOff(value bool) string {
	if value {
		return "ON"
	}
	return "OFF"
}

func cameraName(camera int) string {
	return [...]string{"TACTICAL", "BROADCAST", "FIRST PERSON"}[camera]
}

func modelName(original bool) string {
	if original {
		return "ORIGINAL ANIMATED"
	}
	return "MODERN PROCEDURAL"
}

func (g *Game) optionsItems() []render.MenuItem {
	opts := g.sound.Options()
	mode := "ORIGINAL"
	if opts.Enhanced {
		mode = "ENHANCED"
	}
	soundState := onOff(!g.sound.Muted())
	soundDetail := "M also works in a match; mute is independent of audio availability"
	if !g.sound.Available() {
		soundState = "UNAVAILABLE"
		soundDetail = "No playback device; Enter/M retries initialization"
	}
	return []render.MenuItem{
		{Label: "QUALITY  /  " + qualityName(g.quality), Detail: "LOW disables MSAA next launch; gameplay stays identical", Key: "← →"},
		{Label: "SOUND  /  " + soundState, Detail: soundDetail, Key: "← →"},
		{Label: "AUDIO MODE  /  " + mode, Detail: "Enhanced impacts, room and music / original sample playback", Key: "← →"},
		{Label: fmt.Sprintf("MASTER VOLUME  /  %d%%", opts.Master), Detail: "Overall listening level; saved per user", Key: "← →"},
		{Label: fmt.Sprintf("EFFECTS VOLUME  /  %d%%", opts.Effects), Detail: "Racket, table, net and menu feedback", Key: "← →"},
		{Label: fmt.Sprintf("VOICE VOLUME  /  %d%%", opts.Voice), Detail: "Sequential score calls never overlap each other", Key: "← →"},
		{Label: fmt.Sprintf("MUSIC VOLUME  /  %d%%", opts.Music), Detail: "Enhanced procedural music; 0% is off, Original mode has no music", Key: "← →"},
		{Label: fmt.Sprintf("ROOM VOLUME  /  %d%%", opts.Room), Detail: "Independent subtle indoor ambience; saved per user", Key: "← →"},
		{Label: "BALL TRAIL  /  " + onOff(g.showTrail), Detail: "Presentation only; T also works in a match", Key: "← →"},
		{Label: "CAMERA  /  " + cameraName(g.camera), Detail: "Used for the next match; C cycles views in play", Key: "← →"},
		{Label: "PLAYERS  /  " + modelName(g.originalModel), Detail: "Original DAT animation or lightweight procedural models", Key: "← →"},
		{Label: "FULLSCREEN  /  " + onOff(g.fullscreen), Detail: "Borderless fullscreen; F11 also works everywhere", Key: "← →"},
	}
}

func (g *Game) changeOption(row int) { g.adjustOption(row, 1) }

func (g *Game) adjustOption(row, direction int) {
	opts := g.sound.Options()
	if direction < 0 {
		direction = -1
	} else {
		direction = 1
	}
	switch row {
	case 0:
		g.quality = (g.quality + direction + 3) % 3
	case 1:
		g.sound.Toggle()
	case 2:
		opts.Enhanced = !opts.Enhanced
	case 3:
		opts.Master = wrapVolume(opts.Master, direction)
	case 4:
		opts.Effects = wrapVolume(opts.Effects, direction)
	case 5:
		opts.Voice = wrapVolume(opts.Voice, direction)
	case 6:
		opts.Music = wrapVolume(opts.Music, direction)
	case 7:
		opts.Room = wrapVolume(opts.Room, direction)
	case 8:
		g.showTrail = !g.showTrail
	case 9:
		g.camera = (g.camera + direction + 3) % 3
	case 10:
		g.originalModel = !g.originalModel
	case 11:
		g.setFullscreen(!g.fullscreen)
	}
	g.sound.Configure(opts)
	g.savePreferences()
}

func wrapVolume(value, direction int) int {
	return (value + direction*10 + 110) % 110
}

func (g *Game) updateOptions() {
	items := g.optionsItems()
	if clicked := g.menuMouseHit(len(items), g.optionsSelection); clicked >= 0 {
		g.optionsSelection = clicked
		g.changeOption(clicked)
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.optionsSelection = (g.optionsSelection + 1) % len(items)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		g.optionsSelection = (g.optionsSelection + len(items) - 1) % len(items)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyLeft) {
		g.adjustOption(g.optionsSelection, -1)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyRight) || rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		g.changeOption(g.optionsSelection)
		g.sound.Click()
	}
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyO) {
		g.savePreferences()
		g.screen = menuScreen
	}
}

func (g *Game) drawOptions() {
	footer := "↑ ↓  SELECT     ← → / ENTER  CHANGE     O / ESC  SAVE & BACK"
	if g.settingsMessage != "" {
		footer = fmt.Sprintf("SETTINGS NOTICE  /  %s", g.settingsMessage)
	}
	g.drawPagedMenu("OPTIONS", "PRESENTATION & COMFORT", "Saved per user. No option changes physics, controls or AI.", g.optionsItems(), g.optionsSelection, footer)
}
