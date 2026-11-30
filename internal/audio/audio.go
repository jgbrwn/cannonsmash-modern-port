// Package audio owns original CannonSmash sounds, enhanced procedural effects,
// independent volume buses and sequential score announcements.
package audio

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Options controls presentation only. Volumes are linear UI percentages.
type Options struct {
	Enhanced                            bool
	Master, Effects, Voice, Music, Room int
}

func DefaultOptions() Options {
	return Options{Enhanced: true, Master: 70, Effects: 85, Voice: 90, Music: 60, Room: 30}
}

const (
	// raylib's centered stereo pan law contributes 0.5 per channel. A modest
	// explicit compensation restores a useful background level without the old
	// hidden 0.65 trim. Even 100% Music/Master leaves sample headroom.
	musicGain = 1.6
	roomGain  = 1.0
)

// Hit describes the already-computed simulation event. It never changes play.
type Hit struct {
	SwingType int
	Speed     float64
	Incoming  float64
	Side      int
}

type effectVoice struct {
	base  rl.Sound
	alias rl.Sound
}

type Bank struct {
	device          device
	canInitialize   bool
	enabled         bool // OS device and sounds available; independent of mute
	muted           bool
	opts            Options
	sounds          map[string]rl.Sound
	modern          map[string]rl.Sound
	aliases         map[string][]effectVoice
	cursor          map[string]int
	voice           map[string]rl.Sound
	queue           VoiceQueue
	music           rl.Music
	room            rl.Music
	musicOK         bool
	roomOK          bool
	musicBacking    *musicBacking
	roomBacking     *musicBacking
	ambiencePlaying bool
	closed          bool
}

var originalNames = []string{"racket", "table", "click", "loveall", "all", "zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty", "twentyone", "thirty"}
var enhancedNames = []string{"racket_soft", "racket_drive", "racket_smash", "table", "net", "click"}

// New preserves the lightweight constructor used by tests and no-device tools.
func New(enabled bool) *Bank { return newWithDevice(enabled, DefaultOptions(), raylibDevice{}) }

// NewWithOptions initializes the device even when the user starts muted. This
// is important: a later M/options unmute must be able to recover the device.
func NewWithOptions(opts Options) *Bank {
	return newWithDevice(true, opts, raylibDevice{})
}

func newWithDevice(enabled bool, opts Options, dev device) *Bank {
	opts = clampOptions(opts)
	b := &Bank{device: dev, canInitialize: enabled, enabled: enabled, muted: !enabled, opts: opts,
		sounds: make(map[string]rl.Sound), modern: make(map[string]rl.Sound),
		aliases: make(map[string][]effectVoice), cursor: make(map[string]int)}
	if !enabled {
		return b
	}
	b.initialize()
	return b
}

// initialize (re)opens the device and loads banks. It is called at startup and
// when the user explicitly retries after an audio-device failure.
func (b *Bank) initialize() {
	if !b.canInitialize || b.closed {
		return
	}
	dev := b.device
	dev.InitAudio()
	if !dev.AudioReady() {
		b.enabled = false
		return
	}
	b.enabled = true
	for _, name := range originalNames {
		if sound, ok := dev.LoadSound("wav/" + name + ".wav"); ok {
			b.sounds[name] = sound
		}
	}
	for _, name := range enhancedNames {
		if sound, ok := dev.LoadSound("audio/enhanced/" + name + ".wav"); ok {
			b.modern[name] = sound
		}
	}
	for name, sound := range b.sounds {
		if name == "racket" || name == "table" || name == "click" {
			b.makeAliases(name, sound, false)
		}
	}
	for name, sound := range b.modern {
		b.makeAliases(name, sound, true)
	}
	b.voice = make(map[string]rl.Sound)
	for name, sound := range b.sounds {
		if name != "racket" && name != "table" && name != "click" {
			b.voice[name] = dev.AliasSound(sound)
		}
	}
	b.loadAmbience()
	b.applyVolumes()
}

