// Package sim implements the original CannonSmash single-player simulation.
//
// CannonSmash Modern — Go port/modification, 2026-11-30.
// Original CannonSmash: Kanna Yoshihiro and contributors.
// GPL-2.0-or-later; see LICENSE, NOTICE and source citations below.
// Rendering, sound, networking and smash replay deliberately do not belong here.
package sim

// The original macros in csmash/ttinc.h cast these values to float before they
// participate in double expressions. Keep the conversions: float64(2.74) is
// not the same simulation as the original TABLELENGTH.
const (
	Tick         = float64(float32(0.01))
	TableLength  = float64(float32(2.74))
	TableWidth   = float64(float32(1.525))
	TableHeight  = float64(float32(0.76))
	TableThick   = float64(float32(0.1))
	NetHeight    = float64(float32(0.1525))
	BallRadius   = float64(float32(0.019))
	TableE       = float64(float32(0.8))
	PHY          = float64(float32(0.15))
	AreaXSize    = float64(float32(8.0))
	AreaYSize    = float64(float32(12.0))
	AreaZSize    = float64(float32(6.0))
	ServeMin     = 65536
	ServeNormal  = ServeMin
	ServePoke    = ServeMin + 1
	ServeSide1   = ServeMin + 2
	ServeSide2   = ServeMin + 3
	ServeMax     = ServeSide2
	SwingNormal  = 0
	SwingPoke    = 1
	SwingSmash   = 2
	SwingDrive   = 3
	SwingCut     = 4
	SwingBlock   = 5
	SwingPerfect = 0
	SwingGreat   = 1
	SwingGood    = 2
	SwingBoo     = 3
	SwingMiss    = 4
)

type Vec2 struct{ X, Y float64 }
type Vec3 struct{ X, Y, Z float64 }

func (a Vec2) Add(b Vec2) Vec2      { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Sub(b Vec2) Vec2      { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Scale(s float64) Vec2 { return Vec2{a.X * s, a.Y * s} }
func (a Vec2) Len() float64         { return hypot(a.X, a.Y) }
func (a Vec3) Add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Len() float64         { return sqrt(a.X*a.X + a.Y*a.Y + a.Z*a.Z) }

type Level int

const (
	LevelEasy Level = iota
	LevelNormal
	LevelHard
	LevelTsuborish
)

// Style is the original PLAYER_* player class, not a gameplay modifier.
// PenAttack is zero so existing Config literals retain their original behavior.
type Style int

const (
	StylePenAttack Style = iota // PLAYER_PENATTACK / PenAttack
	StylePenDrive               // PLAYER_PENDRIVE / PenDrive
	StyleShakeCut               // PLAYER_SHAKECUT / ShakeCut
)

func validStyle(style Style) bool {
	return style >= StylePenAttack && style <= StyleShakeCut
}

// Ruleset selects the original simulation revision. Its zero value remains
// the existing 0.7 simulation so zero-value Config values and existing replays
// are unchanged. Desktop new-game defaults are handled by settings/matchSetup.
// RulesetClassic066 is the desktop default; see README.md for host adaptations
// and audit notes.
type Ruleset int

const (
	Ruleset07 Ruleset = iota
	RulesetClassic066
)

type Config struct {
	Ruleset       Ruleset
	Points        int // Original GAME_5PTS, GAME_11PTS or GAME_21PTS.
	Level         Level
	Seed          int64 // Seed for the match-local, deterministic RAND replacement.
	WindowWidth   int   // Mouse coordinate space; defaults to the original 800.
	WindowHeight  int   // Mouse coordinate space; defaults to the original 600.
	SwitchButtons bool  // Original switchButtons (swaps power 1 and power 3).
	NearStyle     Style // Human player class; zero/default is original PenAttack.
	FarStyle      Style // Computer player class; zero/default is original PenAttack.
}

// DefaultConfig retains the original library/test baseline. The desktop app
// selects Classic for new installations and persists an explicit ruleset;
// changing that app default never rewrites a user's saved choice.
func DefaultConfig() Config {
	return Config{Ruleset: Ruleset07, Points: 11, Level: LevelEasy, Seed: 1, WindowWidth: 800, WindowHeight: 600}
}

// Input is a held input state. Match detects rising edges for all buttons.
// MouseX/MouseY are integer-like pixel coordinates in Config's window space.
// TargetKey uses the original 1-0/q-p/a-;/z-/ target grid (HumanController).
// Swing1, Swing2 and Swing3 correspond to left, middle and right mouse buttons.
type Input struct {
	MouseX, MouseY float64
	TargetKey      rune
	Swing1         bool
	Swing2         bool
	Swing3         bool
	ServeType      bool
	Pause          bool
}

type BallState struct {
	X      Vec3
	V      Vec3
	Spin   Vec2
	Status int
}

type PlayerState struct {
	Side       int
	Style      Style
	X, V       Vec3
	Status     int
	StatusMax  int
	Swing      int
	SwingType  int
	Forehand   bool
	AfterSwing int
	SwingError int
	Target     Vec2
	Power      int
	Spin       Vec2
	Stamina    float64
}

type Score struct{ Near, Far int }

type EventKind string

const (
	EventPoint   EventKind = "point"
	EventServe   EventKind = "serve"
	EventHit     EventKind = "hit"
	EventBounce  EventKind = "bounce"
	EventNet     EventKind = "net"
	EventReset   EventKind = "reset"
	EventGameEnd EventKind = "game_end"
)

type Event struct {
	Kind   EventKind
	Side   int // Hitter/server or point winner, when applicable.
	Status int // Ball status which caused a point.

	// Hit presentation metadata is recorded after the original shot calculation.
	// It is informational only; no gameplay calculation reads these fields.
	SwingType int
	Speed     float64 // outgoing ball speed, m/s
	Incoming  float64 // incoming speed before contact, m/s
	Spin      Vec2
}

type Snapshot struct {
	Tick     uint64
	Ruleset  Ruleset
	Ball     BallState
	Human    PlayerState
	CPU      PlayerState
	Score    Score
	Service  int
	Paused   bool
	GameOver bool
	Winner   int
	Events   []Event
}
