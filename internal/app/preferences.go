package app

import (
	"errors"
	"fmt"
	"os"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/audio"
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

func audioOptions(p settings.Config) audio.Options {
	return audio.Options{Enhanced: p.EnhancedAudio, Master: p.MasterVolume,
		Effects: p.EffectsVolume, Voice: p.VoiceVolume, Music: p.MusicVolume, Room: p.RoomVolume}
}

func (g *Game) preferences() settings.Config {
	opts := g.sound.Options()
	return settings.Config{
		Ruleset: g.setup.ruleset, Points: g.setup.points, Level: g.setup.level,
		NearStyle: g.setup.nearStyle, FarStyle: g.setup.farStyle,
		Quality: g.quality, Camera: g.camera, Muted: g.sound.Muted() && !g.muteOverride,
		Trail: g.showTrail, OriginalModel: g.originalModel,
		Fullscreen:    g.fullscreen,
		EnhancedAudio: opts.Enhanced, MasterVolume: opts.Master,
		EffectsVolume: opts.Effects, VoiceVolume: opts.Voice,
		MusicVolume: opts.Music, RoomVolume: opts.Room,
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