func (b *Bank) makeAliases(name string, base rl.Sound, modern bool) {
	if modern {
		name = "modern:" + name
	}
	voices := make([]effectVoice, 0, 4)
	voices = append(voices, effectVoice{base: base})
	for range 3 {
		voices = append(voices, effectVoice{base: base, alias: b.device.AliasSound(base)})
	}
	b.aliases[name] = voices
}

func clampOptions(opts Options) Options {
	for _, v := range []*int{&opts.Master, &opts.Effects, &opts.Voice, &opts.Music, &opts.Room} {
		*v = max(0, min(100, *v))
	}
	return opts
}

func (b *Bank) Configure(opts Options) {
	wasEnhanced := b.opts.Enhanced
	b.opts = clampOptions(opts)
	if !b.enabled {
		return
	}
	if b.opts.Enhanced && !wasEnhanced {
		b.loadAmbience()
	}
	if !b.opts.Enhanced && wasEnhanced {
		if b.musicOK {
			b.device.StopMusic(b.music)
		}
		if b.roomOK {
			b.device.StopMusic(b.room)
		}
		b.ambiencePlaying = false
	}
	b.applyVolumes()
}

func (b *Bank) loadAmbience() {
	if !b.enabled || !b.opts.Enhanced {
		return
	}
	if !b.musicOK && b.music.FrameCount == 0 {
		b.music, b.musicBacking, b.musicOK = b.device.LoadMusic("audio/music.wav")
	}
	if !b.roomOK && b.room.FrameCount == 0 {
		b.room, b.roomBacking, b.roomOK = b.device.LoadMusic("audio/room.wav")
	}
	if b.musicOK {
		b.music.Looping = true
	}
	if b.roomOK {
		b.room.Looping = true
	}
	if !b.ambiencePlaying {
		if b.musicOK {
			b.device.PlayMusic(b.music)
		}
		if b.roomOK {
			b.device.PlayMusic(b.room)
		}
		b.ambiencePlaying = b.musicOK || b.roomOK
	}
}

func (b *Bank) Close() {
	if b == nil || b.closed {
		return
	}
	b.closed = true
	for _, voices := range b.aliases {
		for _, v := range voices {
			if v.alias.FrameCount != 0 {
				b.device.UnloadAlias(v.alias)
			}
		}
	}
	for _, sound := range b.voice {
		b.device.UnloadAlias(sound)
	}
	for _, sound := range b.sounds {
		b.device.UnloadSound(sound)
	}
	for _, sound := range b.modern {
		b.device.UnloadSound(sound)
	}
	if b.musicOK {
		b.device.UnloadMusic(b.music, b.musicBacking)
	}
	if b.roomOK {
		b.device.UnloadMusic(b.room, b.roomBacking)
	}
	if b.enabled {
		b.device.CloseAudio()
		b.enabled = false
	}
}

func (b *Bank) Enabled() bool    { return b.enabled && !b.muted }
func (b *Bank) Available() bool  { return b.enabled }
func (b *Bank) Muted() bool      { return b.muted }
func (b *Bank) Enhanced() bool   { return b.opts.Enhanced }
func (b *Bank) Options() Options { return b.opts }

func (b *Bank) masterVolume() float32 {
	if b.muted {
		return 0
	}
	return float32(b.opts.Master) / 100
}

func (b *Bank) applyVolumes() {
	if !b.enabled {
		return
	}
	b.device.SetMasterVolume(b.masterVolume())
	musicVolume, roomVolume := float32(0), float32(0)
	if b.opts.Enhanced {
		musicVolume = float32(b.opts.Music) / 100 * musicGain
		roomVolume = float32(b.opts.Room) / 100 * roomGain
	}
	if b.musicOK {
		b.device.SetMusicVolume(b.music, musicVolume)
	}
	if b.roomOK {
		b.device.SetMusicVolume(b.room, roomVolume)
	}
}

func (b *Bank) SetMuted(muted bool) {
	b.muted = muted
	b.applyVolumes()
}

func (b *Bank) Toggle() bool {
	if !b.enabled {
		// An explicit user action can recover a device that failed at startup
		// or became available later. Never retry automatically every frame.
		wasMuted := b.muted
		b.muted = false // successful initialization must start unmuted
		b.initialize()
		if !b.enabled {
			b.muted = wasMuted // a failed retry must not discard preference
		}
		return b.Enabled()
	}
	b.SetMuted(!b.muted)
	return b.Enabled()
}

