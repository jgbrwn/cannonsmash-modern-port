package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

func TestDefaultMatchesCurrentGameDefaults(t *testing.T) {
	want := Config{
		Ruleset:       sim.RulesetClassic066,
		Points:        11,
		Level:         sim.LevelEasy,
		NearStyle:     sim.StylePenAttack,
		FarStyle:      sim.StylePenAttack,
		Quality:       1,
		Camera:        2,
		Muted:         false,
		EnhancedAudio: true,
		MasterVolume:  70,
		EffectsVolume: 85,
		VoiceVolume:   90,
		MusicVolume:   60,
		RoomVolume:    30,
		Trail:         true,
		OriginalModel: true,
		Fullscreen:    false,
	}
	if got := Default(); got != want {
		t.Fatalf("Default() = %+v, want %+v", got, want)
	}
}

func TestDefaultPath(t *testing.T) {
	base := t.TempDir()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("AppData", base)
	case "darwin":
		t.Setenv("HOME", base)
	default:
		t.Setenv("XDG_CONFIG_HOME", base)
	}

	got, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath() error: %v", err)
	}
	wantBase := base
	if runtime.GOOS == "darwin" {
		wantBase = filepath.Join(base, "Library", "Application Support")
	}
	want := filepath.Join(wantBase, "cannonsmash-modern", "settings.json")
	if got != want {
		t.Fatalf("DefaultPath() = %q, want %q", got, want)
	}
}

func TestLoadMissingReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "settings.json")
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load(missing) error: %v", err)
	}
	if got != Default() {
		t.Fatalf("Load(missing) = %+v, want %+v", got, Default())
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	want := Config{
		Points:        21,
		Ruleset:       sim.RulesetClassic066,
		Level:         sim.LevelTsuborish,
		NearStyle:     sim.StyleShakeCut,
		FarStyle:      sim.StylePenDrive,
		Quality:       2,
		Camera:        2,
		Muted:         true,
		EnhancedAudio: true,
		MasterVolume:  65,
		EffectsVolume: 80,
		VoiceVolume:   95,
		MusicVolume:   25,
		RoomVolume:    35,
		Trail:         false,
		OriginalModel: false,
		Fullscreen:    true,
	}
	if err := Save(path, want); err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if got != want {
		t.Fatalf("Load() = %+v, want %+v", got, want)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("saved JSON is malformed: %v", err)
	}
	if raw["version"] != float64(SchemaVersion) {
		t.Errorf("saved version = %v, want %d", raw["version"], SchemaVersion)
	}
	if len(raw) != 18 {
		t.Errorf("saved JSON has %d fields, want 18: %s", len(raw), data)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != 0o600 {
			t.Errorf("settings mode = %04o, want 0600", got)
		}
		dirInfo, err := os.Stat(filepath.Dir(path))
		if err != nil {
			t.Fatal(err)
		}
		if got := dirInfo.Mode().Perm(); got != 0o700 {
			t.Errorf("new configuration directory mode = %04o, want 0700", got)
		}
	}
}

func TestLoadAppliesDefaultsForOmittedOptionalFields(t *testing.T) {
	path := writeSettings(t, `{
		"version": 1,
		"points": 5,
		"level": 2,
		"near_style": 1,
		"far_style": 2,
		"quality": 0,
		"camera": 1,
		"muted": true
	}`)
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	want := Default()
	want.Points = 5
	want.Level = sim.LevelHard
	want.NearStyle = sim.StylePenDrive
	want.FarStyle = sim.StyleShakeCut
	want.Quality = 0
	want.Camera = 1
	want.Muted = true
	if got != want {
		t.Fatalf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadRejectsMalformedJSON(t *testing.T) {
	tests := map[string]string{
		"empty":           "",
		"truncated":       `{"version":1,"points":11`,
		"wrong root":      `[]`,
		"trailing object": `{"version":1} {"version":1}`,
		"trailing junk":   `{"version":1} garbage`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			assertLoadReturnsDefaultAndError(t, data)
		})
	}
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	tests := map[string]string{
		"top level":       `{"version":1,"surprise":true}`,
		"unknown setting": `{"version":1,"surprise":true}`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			assertLoadReturnsDefaultAndError(t, data)
		})
	}
}

