package app

import (
	"errors"
	"fmt"
	"os"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/settings"
)

func loadPreferences(path string, disabled bool) (settings.Config, string, string) {
	prefs := settings.Default()
	if disabled {
		return prefs, "", ""
	}
	if path == "" {
		var err error
		path, err = settings.DefaultPath()
		if err != nil {
			return prefs, "", "Settings unavailable; defaults will be used."
		}
	}
	loaded, err := settings.Load(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return prefs, "", "Invalid settings ignored; defaults restored."
		}
		return prefs, "", ""
	}
	return loaded, path, ""
}

func (g *Game) preferences() settings.Config {
	return settings.Config{
		Points: g.setup.points, Level: g.setup.level,
		NearStyle: g.setup.nearStyle, FarStyle: g.setup.farStyle,
		Quality: g.quality, Camera: g.camera, Muted: g.sound.Muted() && !g.muteOverride,
		Trail: g.showTrail, OriginalModel: g.originalModel,
		Fullscreen: g.fullscreen,
	}
}

func (g *Game) savePreferences() {
	if g.settingsPath == "" || g.flags.benchmarkFrames > 0 {
		return
	}
	if err := settings.Save(g.settingsPath, g.preferences()); err != nil {
		g.settingsMessage = "Could not save settings; see terminal for details."
		fmt.Fprintln(os.Stderr, "settings:", err)
	}
}