// Update advances score sequencing and streams room/music. It does not use
// wall-clock time to advance gameplay or consume simulation RNG.
func (b *Bank) Update() {
	if !b.enabled {
		return
	}
	b.queue.Update(b)
	if b.musicOK && b.opts.Enhanced {
		b.device.UpdateMusic(b.music)
	}
	if b.roomOK && b.opts.Enhanced {
		b.device.UpdateMusic(b.room)
	}
}

func clampPan(pan float64) float32 {
	return float32(.5 + math.Max(-1, math.Min(1, pan))*.35)
}

func (b *Bank) playAlias(name string, volume, pan, pitch float64) {
	voices := b.aliases[name]
	if len(voices) == 0 {
		return
	}
	index := b.cursor[name] % len(voices)
	b.cursor[name] = (index + 1) % len(voices)
	b.device.PlaySound(voices[index].baseOrAlias(), float32(volume), clampPan(pan), float32(pitch))
}

func (v effectVoice) baseOrAlias() rl.Sound {
	if v.alias.FrameCount != 0 {
		return v.alias
	}
	return v.base
}

func (b *Bank) Play(name string, pan float64) {
	if !b.Enabled() {
		return
	}
	b.playAlias(name, float64(b.opts.Effects)/100, pan, 1)
}

func (b *Bank) PlayVoice(name string, pan float64) {
	if !b.Enabled() {
		return
	}
	voice, ok := b.voice[name]
	if !ok {
		return
	}
	b.device.PlaySound(voice, float32(b.opts.Voice)/100, clampPan(pan), 1)
}

func (b *Bank) VoicePlaying() bool {
	if !b.enabled {
		return false
	}
	for _, sound := range b.voice {
		if b.device.SoundPlaying(sound) {
			return true
		}
	}
	return false
}

func (b *Bank) Racket(hit Hit, x float64) {
	if !b.Enabled() {
		return
	}
	if !b.opts.Enhanced {
		b.Play("racket", x/1.5)
		return
	}
	name := "racket_soft"
	pitch, gain := 1.0, .9
	switch hit.SwingType {
	case 2:
		name, pitch, gain = "racket_smash", .92, 1
	case 3:
		name, pitch, gain = "racket_drive", 1.0, 1
	case 4:
		name, pitch = "racket_soft", .93
	case 1:
		name, pitch = "racket_soft", 1.05
	}
	// Actual outgoing speed provides restrained timbral variation, never a
	// new power mechanic. An original early-contact serve may have zero speed;
	// use a quiet soft contact rather than inventing a powerful hit.
	if hit.Speed == 0 {
		pitch, gain = .82, .35
	} else {
		pitch *= 1 + math.Max(-.035, math.Min(.055, (hit.Speed-12)*.003))
	}
	b.playAlias("modern:"+name, gain*float64(b.opts.Effects)/100, x/1.5, pitch)
}

func (b *Bank) Table(x float64) {
	if !b.Enabled() {
		return
	}
	if b.opts.Enhanced {
		b.playAlias("modern:table", float64(b.opts.Effects)/100*.9, x/1.5, 1)
	} else {
		b.Play("table", x/1.5)
	}
}

func (b *Bank) Net(x float64) {
	if !b.Enabled() {
		return
	}
	if b.opts.Enhanced {
		b.playAlias("modern:net", float64(b.opts.Effects)/100*.9, x/1.5, 1)
	} else {
		b.Play("table", x/1.5)
	}
}

func (b *Bank) Click() {
	if !b.Enabled() {
		return
	}
	if b.opts.Enhanced {
		b.playAlias("modern:click", float64(b.opts.Effects)/100*.8, 0, 1)
	} else {
		b.Play("click", 0)
	}
}

func (b *Bank) Score(a, c int) { b.queue.Score(a, c, b) }

func (b *Bank) ResetScore() { b.queue.Reset() }
