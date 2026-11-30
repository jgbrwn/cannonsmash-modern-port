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
	return []render.MenuItem{
		{Label: "QUALITY  /  " + qualityName(g.quality), Detail: "LOW disables MSAA next launch; gameplay stays identical", Key: "← →"},
		{Label: "SOUND  /  " + onOff(!g.sound.Muted()), Detail: "Original effects and score calls; M also works in a match", Key: "← →"},
		{Label: "BALL TRAIL  /  " + onOff(g.showTrail), Detail: "Presentation only; T also works in a match", Key: "← →"},
		{Label: "CAMERA  /  " + cameraName(g.camera), Detail: "Used for the next match; C cycles views in play", Key: "← →"},
		{Label: "PLAYERS  /  " + modelName(g.originalModel), Detail: "Original DAT animation or lightweight procedural models", Key: "← →"},
	}
}

func (g *Game) changeOption(row int) {
	switch row {
	case 0:
		g.quality = (g.quality + 1) % 3
	case 1:
		g.sound.Toggle()
	case 2:
		g.showTrail = !g.showTrail
	case 3:
		g.camera = (g.camera + 1) % 3
	case 4:
		g.originalModel = !g.originalModel
	}
}

func (g *Game) updateOptions() {
	items := g.optionsItems()
	if clicked := menuHit(len(items)); clicked >= 0 {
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
	if rl.IsKeyPressed(rl.KeyLeft) || rl.IsKeyPressed(rl.KeyRight) || rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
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
	g.hud.DrawMenu("OPTIONS", "PRESENTATION & COMFORT", "Saved per user. No option changes physics, controls or AI.", g.optionsItems(), g.optionsSelection, footer)
}