func TestLoadRejectsUnsupportedAndInvalidSchema(t *testing.T) {
	tests := map[string]string{
		"missing version": `{"points":11}`,
		"old version":     `{"version":0}`,
		"future version":  `{"version":2}`,
		"null document":   `null`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			assertLoadReturnsDefaultAndError(t, data)
		})
	}
}

func TestLoadRejectsInvalidValuesWithoutPartialAcceptance(t *testing.T) {
	tests := []struct {
		name  string
		field string
		value string
	}{
		{"points too low", "points", "4"},
		{"points between choices", "points", "10"},
		{"points too high", "points", "22"},
		{"level negative", "level", "-1"},
		{"level too high", "level", "4"},
		{"near style negative", "near_style", "-1"},
		{"near style too high", "near_style", "3"},
		{"far style negative", "far_style", "-1"},
		{"far style too high", "far_style", "3"},
		{"quality negative", "quality", "-1"},
		{"quality too high", "quality", "3"},
		{"camera negative", "camera", "-1"},
		{"camera too high", "camera", "3"},
		{"master volume negative", "master_volume", "-1"},
		{"master volume high", "master_volume", "101"},
		{"effects volume negative", "effects_volume", "-1"},
		{"effects volume high", "effects_volume", "101"},
		{"voice volume negative", "voice_volume", "-1"},
		{"voice volume high", "voice_volume", "101"},
		{"music volume negative", "music_volume", "-1"},
		{"music volume high", "music_volume", "101"},
		{"audio mode wrong type", "enhanced_audio", `"true"`},
		{"volume wrong type", "master_volume", `"70"`},
		{"points wrong type", "points", `"11"`},
		{"level fractional", "level", "1.5"},
		{"muted wrong type", "muted", `"false"`},
		{"trail wrong type", "trail", "1"},
		{"original model wrong type", "original_model", "0"},
		{"fullscreen wrong type", "fullscreen", `"true"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := fmt.Sprintf(`{"version":1,"points":21,"level":3,"near_style":2,`+
				`"far_style":1,"quality":2,"camera":2,"muted":true,"trail":false,`+
				`"original_model":false,"fullscreen":true,"%s":%s}`, test.field, test.value)
			assertLoadReturnsDefaultAndError(t, data)
		})
	}
}

func TestLoadReadErrorStillReturnsUsableDefaults(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("reading a directory as a file has platform-specific behavior")
	}
	path := t.TempDir()
	got, err := Load(path)
	if err == nil {
		t.Fatal("Load(directory) error = nil, want read error")
	}
	if got != Default() {
		t.Fatalf("Load(directory) = %+v, want defaults %+v", got, Default())
	}
}

func TestSaveRejectsInvalidConfigWithoutClobberingDestination(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	original := []byte("previous known-good settings\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	bad := Default()
	bad.Camera = 3
	if err := Save(path, bad); err == nil {
		t.Fatal("Save(invalid) error = nil, want validation error")
	}
	assertFileContents(t, path, original)
}

func TestSaveRenameFailureDoesNotClobberOrLeaveTemporaries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("renaming over a non-empty directory is platform-specific")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(path, "keep")
	if err := os.WriteFile(child, []byte("destination remains intact"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := Save(path, Default())
	if err == nil {
		t.Fatal("Save() error = nil, want rename error")
	}
	if !strings.Contains(err.Error(), "replace") {
		t.Errorf("Save() error = %q, want replace/rename context", err)
	}
	assertFileContents(t, child, []byte("destination remains intact"))
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "settings.json" {
		t.Fatalf("configuration directory after failed Save = %v, want only destination", entryNames(entries))
	}
}

func TestSaveWriteFailureLeavesDestinationUnchanged(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("directory permissions do not reliably deny file creation for this user/platform")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "config")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "settings.json")
	original := []byte("known good\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	if err := Save(path, Default()); err == nil {
		t.Fatal("Save() error = nil, want temporary-file creation error")
	}
	assertFileContents(t, path, original)
}

func TestValidateAcceptsAllEnumEndpoints(t *testing.T) {
	for _, points := range []int{5, 11, 21} {
		for level := sim.LevelEasy; level <= sim.LevelTsuborish; level++ {
			for style := sim.StylePenAttack; style <= sim.StyleShakeCut; style++ {
				for value := 0; value <= 2; value++ {
					cfg := Default()
					cfg.Ruleset = sim.Ruleset(value % 2)
					cfg.Points = points
					cfg.Level = level
					cfg.NearStyle = style
					cfg.FarStyle = style
					cfg.Quality = value
					cfg.Camera = value
					if err := validate(cfg); err != nil {
						t.Fatalf("validate(%+v) error: %v", cfg, err)
					}
				}
			}
		}
	}
}

func TestSaveValidationErrors(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Config)
	}{
		{"ruleset low", func(c *Config) { c.Ruleset = -1 }},
		{"ruleset high", func(c *Config) { c.Ruleset = 2 }},
		{"points", func(c *Config) { c.Points = 7 }},
		{"level low", func(c *Config) { c.Level = -1 }},
		{"level high", func(c *Config) { c.Level = 4 }},
		{"near style low", func(c *Config) { c.NearStyle = -1 }},
		{"near style high", func(c *Config) { c.NearStyle = 3 }},
		{"far style low", func(c *Config) { c.FarStyle = -1 }},
		{"far style high", func(c *Config) { c.FarStyle = 3 }},
		{"quality low", func(c *Config) { c.Quality = -1 }},
		{"quality high", func(c *Config) { c.Quality = 3 }},
		{"camera low", func(c *Config) { c.Camera = -1 }},
		{"camera high", func(c *Config) { c.Camera = 3 }},
		{"master low", func(c *Config) { c.MasterVolume = -1 }},
		{"master high", func(c *Config) { c.MasterVolume = 101 }},
		{"effects low", func(c *Config) { c.EffectsVolume = -1 }},
		{"effects high", func(c *Config) { c.EffectsVolume = 101 }},
		{"voice low", func(c *Config) { c.VoiceVolume = -1 }},
		{"voice high", func(c *Config) { c.VoiceVolume = 101 }},
		{"music low", func(c *Config) { c.MusicVolume = -1 }},
		{"music high", func(c *Config) { c.MusicVolume = 101 }},
		{"room low", func(c *Config) { c.RoomVolume = -1 }},
		{"room high", func(c *Config) { c.RoomVolume = 101 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := Default()
			test.change(&cfg)
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := Save(path, cfg); err == nil {
				t.Fatal("Save() error = nil, want validation error")
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("invalid Save created destination; Stat error = %v", err)
			}
		})
	}
}

func TestDecodeRejectsMultipleJSONValues(t *testing.T) {
	// Keep this check separate from the map-form malformed cases to make it
	// explicit that whitespace and a second valid JSON value are not accepted.
	_, err := decode([]byte("{\"version\":1}\n\n{\"version\":1}\n"))
	if err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("decode(two values) error = %v, want trailing-content error", err)
	}
}

func assertLoadReturnsDefaultAndError(t *testing.T, data string) {
	t.Helper()
	path := writeSettings(t, data)
	got, err := Load(path)
	if err == nil {
		t.Fatalf("Load(%s) error = nil, want error", data)
	}
	if !reflect.DeepEqual(got, Default()) {
		t.Fatalf("Load(invalid) = %+v, want exact defaults %+v", got, Default())
	}
}

func writeSettings(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertFileContents(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("contents of %s = %q, want %q", path, got, want)
	}
}

func entryNames(entries []os.DirEntry) []string {
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}
