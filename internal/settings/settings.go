package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/sim"
)

// SchemaVersion is the JSON settings schema written and accepted by this
// package.
const SchemaVersion = 1

const appConfigDir = "cannonsmash-modern"

// Config contains the preferences shared by match setup and presentation.
// Points is a match length, not an enum: only 5, 11 and 21 are valid.
type Config struct {
	Ruleset       sim.Ruleset `json:"ruleset"`
	Points        int         `json:"points"`
	Level         sim.Level   `json:"level"`
	NearStyle     sim.Style   `json:"near_style"`
	FarStyle      sim.Style   `json:"far_style"`
	Quality       int         `json:"quality"`
	Camera        int         `json:"camera"`
	Muted         bool        `json:"muted"`
	EnhancedAudio bool        `json:"enhanced_audio"`
	MasterVolume  int         `json:"master_volume"`  // 0..100
	EffectsVolume int         `json:"effects_volume"` // 0..100
	VoiceVolume   int         `json:"voice_volume"`   // 0..100
	MusicVolume   int         `json:"music_volume"`   // 0..100
	RoomVolume    int         `json:"room_volume"`    // 0..100
	Trail         bool        `json:"trail"`
	OriginalModel bool        `json:"original_model"`
	Fullscreen    bool        `json:"fullscreen"`
}

// Default returns the preferences currently used by a new game.
func Default() Config {
	return Config{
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
}

// DefaultPath returns settings.json in the platform-specific per-user
// configuration directory (for example, $XDG_CONFIG_HOME or %AppData%).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("settings: locate user configuration directory: %w", err)
	}
	return filepath.Join(dir, appConfigDir, "settings.json"), nil
}

// Load reads path. A missing file is not an error and yields Default. For any
// other failure, including I/O errors, malformed or unknown JSON, unsupported
// schema versions and invalid values, Load returns Default and a non-nil error.
// No valid subset of a bad file is retained.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Default(), fmt.Errorf("settings: read %q: %w", path, err)
	}

	cfg, err := decode(data)
	if err != nil {
		return Default(), fmt.Errorf("settings: load %q: %w", path, err)
	}
	return cfg, nil
}

// Save validates cfg and atomically writes it to path using schema version 1.
// The destination's parent directory is created with mode 0700 when necessary.
func Save(path string, cfg Config) error {
	if err := validate(cfg); err != nil {
		return fmt.Errorf("settings: save %q: %w", path, err)
	}

	file := diskFile{Version: SchemaVersion, Config: cfg}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return fmt.Errorf("settings: encode: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("settings: create configuration directory %q: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("settings: create temporary file in %q: %w", dir, err)
	}
	tmpPath := tmp.Name()
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(tmpPath)
		}
	}()

	fail := func(op string, err error) error {
		_ = tmp.Close()
		return fmt.Errorf("settings: %s temporary file %q: %w", op, tmpPath, err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		return fail("chmod", err)
	}
	if _, err := tmp.Write(data); err != nil {
		return fail("write", err)
	}
	if err := tmp.Sync(); err != nil {
		return fail("sync", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("settings: close temporary file %q: %w", tmpPath, err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return fmt.Errorf("settings: chmod temporary file %q: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("settings: replace %q: %w", path, err)
	}
	keep = true
	return nil
}

type diskFile struct {
	Version int `json:"version"`
	Config
}

func decode(data []byte) (Config, error) {
	file := diskFile{Config: Default()}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return Config{}, fmt.Errorf("decode JSON: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return Config{}, errors.New("decode JSON: unexpected trailing content")
		}
		return Config{}, fmt.Errorf("decode JSON: unexpected trailing content: %w", err)
	}
	if file.Version != SchemaVersion {
		return Config{}, fmt.Errorf("unsupported schema version %d (want %d)", file.Version, SchemaVersion)
	}
	if err := validate(file.Config); err != nil {
		return Config{}, err
	}
	return file.Config, nil
}

func validate(cfg Config) error {
	if cfg.Ruleset < sim.Ruleset07 || cfg.Ruleset > sim.RulesetClassic066 {
		return fmt.Errorf("invalid ruleset %d (want 0..1)", cfg.Ruleset)
	}
	switch cfg.Points {
	case 5, 11, 21:
	default:
		return fmt.Errorf("invalid points %d (want 5, 11 or 21)", cfg.Points)
	}
	if cfg.Level < sim.LevelEasy || cfg.Level > sim.LevelTsuborish {
		return fmt.Errorf("invalid level %d (want 0..3)", cfg.Level)
	}
	if cfg.NearStyle < sim.StylePenAttack || cfg.NearStyle > sim.StyleShakeCut {
		return fmt.Errorf("invalid near_style %d (want 0..2)", cfg.NearStyle)
	}
	if cfg.FarStyle < sim.StylePenAttack || cfg.FarStyle > sim.StyleShakeCut {
		return fmt.Errorf("invalid far_style %d (want 0..2)", cfg.FarStyle)
	}
	if cfg.Quality < 0 || cfg.Quality > 2 {
		return fmt.Errorf("invalid quality %d (want 0..2)", cfg.Quality)
	}
	if cfg.Camera < 0 || cfg.Camera > 2 {
		return fmt.Errorf("invalid camera %d (want 0..2)", cfg.Camera)
	}
	for name, value := range map[string]int{"master_volume": cfg.MasterVolume, "effects_volume": cfg.EffectsVolume, "voice_volume": cfg.VoiceVolume, "music_volume": cfg.MusicVolume, "room_volume": cfg.RoomVolume} {
		if value < 0 || value > 100 {
			return fmt.Errorf("invalid %s %d (want 0..100)", name, value)
		}
	}
	return nil
}
