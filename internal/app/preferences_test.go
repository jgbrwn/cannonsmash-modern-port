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

func TestAudioOptionsRoundTripAndOptionEditing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	prefs := settings.Default()
	prefs.EnhancedAudio = false
	prefs.MasterVolume, prefs.EffectsVolume = 60, 75
	prefs.VoiceVolume, prefs.MusicVolume = 80, 20
	if err := settings.Save(path, prefs); err != nil {
		t.Fatal(err)
	}
	got, _, warning := loadPreferences(path, false)
	if warning != "" || audioOptions(got) != (audio.Options{Enhanced: false, Master: 60, Effects: 75, Voice: 80, Music: 20, Room: 30}) {
		t.Fatalf("audio settings not preserved: %+v %q", got, warning)
	}
	sound := audio.New(false)
	sound.Configure(audioOptions(prefs))
	g := &Game{settingsPath: path, sound: sound, setup: defaultMatchSetup()}
	g.adjustOption(2, 1) // Original -> enhanced.
	g.adjustOption(3, -1)
	g.adjustOption(4, 1)
	g.adjustOption(5, 1)
	g.adjustOption(6, -1)
	g.adjustOption(7, -1)
	opts := g.sound.Options()
	if !opts.Enhanced || opts.Master != 50 || opts.Effects != 85 || opts.Voice != 90 || opts.Music != 10 || opts.Room != 20 {
		t.Fatalf("option edits not reflected in mixer: %+v", opts)
	}
	stored, err := settings.Load(path)
	if err != nil || audioOptions(stored) != opts {
		t.Fatalf("option edits not persisted: %+v %v", stored, err)
	}
	if wrapVolume(0, -1) != 100 || wrapVolume(100, 1) != 0 {
		t.Fatal("volume controls must wrap at 0 and 100")
	}
}

func TestFullscreenOptionAppearsAndPersistsWithoutOverridingOtherSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	g := &Game{settingsPath: path, sound: audio.New(false), fullscreen: false,
		setup: defaultMatchSetup(), camera: 1, showTrail: true, originalModel: true}
	items := g.optionsItems()
	if items[len(items)-1].Label != "FULLSCREEN  /  OFF" {
		t.Fatalf("fullscreen option missing: %+v", items[len(items)-1])
	}
	// Exercise the preference boundary without requiring a real window in unit
	// tests; Run/setFullscreen performs the corresponding raylib window toggle.
	g.fullscreen = true
	g.savePreferences()
	stored, err := settings.Load(path)
	if err != nil || !stored.Fullscreen || stored.Camera != 1 || !stored.Trail || !stored.OriginalModel {
		t.Fatalf("fullscreen or neighboring settings not persisted: %+v %v", stored, err)
	}
}

func TestClassicIsDefaultButSavedRulesetIsSticky(t *testing.T) {
	if got := settings.Default().Ruleset; got != sim.RulesetClassic066 {
		t.Fatalf("new settings ruleset=%v, want Classic", got)
	}
	if got := defaultMatchSetup().ruleset; got != sim.RulesetClassic066 {
		t.Fatalf("new match ruleset=%v, want Classic", got)
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	prefs := settings.Default()
	prefs.Ruleset = sim.Ruleset07
	if err := settings.Save(path, prefs); err != nil {
		t.Fatal(err)
	}
	loaded, _, warning := loadPreferences(path, false)
	if warning != "" || loaded.Ruleset != sim.Ruleset07 {
		t.Fatalf("saved 0.7 choice was overwritten: %+v %q", loaded, warning)
	}
	// Simulate constructing the next app's setup from those loaded settings.
	setup := defaultMatchSetup()
	setup.ruleset = loaded.Ruleset
	g := &Game{settingsPath: path, sound: audio.New(false), setup: setup}
	g.savePreferences()
	roundTrip, err := settings.Load(path)
	if err != nil || roundTrip.Ruleset != sim.Ruleset07 {
		t.Fatalf("restart changed explicit 0.7 selection: %+v %v", roundTrip, err)
	}
}

func TestHelpItemsHaveRealActions(t *testing.T) {
	g := &Game{sound: audio.New(false), setup: defaultMatchSetup(), camera: 2}
	if len(g.helpItems()) != 7 {
		t.Fatal("help items missing")
	}
	for row, page := range map[int]int{2: 1, 3: 2, 5: 3} {
		g.helpPage = 0
		g.activateHelp(row)
		if g.helpPage != page {
			t.Fatalf("help row %d opened page %d, want %d", row, g.helpPage, page)
		}
	}
	g.helpPage = 0
	g.activateHelp(4)
	if g.camera != 0 || g.helpNotice == "" {
		t.Fatalf("camera help action did not apply: camera=%d notice=%q", g.camera, g.helpNotice)
	}
	for _, row := range []int{0, 1} {
		g.screen = helpScreen
		g.demo = true
		g.activateHelp(row)
		if g.screen != playScreen || g.demo || g.match == nil {
			t.Fatalf("guided help row %d did not start normal play", row)
		}
	}
}
