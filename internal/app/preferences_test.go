package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/audio"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/settings"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

func TestLoadPreferencesValidMissingAndCorrupt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	prefs, gotPath, warning := loadPreferences(path, false)
	if prefs != settings.Default() || gotPath != path || warning != "" {
		t.Fatalf("missing settings: prefs=%+v path=%q warning=%q", prefs, gotPath, warning)
	}
	prefs.Points = 21
	prefs.Level = sim.LevelHard
	prefs.NearStyle = sim.StyleShakeCut
	prefs.FarStyle = sim.StylePenDrive
	prefs.Quality = 0
	prefs.Camera = 2
	prefs.Muted = true
	prefs.Trail = false
	if err := settings.Save(path, prefs); err != nil {
		t.Fatal(err)
	}
	loaded, _, warning := loadPreferences(path, false)
	if loaded != prefs || warning != "" {
		t.Fatalf("roundtrip: got %+v warning=%q want %+v", loaded, warning, prefs)
	}
	if err := os.WriteFile(path, []byte(`{"version":1,"quality":99}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, gotPath, warning = loadPreferences(path, false)
	if loaded != settings.Default() || gotPath != "" || warning == "" {
		t.Fatalf("corrupt settings must not block launch: prefs=%+v path=%q warning=%q", loaded, gotPath, warning)
	}
}

func TestNoSaveIgnoresExistingAndDisablesWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	prefs := settings.Default()
	prefs.Points = 21
	if err := settings.Save(path, prefs); err != nil {
		t.Fatal(err)
	}
	got, gotPath, warning := loadPreferences(path, true)
	if got != settings.Default() || gotPath != "" || warning != "" {
		t.Fatalf("no-save: prefs=%+v path=%q warning=%q", got, gotPath, warning)
	}
	g := &Game{settingsPath: ""}
	g.savePreferences()
	got, err := settings.Load(path)
	if err != nil || got != prefs {
		t.Fatalf("no-save modified existing settings: %+v %v", got, err)
	}
}

func TestPreferencesPreserveTemporaryMuteAndFullscreenIntent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	g := &Game{settingsPath: path, sound: audio.New(false), fullscreen: true,
		setup: defaultMatchSetup(), quality: 1, showTrail: true, originalModel: true}
	g.sound.SetMuted(true)
	g.muteOverride = true // -mute: temporary override, not a saved preference.
	g.savePreferences()
	prefs, err := settings.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if prefs.Muted || !prefs.Fullscreen {
		t.Fatalf("temporary mute or fullscreen intent not preserved: %+v", prefs)
	}
	g.muteOverride = false // explicit M is an intentional preference change.
	g.savePreferences()
	prefs, err = settings.Load(path)
	if err != nil || !prefs.Muted {
		t.Fatalf("explicit mute not saved: %+v %v", prefs, err)
	}
}
